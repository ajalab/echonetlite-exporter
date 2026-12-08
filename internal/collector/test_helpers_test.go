package collector

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

type testCollector interface {
	ForScrape(context.Context) prometheus.Collector
	metricDescriptors() []metricDescriptor
}

func (c *instanceCollector) metricDescriptors() []metricDescriptor {
	return c.descs
}

func assertPublishedMetrics[T any, C testCollector](
	t *testing.T,
	build func(func(context.Context, string, echonetlite.EOJ) (*T, error), []echonetlite.Instance) C,
	class uint16,
	wantClassShortName string,
	reading *T,
	want string,
) {
	t.Helper()
	deviceInstance := echonetlite.NewInstance("192.0.2.10", echonetlite.EOJ{byte(class >> 8), byte(class), 1})
	c := build(func(context.Context, string, echonetlite.EOJ) (*T, error) {
		return reading, nil
	}, []echonetlite.Instance{deviceInstance})

	wantCommonMetrics := fmt.Sprintf(`
# HELP echonetlite_collector_success Whether the last collection was successful (1 for success, 0 for failure).
# TYPE echonetlite_collector_success gauge
echonetlite_collector_success{eoj=%[1]q,host=%[2]q} 1
# HELP echonetlite_device_fault_status Fault status. values={"65":"Fault occurred.","66":"No fault has occurred."} EPC=0x88
# TYPE echonetlite_device_fault_status gauge
echonetlite_device_fault_status{class=%[3]q,eoj=%[1]q,host=%[2]q} 66
# HELP echonetlite_device_operation_status Operation status. values={"48":"ON","49":"OFF"} EPC=0x80
# TYPE echonetlite_device_operation_status gauge
echonetlite_device_operation_status{class=%[3]q,eoj=%[1]q,host=%[2]q} 48
`, deviceInstance.EOJ().String(), deviceInstance.Host(), wantClassShortName)
	registry := prometheus.NewPedanticRegistry()
	registry.MustRegister(c.ForScrape(t.Context()))
	t.Run("MRAConventions", func(t *testing.T) {
		descriptors := c.metricDescriptors()
		assertMRAMetricConventions(t, registry, class, descriptors)
		assertMRAMetricConventions(t, registry, 0, descriptors)
	})
	if err := testutil.GatherAndCompare(registry, strings.NewReader(wantCommonMetrics+want)); err != nil {
		t.Fatal(err)
	}
}
