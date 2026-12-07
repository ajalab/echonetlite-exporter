package echonetlite

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

func testSuperClass(release, revision byte) SuperClass {
	return SuperClass{
		OperationStatus: new(uint8(0x30)),
		Protocol:        &Protocol{Release: release, Revision: revision},
		FaultStatus:     new(uint8(0x42)),
		Manufacturer:    &[3]byte{0, 1, 0x23},
	}
}

func TestSuperClassEPCs(t *testing.T) {
	var supported [256]bool
	supported[EPCCurrentLimit] = true
	supported[EPCFaultDescription] = true
	supported[epcProductCode] = true
	supported[0xD0] = true

	required, optional := superClassEPCs(supported, nil)
	if !slices.Equal(required, []uint8{EPCOperationStatus, EPCFaultStatus, epcProtocol, epcManufacturer}) ||
		!slices.Equal(optional, []uint8{EPCCurrentLimit, EPCFaultDescription, epcProductCode}) {
		t.Fatalf("default EPCs: required %X, optional %X", required, optional)
	}

	required, optional = superClassEPCs(supported, map[uint8][]byte{epcProtocol: {0, 0, 'R', 3}}, EPCFaultDescription, 0xD0)
	if !slices.Equal(required, []uint8{EPCOperationStatus, EPCFaultStatus, epcManufacturer, EPCFaultDescription, 0xD0}) ||
		!slices.Equal(optional, []uint8{EPCCurrentLimit, epcProductCode}) {
		t.Fatalf("EPCs with a class requirement: required %X, optional %X", required, optional)
	}
}

func TestDecodeSuperClass(t *testing.T) {
	reading, err := (propertyReader{}).decodeSuperClass(t.Context(), map[uint8][]byte{
		EPCOperationStatus:  {0x31},
		EPCFaultStatus:      {0x42},
		epcProtocol:         {0, 0, 'R', 3},
		epcManufacturer:     {0, 1, 0x23},
		EPCFaultDescription: {0, 0},
		EPCHourMeter:        {0x43, 0, 0, 0, 2},
	}, nil)
	want := testSuperClass('R', 3)
	want.OperationStatus = new(uint8(0x31))
	want.FaultDescription = new(uint16(0))
	want.HourMeter = new(uint64(7200))
	if err != nil || !reflect.DeepEqual(reading, want) {
		t.Fatalf("decodeSuperClass = (%+v, %v), want %+v", reading, err, want)
	}
}

func TestDecodeSuperClassPowerRangeCodes(t *testing.T) {
	for _, tc := range []struct {
		name string
		low  byte
	}{
		{"underflow", 0xFE},
		{"overflow", 0xFF},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reading, err := (propertyReader{}).decodeSuperClass(t.Context(), map[uint8][]byte{
				EPCOperationStatus:                       {0x30},
				EPCFaultStatus:                           {0x42},
				epcProtocol:                              {0, 0, 'R', 3},
				epcManufacturer:                          {0, 1, 0x23},
				EPCInstantaneousElectricPowerConsumption: {0xFF, tc.low},
				EPCPowerLimit:                            {0xFF, tc.low},
				EPCHourMeter:                             {0x41, 0xFF, 0xFF, 0xFF, 0xFF},
			}, nil)
			want := testSuperClass('R', 3)
			want.PowerLimit = new(0xFF00 | uint16(tc.low))
			if err != nil || !reflect.DeepEqual(reading, want) {
				t.Fatalf("decodeSuperClass = (%+v, %v), want %+v", reading, err, want)
			}
		})
	}
}

func TestDecodeSuperClassRejectsInvalidValues(t *testing.T) {
	for _, tc := range []struct {
		name string
		epc  uint8
		edt  []byte
		want string
	}{
		{"missing required status", EPCOperationStatus, nil, "0x80"},
		{"invalid fault status", EPCFaultStatus, []byte{0xFF}, "0x88"},
		{"missing standard version information", epcProtocol, nil, "0x82"},
		{"invalid manufacturer code", epcManufacturer, []byte{0, 1}, "0x8A"},
		{"malformed required fault description", EPCFaultDescription, []byte{0}, "0x89"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			values := map[uint8][]byte{
				EPCOperationStatus: {0x30},
				EPCFaultStatus:     {0x42},
				epcProtocol:        {0, 0, 'R', 3},
				epcManufacturer:    {0, 1, 0x23},
			}
			values[tc.epc] = tc.edt
			if _, err := (propertyReader{}).decodeSuperClass(t.Context(), values, []uint8{EPCFaultDescription}); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("decodeSuperClass error = %v, want EPC %s", err, tc.want)
			}
		})
	}
}

func TestDecodeSuperClassSkipsInvalidOptionalValues(t *testing.T) {
	reading, err := (propertyReader{}).decodeSuperClass(t.Context(), map[uint8][]byte{
		EPCOperationStatus:  {0x30},
		EPCFaultStatus:      {0x42},
		epcProtocol:         {0, 0, 'R', 3},
		epcManufacturer:     {0, 1, 0x23},
		epcProductCode:      {'A'},
		EPCFaultDescription: {0},
		EPCHourMeter:        {0x45, 0, 0, 0, 2},
		EPCPowerLimit:       {0, 8},
	}, nil)
	want := testSuperClass('R', 3)
	want.PowerLimit = new(uint16(8))
	if err != nil || !reflect.DeepEqual(reading, want) {
		t.Fatalf("decodeSuperClass = (%+v, %v), want %+v", reading, err, want)
	}
}
