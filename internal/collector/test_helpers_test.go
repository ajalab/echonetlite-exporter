package collector

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

type testCollector interface {
	prometheus.Collector
	collect(context.Context)
	metricDescriptors() []metricDescriptor
}

func (c *collector) metricDescriptors() []metricDescriptor {
	return c.descs
}

func assertPublishedMetrics[T any, C testCollector](
	t *testing.T,
	build func(func(context.Context, string, echonetlite.EOJ) (*T, error), time.Duration, []echonetlite.Device) C,
	class uint16,
	wantDeviceClass string,
	reading *T,
	want string,
) {
	t.Helper()
	device := echonetlite.NewDevice("192.0.2.10", echonetlite.EOJ{byte(class >> 8), byte(class), 1})
	c := build(func(context.Context, string, echonetlite.EOJ) (*T, error) {
		return reading, nil
	}, time.Second, []echonetlite.Device{device})
	c.collect(t.Context())

	wantDeviceMetrics := fmt.Sprintf(`
# HELP echonetlite_collector_success Whether the last collection was successful (1 for success, 0 for failure).
# TYPE echonetlite_collector_success gauge
echonetlite_collector_success{eoj=%[1]q,host=%[2]q} 1
# HELP echonetlite_device_fault_status Fault status. values={"65":"Fault occurred.","66":"No fault has occurred."} EPC=0x88
# TYPE echonetlite_device_fault_status gauge
echonetlite_device_fault_status{device_class=%[3]q,eoj=%[1]q,host=%[2]q} 66
# HELP echonetlite_device_operation_status Operation status. values={"48":"ON","49":"OFF"} EPC=0x80
# TYPE echonetlite_device_operation_status gauge
echonetlite_device_operation_status{device_class=%[3]q,eoj=%[1]q,host=%[2]q} 48
`, device.EOJ().String(), device.Host(), wantDeviceClass)
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(c)
	t.Run("MRAConventions", func(t *testing.T) {
		descriptors := c.metricDescriptors()
		assertMRAMetricConventions(t, registry, class, descriptors)
		assertMRAMetricConventions(t, registry, 0, descriptors)
	})
	if err := testutil.GatherAndCompare(registry, strings.NewReader(wantDeviceMetrics+want)); err != nil {
		t.Fatal(err)
	}
}
