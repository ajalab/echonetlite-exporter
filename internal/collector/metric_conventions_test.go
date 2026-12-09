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

var helpEPC = regexp.MustCompile(` EPC=(0x[0-9A-F]{2})$`)

func assertMRAMetricConventions(t *testing.T, registry *prometheus.Registry, class uint16) {
	t.Helper()
	dir, ok := os.LookupEnv("ECHONETLITE_MRA_DIR")
	if !ok {
		t.Skip("set ECHONETLITE_MRA_DIR to the directory printed by third_party/echonet-lite-mra/fetch.sh")
	}
	if dir == "" {
		t.Fatal("ECHONETLITE_MRA_DIR must point to the extracted MRA directory")
	}

	classPrefix, classProperties := loadMRAProperties(t, dir, class)
	superClassPrefix, superClassProperties := loadMRAProperties(t, dir, 0)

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

	families, err := registry.Gather()
	if err != nil {
		t.Fatalf("gather metric families: %v", err)
	}
	for _, family := range families {
		name := family.GetName()
		if name == "echonetlite_collector_success" || name == deviceInfoMetricName {
			continue
		}
		prefix, properties := classPrefix, classProperties
		if strings.HasPrefix(name, superClassPrefix) {
			prefix, properties = superClassPrefix, superClassProperties
		}

		help := family.GetHelp()
		match := helpEPC.FindStringSubmatch(help)
		if match == nil {
			t.Errorf("%s: HELP must end in EPC=0xNN, got %q", name, help)
			continue
		}
		epc := match[1]
		property, ok := properties[epc]
		if !ok {
			t.Errorf("%s: no MRA property for %s with EPC %s", name, prefix, epc)
			continue
		}
		if property.ShortName == "" || property.PropertyName.English == "" {
			t.Fatalf("%s: MRA property %s must provide shortName and propertyName.en", name, epc)
		}

		propertyData := property.Data
		if propertyData.Ref != "" {
			var found bool
			propertyData, found = shared.Definitions[strings.TrimPrefix(propertyData.Ref, "#/definitions/")]
			if !found {
				t.Fatalf("%s: MRA definition %q not found", name, property.Data.Ref)
			}
		}
		isState := propertyData.Type == "state"
		wantHelp := property.PropertyName.English + "."
		if isState {
			wantHelp += " values=" + mraStateValues(t, propertyData)
		}
		wantHelp += " EPC=" + epc
		if help != wantHelp {
			t.Errorf("%s: HELP = %q, want %q", name, help, wantHelp)
		}

		propertyMetricName, hasPrefix := strings.CutPrefix(name, prefix)
		if !hasPrefix || !matchesMRAPropertyName(propertyMetricName, property.ShortName, isState) {
			t.Errorf("%s: name must use prefix %q and follow the naming rules for MRA shortName %q", name, prefix, property.ShortName)
		}

		wantType := "GAUGE"
		if !isState && strings.HasSuffix(name, "_total") {
			wantType = "COUNTER"
		}
		if gotType := family.GetType().String(); gotType != wantType {
			t.Errorf("%s: type = %s, want %s", name, gotType, wantType)
		}
	}
}

func loadMRAProperties(t *testing.T, dir string, class uint16) (string, map[string]mraProperty) {
	t.Helper()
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

	prefix := "echonetlite_device_"
	if class != 0 {
		prefix = "echonetlite_" + metricSnakeCase(classDefinition.ShortName) + "_"
	}
	properties := make(map[string]mraProperty, len(classDefinition.Properties))
	for _, property := range classDefinition.Properties {
		properties[property.EPC] = property
	}
	return prefix, properties
}

func matchesMRAPropertyName(name, shortName string, isState bool) bool {
	propertyName := metricSnakeCase(shortName)
	if isState {
		return name == propertyName
	}

	name, counter := strings.CutSuffix(name, "_total")
	qualifier := "instantaneous"
	if counter {
		qualifier = "cumulative"
	} else if matchesWithOptionalUnit(name, propertyName) {
		return true
	}
	words := strings.Split(propertyName, "_")
	words = slices.DeleteFunc(words, func(word string) bool { return word == qualifier })
	return matchesWithOptionalUnit(name, strings.Join(words, "_"))
}

func matchesWithOptionalUnit(name, propertyName string) bool {
	suffix, ok := strings.CutPrefix(name, propertyName)
	if !ok {
		return false
	}
	switch suffix {
	case "", "_amperes", "_celsius", "_coulombs", "_cubic_meters", "_joules", "_ratio", "_seconds", "_volts", "_watts":
		return true
	}
	return false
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
