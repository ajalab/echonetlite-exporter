package collector

import (
	"context"
	"strings"
	"testing"
	"time"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestDeviceMetricsAcrossClasses(t *testing.T) {
	gasMeter := echonetlite.NewDevice("192.0.2.10", echonetlite.EOJ{0x02, 0x82, 0x01})
	wattHourMeter := echonetlite.NewDevice("192.0.2.10", echonetlite.EOJ{0x02, 0x80, 0x01})
	protocol := &echonetlite.Protocol{Release: 'R', Revision: 3}
	manufacturer := &[3]byte{0x00, 0x01, 0x23}
	gas := NewGasMeterCollector(
		func(context.Context, string, echonetlite.EOJ) (*echonetlite.GasMeter, error) {
			return &echonetlite.GasMeter{SuperClass: echonetlite.SuperClass{
				OperationStatus: new(uint8(0x30)),
				Protocol:        protocol,
				FaultStatus:     new(uint8(0x41)),
				Manufacturer:    manufacturer,
				ProductCode:     new("ABC-123"),
			}}, nil
		}, time.Second, []echonetlite.Device{gasMeter},
	)
	wattHour := NewWattHourMeterCollector(
		func(context.Context, string, echonetlite.EOJ) (*echonetlite.WattHourMeter, error) {
			return &echonetlite.WattHourMeter{SuperClass: echonetlite.SuperClass{
				OperationStatus: new(uint8(0x31)),
				Protocol:        protocol,
				FaultStatus:     new(uint8(0x42)),
				Manufacturer:    manufacturer,
			}}, nil
		}, time.Second, []echonetlite.Device{wattHourMeter},
	)
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(gas, wattHour)
	gas.collect(t.Context())
	wattHour.collect(t.Context())

	const want = `
# HELP echonetlite_device_fault_status Fault status. values={"65":"Fault occurred.","66":"No fault has occurred."} EPC=0x88
# TYPE echonetlite_device_fault_status gauge
echonetlite_device_fault_status{device_class="gas_meter",eoj="028201",host="192.0.2.10"} 65
echonetlite_device_fault_status{device_class="watt_hour_meter",eoj="028001",host="192.0.2.10"} 66
# HELP echonetlite_device_info Standard version information (EPC=0x82), Manufacturer code (EPC=0x8A), and Product code (EPC=0x8C).
# TYPE echonetlite_device_info gauge
echonetlite_device_info{appendix_version="R.3",device_class="gas_meter",eoj="028201",host="192.0.2.10",manufacturer_code="0x000123",product_code="ABC-123"} 1
echonetlite_device_info{appendix_version="R.3",device_class="watt_hour_meter",eoj="028001",host="192.0.2.10",manufacturer_code="0x000123",product_code=""} 1
# HELP echonetlite_device_operation_status Operation status. values={"48":"ON","49":"OFF"} EPC=0x80
# TYPE echonetlite_device_operation_status gauge
echonetlite_device_operation_status{device_class="gas_meter",eoj="028201",host="192.0.2.10"} 48
echonetlite_device_operation_status{device_class="watt_hour_meter",eoj="028001",host="192.0.2.10"} 49
`
	if err := testutil.GatherAndCompare(registry, strings.NewReader(want),
		"echonetlite_device_fault_status", "echonetlite_device_info", "echonetlite_device_operation_status"); err != nil {
		t.Fatal(err)
	}
}
