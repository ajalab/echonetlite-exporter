package collector

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestCollectorsPublishSuccessInSameRegistry(t *testing.T) {
	gasMeter := echonetlite.NewInstance("192.0.2.10", echonetlite.EOJ{0x02, 0x82, 0x01})
	wattHourMeter := echonetlite.NewInstance("192.0.2.10", echonetlite.EOJ{0x02, 0x80, 0x01})
	gasCollector := NewGasMeterCollector(
		func(context.Context, string, echonetlite.EOJ) (*echonetlite.GasMeter, error) {
			return &echonetlite.GasMeter{CumulativeGasConsumption: 100}, nil
		},
		[]echonetlite.Instance{gasMeter},
	)
	wattHourCollector := NewWattHourMeterCollector(
		func(context.Context, string, echonetlite.EOJ) (*echonetlite.WattHourMeter, error) {
			return nil, errors.New("required property unavailable")
		},
		[]echonetlite.Instance{wattHourMeter},
	)
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(gasCollector.ForScrape(t.Context()), wattHourCollector.ForScrape(t.Context()))

	const want = `
# HELP echonetlite_collector_success Whether the last collection was successful (1 for success, 0 for failure).
# TYPE echonetlite_collector_success gauge
echonetlite_collector_success{eoj="028001",host="192.0.2.10"} 0
echonetlite_collector_success{eoj="028201",host="192.0.2.10"} 1
`
	if err := testutil.GatherAndCompare(registry, strings.NewReader(want), "echonetlite_collector_success"); err != nil {
		t.Fatal(err)
	}
}

func TestCollectorReadsOnEveryScrapeAndOmitsMetricsForFailedInstances(t *testing.T) {
	first := echonetlite.NewInstance("192.0.2.10", echonetlite.EOJ{0x02, 0x72, 0x01})
	second := echonetlite.NewInstance("192.0.2.10", echonetlite.EOJ{0x02, 0x72, 0x02})
	type reading struct {
		value *float64
	}
	firstValue, secondValue := new(float64(0)), new(float64(42))
	var firstErr error
	valueDesc := prometheus.NewDesc("test_reading", "Test reading.", instanceLabels, nil)
	c := newInstanceCollector([]echonetlite.Instance{first, second}, []metricDescriptor{{desc: valueDesc}},
		func(_ context.Context, _ string, eoj echonetlite.EOJ) (*reading, error) {
			if eoj == first.EOJ() {
				return &reading{value: firstValue}, firstErr
			}
			return &reading{value: secondValue}, nil
		},
		func(deviceInstance echonetlite.Instance, reading *reading) []prometheus.Metric {
			if reading.value == nil {
				return nil
			}
			return []prometheus.Metric{
				prometheus.MustNewConstMetric(valueDesc, prometheus.GaugeValue, *reading.value, deviceInstance.Host(), deviceInstance.EOJ().String()),
			}
		},
	)
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(c.ForScrape(t.Context()))

	const value = "test_reading"
	const status = "echonetlite_collector_success"
	const headers = `
# HELP echonetlite_collector_success Whether the last collection was successful (1 for success, 0 for failure).
# TYPE echonetlite_collector_success gauge
# HELP test_reading Test reading.
# TYPE test_reading gauge
`
	want := headers + `
echonetlite_collector_success{eoj="027201",host="192.0.2.10"} 1
echonetlite_collector_success{eoj="027202",host="192.0.2.10"} 1
test_reading{eoj="027201",host="192.0.2.10"} 0
test_reading{eoj="027202",host="192.0.2.10"} 42
`
	if err := testutil.GatherAndCompare(registry, strings.NewReader(want), status, value); err != nil {
		t.Fatal(err)
	}

	firstErr = errors.New("read failed")
	*secondValue = 45
	want = headers + `
echonetlite_collector_success{eoj="027201",host="192.0.2.10"} 0
echonetlite_collector_success{eoj="027202",host="192.0.2.10"} 1
test_reading{eoj="027202",host="192.0.2.10"} 45
`
	if err := testutil.GatherAndCompare(registry, strings.NewReader(want), status, value); err != nil {
		t.Fatal(err)
	}

	firstValue, firstErr = nil, nil
	want = headers + `
echonetlite_collector_success{eoj="027201",host="192.0.2.10"} 1
echonetlite_collector_success{eoj="027202",host="192.0.2.10"} 1
test_reading{eoj="027202",host="192.0.2.10"} 45
`
	if err := testutil.GatherAndCompare(registry, strings.NewReader(want), status, value); err != nil {
		t.Fatal(err)
	}
}
