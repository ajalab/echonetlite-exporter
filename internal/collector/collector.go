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
	descs          []*prometheus.Desc
	successDesc    *prometheus.Desc
	read           func(context.Context) ([]prometheus.Metric, error)
}

func newInstanceLabels(deviceInstance echonetlite.Instance) prometheus.Labels {
	return prometheus.Labels{"host": deviceInstance.Host(), "eoj": deviceInstance.EOJ().String()}
}

// stateValues is a JSON object mapping exported state codes to MRA descriptions.
func buildMetricDescriptor(
	epc uint8,
	name, propertyNameEN, stateValues string,
	variableLabels []string,
	deviceInstance echonetlite.Instance,
) *prometheus.Desc {
	help := propertyNameEN + "."
	if stateValues != "" {
		help += " values=" + stateValues
	}
	help += fmt.Sprintf(" EPC=0x%02X", epc)

	return prometheus.NewDesc(name, help, variableLabels, newInstanceLabels(deviceInstance))
}

const (
	joulesPerWattHour     = 3_600
	joulesPerKilowattHour = 3_600_000
)

func newInstanceCollector[T any](
	ctx context.Context,
	deviceInstance echonetlite.Instance,
	descs []*prometheus.Desc,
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
		ch <- desc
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
