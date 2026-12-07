package echonetlite

import "testing"

func TestWattHourMeterGet(t *testing.T) {
	for _, tc := range []struct {
		name     string
		response []Property
		esv      uint8
		wantUnit float64
		wantErr  bool
	}{
		{"tenths of a kWh", []Property{testProperty(0xE2, 0x01), testProperty(0xE0, 0, 0, 0, 100)}, 0x72, 0.1, false},
		{"hundredths of a kWh", []Property{testProperty(0xE0, 0, 0, 0, 100), testProperty(0xE2, 0x02)}, 0x72, 0.01, false},
		{"missing unit", []Property{testProperty(0xE0, 0, 0, 0, 100), testProperty(0xE2)}, 0x52, 0, true},
		{"unknown unit", []Property{testProperty(0xE0, 0, 0, 0, 100), testProperty(0xE2, 0x00)}, 0x72, 0, true},
		{"short EDT", []Property{testProperty(0xE0, 0, 100), testProperty(0xE2, 0x01)}, 0x72, 0, true},
		{"out of range", []Property{testProperty(0xE0, 0xFF, 0xFF, 0xFF, 0xFE), testProperty(0xE2, 0x01)}, 0x72, 0, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			eoj := EOJ{0x02, 0x80, 0x01}
			exchanges := []propertyExchange{{[]uint8{0xE0, 0xE2}, tc.esv, tc.response}}
			if !tc.wantErr {
				exchanges = append(exchanges, propertyExchange{[]uint8{0x9F}, 0x72, []Property{testProperty(0x9F, 5, 0x80, 0x88, 0x9F, 0xE0, 0xE2)}}, propertyExchange{[]uint8{0x80, 0x88, 0x82, 0x8A}, 0x72, []Property{testProperty(0x80, 0x30), testProperty(0x88, 0x42), testProperty(0x82, 0, 0, 'R', 3), testProperty(0x8A, 0, 1, 0x23)}})
			}
			conn := newPropertyTestConnection(t, eoj, exchanges...)
			got, err := NewWattHourMeterClient(conn).Get(t.Context(), "127.0.0.1", eoj)
			if tc.wantErr {
				if got != nil || err == nil {
					t.Fatalf("Get = (%+v, %v), want no reading and an error", got, err)
				}
				return
			}
			if err != nil || got.CumulativeElectricEnergy != 100 || got.CumulativeAmountsOfElectricEnergyUnit != tc.wantUnit {
				t.Fatalf("Get = (%+v, %v), want energy 100 and unit %v", got, err, tc.wantUnit)
			}
		})
	}
}
