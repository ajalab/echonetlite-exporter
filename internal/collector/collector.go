package collector

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// instanceCollector collects metrics for the instances of one device object class.
type instanceCollector struct {
	instances []echonetlite.Instance
	descs     []metricDescriptor
	read      func(context.Context, echonetlite.Instance) ([]prometheus.Metric, error)

	successDescs map[echonetlite.Instance]*prometheus.Desc
}

type scrapeCollector struct {
	*instanceCollector
	ctx context.Context
}

type metricReading int

const (
	// gaugeReading covers values such as states and settings without a reading qualifier.
	gaugeReading metricReading = iota
	instantaneousReading
	cumulativeReading
)

// metricDescriptor identifies a Prometheus metric and its source property, when applicable.
type metricDescriptor struct {
	desc              *prometheus.Desc
	name              string
	propertyShortName string
	unit              string
	reading           metricReading
}

func newPropertyMetricDescriptor(epc uint8, propertyShortName, unit string, reading metricReading, name, propertyNameEN string, labels []string) metricDescriptor {
	return buildMetricDescriptor(epc, propertyShortName, unit, reading, name, propertyNameEN, "", labels, nil)
}

// stateValues is a JSON object mapping exported state codes to MRA descriptions.
func newPropertyMetricDescriptorWithValues(epc uint8, propertyShortName, name, propertyNameEN, stateValues string) metricDescriptor {
	return buildMetricDescriptor(epc, propertyShortName, "", gaugeReading, name, propertyNameEN, stateValues, instanceLabels, nil)
}

func buildMetricDescriptor(epc uint8, propertyShortName, unit string, reading metricReading, name, propertyNameEN, stateValues string, labels []string, constLabels prometheus.Labels) metricDescriptor {
	help := propertyNameEN + "."
	if stateValues != "" {
		help += " values=" + stateValues
	}
	help += fmt.Sprintf(" EPC=0x%02X", epc)

	return metricDescriptor{
		desc:              prometheus.NewDesc(name, help, labels, constLabels),
		name:              name,
		propertyShortName: propertyShortName,
		unit:              unit,
		reading:           reading,
	}
}

var instanceLabels = []string{"host", "eoj"}

const (
	joulesPerWattHour     = 3_600
	joulesPerKilowattHour = 3_600_000
)

func newInstanceCollector[T any](
	instances []echonetlite.Instance,
	descs []metricDescriptor,
	get func(context.Context, string, echonetlite.EOJ) (*T, error),
	toMetrics func(echonetlite.Instance, *T) []prometheus.Metric,
) *instanceCollector {
	successDescs := make(map[echonetlite.Instance]*prometheus.Desc, len(instances))
	for _, instance := range instances {
		// Fixed instance labels give each collector a distinct descriptor for this family.
		successDescs[instance] = prometheus.NewDesc(
			"echonetlite_collector_success",
			"Whether the last collection was successful (1 for success, 0 for failure).",
			nil, prometheus.Labels{"host": instance.Host(), "eoj": instance.EOJ().String()},
		)
	}
	return &instanceCollector{
		instances:    instances,
		descs:        descs,
		successDescs: successDescs,
		read: func(ctx context.Context, instance echonetlite.Instance) ([]prometheus.Metric, error) {
			reading, err := get(ctx, instance.Host(), instance.EOJ())
			if err != nil {
				return nil, err
			}
			return toMetrics(instance, reading), nil
		},
	}
}

// ForScrape builds a collector for one HTTP request. Prometheus calls Collect
// with only a metrics channel, so the wrapper carries the request context
// used to cancel device reads when the scrape is canceled.
func (c *instanceCollector) ForScrape(ctx context.Context) prometheus.Collector {
	return scrapeCollector{instanceCollector: c, ctx: ctx}
}

func (c *instanceCollector) Describe(ch chan<- *prometheus.Desc) {
	for _, desc := range c.successDescs {
		ch <- desc
	}
	for _, desc := range c.descs {
		ch <- desc.desc
	}
}

func (c scrapeCollector) Collect(ch chan<- prometheus.Metric) {
	for _, instance := range c.instances {
		if c.ctx.Err() != nil {
			return
		}
		metrics, err := c.read(c.ctx, instance)
		if c.ctx.Err() != nil {
			return
		}
		ch <- prometheus.MustNewConstMetric(c.successDescs[instance], prometheus.GaugeValue, boolValue(err == nil))
		if err != nil {
			slog.Warn("failed to collect stats", "host", instance.Host(), "eoj", instance.EOJ().String(), "err", err)
			continue
		}
		for _, metric := range metrics {
			ch <- metric
		}
	}
}

func boolValue(on bool) float64 {
	if on {
		return 1
	}
	return 0
}
