package collector

import (
	"cmp"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
)

type mraProperty struct {
	EPC          string `json:"epc"`
	ShortName    string `json:"shortName"`
	PropertyName struct {
		English string `json:"en"`
	} `json:"propertyName"`
	Data mraData `json:"data"`
}

type mraData struct {
	Ref  string          `json:"$ref"`
	Type string          `json:"type"`
	Enum json.RawMessage `json:"enum"`
}

func assertMRAMetricConventions(t *testing.T, registry *prometheus.Registry, class uint16, descriptors []metricDescriptor) {
	t.Helper()
	dir, ok := os.LookupEnv("ECHONETLITE_MRA_DIR")
	if !ok {
		t.Skip("set ECHONETLITE_MRA_DIR to the directory printed by third_party/echonet-lite-mra/fetch.sh")
	}
	if dir == "" {
		t.Fatal("ECHONETLITE_MRA_DIR must point to the extracted MRA directory")
	}

	classID := fmt.Sprintf("0x%04X", class)
	classDir := "devices"
	if class == 0 {
		classDir = "superClass"
	}
	path := filepath.Join(dir, classDir, classID+".json")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read MRA class definition %s: %v", classID, err)
	}
	var classDefinition struct {
		ClassID    string        `json:"eoj"`
		ShortName  string        `json:"shortName"`
		Properties []mraProperty `json:"elProperties"`
	}
	if err := json.Unmarshal(data, &classDefinition); err != nil {
		t.Fatalf("decode MRA class definition %s: %v", classID, err)
	}
	if class != 0 && (classDefinition.ClassID != classID || classDefinition.ShortName == "") {
		t.Fatalf("MRA file %s must describe class %s and provide its shortName", path, classID)
	}
	metricPrefix := "echonetlite_" + metricSnakeCase(classDefinition.ShortName)
	if class == 0 {
		metricPrefix = "echonetlite_device"
	}

	families, err := registry.Gather()
	if err != nil {
		t.Fatalf("%s: gather metric families: %v", classID, err)
	}
	unmatched := make(map[string]int, len(families))
	for index, family := range families {
		name := family.GetName()
		isSuperClass := strings.HasPrefix(name, commonDevicePrefix)
		if isSuperClass == (class == 0) && name != "echonetlite_collector_success" && name != deviceInfoMetricName {
			unmatched[name] = index
		}
	}
	definitionData, err := os.ReadFile(filepath.Join(dir, "definitions", "definitions.json"))
	if err != nil {
		t.Fatalf("read MRA definitions: %v", err)
	}
	var shared struct {
		Definitions map[string]mraData `json:"definitions"`
	}
	if err := json.Unmarshal(definitionData, &shared); err != nil {
		t.Fatalf("decode MRA definitions: %v", err)
	}
	mraProperties := make(map[string]mraProperty)
	for _, property := range classDefinition.Properties {
		mraProperties[property.ShortName] = property
	}

	for _, descriptor := range descriptors {
		isSuperClass := strings.HasPrefix(descriptor.name, commonDevicePrefix)
		if isSuperClass != (class == 0) || descriptor.name == deviceInfoMetricName {
			continue
		}
		mra, ok := mraProperties[descriptor.propertyShortName]
		if !ok {
			t.Errorf("%s: no MRA property with shortName %q", classID, descriptor.propertyShortName)
			continue
		}
		if mra.PropertyName.English == "" {
			t.Errorf("%s/%s: MRA property %q must provide propertyName.en", classID, mra.EPC, mra.ShortName)
			continue
		}

		var qualifier string
		wantType := "GAUGE"
		switch descriptor.reading {
		case instantaneousReading:
			qualifier = "instantaneous"
		case cumulativeReading:
			qualifier = "cumulative"
			wantType = "COUNTER"
		}
		words := strings.Split(metricSnakeCase(mra.ShortName), "_")
		if qualifier != "" {
			words = slices.DeleteFunc(words, func(word string) bool { return word == qualifier })
		}
		nameParts := []string{metricPrefix, strings.Join(words, "_")}
		if descriptor.unit != "" {
			nameParts = append(nameParts, descriptor.unit)
		}
		if descriptor.reading == cumulativeReading {
			nameParts = append(nameParts, "total")
		}
		wantName := strings.Join(nameParts, "_")
		wantHelp := mra.PropertyName.English + "."
		propertyData := mra.Data
		if propertyData.Ref != "" {
			var found bool
			propertyData, found = shared.Definitions[strings.TrimPrefix(propertyData.Ref, "#/definitions/")]
			if !found {
				t.Fatalf("%s/%s: MRA definition %q not found", classID, mra.EPC, mra.Data.Ref)
			}
		}
		if propertyData.Type == "state" {
			wantHelp += " values=" + mraStateValues(t, propertyData)
		}
		wantHelp += " EPC=" + mra.EPC
		// Check descriptor metadata even when the fixture has no sample for it.
		wantDesc := fmt.Sprintf("Desc{fqName: %q, help: %q,", wantName, wantHelp)
		if !strings.HasPrefix(descriptor.desc.String(), wantDesc) {
			t.Errorf("%s/%s: got %s, want name %q and HELP %q", classID, mra.EPC, descriptor.desc, wantName, wantHelp)
		}
		index, ok := unmatched[wantName]
		if !ok {
			// An unsupported or unavailable property has a descriptor and no sample.
			continue
		}
		delete(unmatched, wantName)

		family := families[index]
		if family.GetHelp() != wantHelp {
			t.Errorf("%s/%s: %s HELP = %q, want %q", classID, mra.EPC, wantName, family.GetHelp(), wantHelp)
		}
		if gotType := family.GetType().String(); gotType != wantType {
			t.Errorf("%s/%s: %s type = %s, want %s (instantaneous readings and states use gauges, cumulative readings use counters)",
				classID, mra.EPC, wantName, gotType, wantType)
		}
	}
	for _, family := range families {
		name := family.GetName()
		if _, ok := unmatched[name]; ok {
			t.Errorf("%s: unexpected metric family %q; each device object metric family must match an expected MRA EPC", classID, name)
		}
	}
}

