package collector

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// instanceCollector collects metrics for one device instance during a scrape.
type instanceCollector struct {
	ctx            context.Context
	deviceInstance echonetlite.Instance
	descs          []metricDescriptor
	successDesc    *prometheus.Desc
	read           func(context.Context) ([]prometheus.Metric, error)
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

func newInstanceLabels(deviceInstance echonetlite.Instance) prometheus.Labels {
	return prometheus.Labels{"host": deviceInstance.Host(), "eoj": deviceInstance.EOJ().String()}
}

// stateValues is a JSON object mapping exported state codes to MRA descriptions.
// classShortName sets the class label on superclass metrics.
func buildMetricDescriptor(
	epc uint8,
	propertyShortName, unit string,
	reading metricReading,
	name, propertyNameEN, stateValues string,
	variableLabels []string,
	deviceInstance echonetlite.Instance,
	classShortName string,
) metricDescriptor {
	help := propertyNameEN + "."
	if stateValues != "" {
		help += " values=" + stateValues
	}
	help += fmt.Sprintf(" EPC=0x%02X", epc)

	constLabels := newInstanceLabels(deviceInstance)
	if classShortName != "" {
		constLabels["class"] = classShortName
	}

	return metricDescriptor{
		desc:              prometheus.NewDesc(name, help, variableLabels, constLabels),
		name:              name,
		propertyShortName: propertyShortName,
		unit:              unit,
		reading:           reading,
	}
}

const (
	joulesPerWattHour     = 3_600
	joulesPerKilowattHour = 3_600_000
)

func newInstanceCollector[T any](
	ctx context.Context,
	deviceInstance echonetlite.Instance,
	descs []metricDescriptor,
	get func(context.Context, string, echonetlite.EOJ) (*T, error),
	toMetrics func(*T) []prometheus.Metric,
) *instanceCollector {
	return &instanceCollector{
		ctx:            ctx,
		deviceInstance: deviceInstance,
		descs:          descs,
		successDesc: prometheus.NewDesc(
			"echonetlite_collector_success",
			"Whether the last collection was successful (1 for success, 0 for failure).",
			nil, newInstanceLabels(deviceInstance),
		),
		read: func(ctx context.Context) ([]prometheus.Metric, error) {
			reading, err := get(ctx, deviceInstance.Host(), deviceInstance.EOJ())
			if err != nil {
				return nil, err
			}
			return toMetrics(reading), nil
		},
	}
}

func (c *instanceCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.successDesc
	for _, desc := range c.descs {
		ch <- desc.desc
	}
}

func (c *instanceCollector) Collect(ch chan<- prometheus.Metric) {
	if c.ctx.Err() != nil {
		return
	}
	metrics, err := c.read(c.ctx)
	if c.ctx.Err() != nil {
		return
	}
	ch <- prometheus.MustNewConstMetric(c.successDesc, prometheus.GaugeValue, boolValue(err == nil))
	if err != nil {
		slog.Warn("failed to collect stats", "host", c.deviceInstance.Host(), "eoj", c.deviceInstance.EOJ().String(), "err", err)
		return
	}
	for _, metric := range metrics {
		ch <- metric
	}
}

func boolValue(on bool) float64 {
	if on {
		return 1
	}
	return 0
}
