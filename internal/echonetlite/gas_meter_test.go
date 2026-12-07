package echonetlite

import (
	"reflect"
	"testing"
)

func TestGasMeterGet(t *testing.T) {
	eoj := EOJ{0x02, 0x82, 0x01}
	conn := newPropertyTestConnection(t, eoj, propertyExchange{
		[]uint8{0xE0}, 0x72, []Property{testProperty(0xE0, 0, 0, 0, 100)},
	}, propertyExchange{[]uint8{0x9F}, 0x72, []Property{testProperty(0x9F, 8, 0x80, 0x82, 0x88, 0x8A, 0x8C, 0x9A, 0x9F, 0xE0)}},
		propertyExchange{[]uint8{0x80, 0x88, 0x82, 0x8A, 0x8C, 0x9A}, 0x72, []Property{
			testProperty(0x80, 0x30),
			testProperty(0x88, 0x42),
			testProperty(0x82, 0, 0, 'R', 3),
			testProperty(0x8A, 0, 1, 0x23),
			testProperty(0x8C, []byte("ABC-123    \x00")...),
			testProperty(0x9A, 0x44, 0xFF, 0xFF, 0xFF, 0xFE),
		}})
	got, err := NewGasMeterClient(conn).Get(t.Context(), "127.0.0.1", eoj)
	if err != nil || got.CumulativeGasConsumption != 100 {
		t.Fatalf("Get = (%+v, %v), want consumption count 100", got, err)
	}
	want := testSuperClass('R', 3)
	want.HourMeter = new(uint64(4_294_967_294 * 86_400))
	want.ProductCode = new("ABC-123")
	if !reflect.DeepEqual(got.SuperClass, want) {
		t.Fatalf("superclass properties = %+v, want %+v", got.SuperClass, want)
	}
}

func TestGasMeterGetRejectsInvalidConsumption(t *testing.T) {
	for _, tc := range []struct {
		name string
		esv  uint8
		edt  []byte
	}{
		{"unavailable", 0x52, nil},
		{"wrong length", 0x72, []byte{0, 0, 1}},
		{"above maximum", 0x72, []byte{0x3B, 0x9A, 0xCA, 0x00}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			eoj := EOJ{0x02, 0x82, 0x01}
			conn := newPropertyTestConnection(t, eoj,
				propertyExchange{[]uint8{0xE0}, tc.esv, []Property{testProperty(0xE0, tc.edt...)}},
			)
			if got, err := NewGasMeterClient(conn).Get(t.Context(), "127.0.0.1", eoj); got != nil || err == nil {
				t.Fatalf("Get = (%+v, %v), want an error and no reading", got, err)
			}
		})
	}
}