func mraStateValues(t *testing.T, data mraData) string {
	t.Helper()
	var entries []struct {
		EDT          string `json:"edt"`
		Descriptions struct {
			English string `json:"en"`
		} `json:"descriptions"`
	}
	if err := json.Unmarshal(data.Enum, &entries); err != nil {
		t.Fatalf("decode MRA state enum: %v", err)
	}
	type state struct {
		firstCode uint64
		jsonPair  string
	}
	states := make([]state, 0, len(entries))
	for _, entry := range entries {
		parts := strings.Split(entry.EDT, "...")
		var firstCode uint64
		for i, part := range parts {
			code, err := strconv.ParseUint(part, 0, 64)
			if err != nil {
				t.Fatalf("decode MRA state code %q: %v", part, err)
			}
			if i == 0 {
				firstCode = code
			}
			parts[i] = strconv.FormatUint(code, 10)
		}
		description, err := json.Marshal(entry.Descriptions.English)
		if err != nil {
			t.Fatalf("encode MRA state description: %v", err)
		}
		states = append(states, state{firstCode, fmt.Sprintf("%q:%s", strings.Join(parts, "..."), description)})
	}
	slices.SortFunc(states, func(a, b state) int { return cmp.Compare(a.firstCode, b.firstCode) })
	pairs := make([]string, 0, len(states))
	for _, state := range states {
		pairs = append(pairs, state.jsonPair)
	}
	return "{" + strings.Join(pairs, ",") + "}"
}

var (
	acronymBoundary = regexp.MustCompile(`([A-Z])([A-Z][a-z])`)
	wordBoundary    = regexp.MustCompile(`([a-z0-9])([A-Z])`)
)

func metricSnakeCase(name string) string {
	name = acronymBoundary.ReplaceAllString(name, "${1}_${2}")
	return strings.ToLower(wordBoundary.ReplaceAllString(name, "${1}_${2}"))
}
