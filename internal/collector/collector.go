package collector

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// deviceObjectCollector publishes the last successful collection from each device object.
type deviceObjectCollector struct {
	interval time.Duration
	targets  []echonetlite.DeviceObject
	descs    []metricDescriptor
	read     func(context.Context, echonetlite.DeviceObject) ([]prometheus.Metric, error)

	successDescs map[echonetlite.DeviceObject]*prometheus.Desc

	mu      sync.RWMutex
	metrics map[echonetlite.DeviceObject]deviceObjectMetrics
}

type deviceObjectMetrics struct {
	values  []prometheus.Metric
	success prometheus.Metric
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
	return buildMetricDescriptor(epc, propertyShortName, "", gaugeReading, name, propertyNameEN, stateValues, deviceObjectLabels, nil)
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

var deviceObjectLabels = []string{"host", "eoj"}

const (
	joulesPerWattHour     = 3_600
	joulesPerKilowattHour = 3_600_000
)

func newDeviceObjectCollector[T any](
	interval time.Duration,
	targets []echonetlite.DeviceObject,
	descs []metricDescriptor,
	get func(context.Context, string, echonetlite.EOJ) (*T, error),
	toMetrics func(echonetlite.DeviceObject, *T) []prometheus.Metric,
) *deviceObjectCollector {
	successDescs := make(map[echonetlite.DeviceObject]*prometheus.Desc, len(targets))
	for _, deviceObject := range targets {
		// Fixed device object labels give each collector a distinct descriptor for this family.
		successDescs[deviceObject] = prometheus.NewDesc(
			"echonetlite_collector_success",
			"Whether the last collection was successful (1 for success, 0 for failure).",
			nil, prometheus.Labels{"host": deviceObject.Host(), "eoj": deviceObject.EOJ().String()},
		)
	}
	return &deviceObjectCollector{
		interval:     interval,
		targets:      targets,
		descs:        descs,
		successDescs: successDescs,
		read: func(ctx context.Context, deviceObject echonetlite.DeviceObject) ([]prometheus.Metric, error) {
			reading, err := get(ctx, deviceObject.Host(), deviceObject.EOJ())
			if err != nil {
				return nil, err
			}
			return toMetrics(deviceObject, reading), nil
		},
		metrics: make(map[echonetlite.DeviceObject]deviceObjectMetrics),
	}
}

func (c *deviceObjectCollector) Start(ctx context.Context) {
	go c.run(ctx)
}

func (c *deviceObjectCollector) run(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	c.collect(ctx)
	for {
		select {
		case <-ticker.C:
			c.collect(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (c *deviceObjectCollector) Describe(ch chan<- *prometheus.Desc) {
	for _, desc := range c.successDescs {
		ch <- desc
	}
	for _, desc := range c.descs {
		ch <- desc.desc
	}
}

func (c *deviceObjectCollector) Collect(ch chan<- prometheus.Metric) {
	c.mu.RLock()
	var metrics []prometheus.Metric
	for _, samples := range c.metrics {
		metrics = append(metrics, samples.success)
		metrics = append(metrics, samples.values...)
	}
	c.mu.RUnlock()

	for _, metric := range metrics {
		ch <- metric
	}
}

func (c *deviceObjectCollector) collect(ctx context.Context) {
	for _, deviceObject := range c.targets {
		if ctx.Err() != nil {
			return
		}
		metrics, err := c.read(ctx, deviceObject)
		if ctx.Err() != nil {
			return
		}
		c.mu.Lock()
		state := c.metrics[deviceObject]
		if err == nil {
			state.values = metrics
		}
		state.success = prometheus.MustNewConstMetric(c.successDescs[deviceObject], prometheus.GaugeValue, boolValue(err == nil))
		c.metrics[deviceObject] = state
		c.mu.Unlock()
		if err != nil {
			slog.Warn("failed to collect stats", "host", deviceObject.Host(), "eoj", deviceObject.EOJ().String(), "err", err)
		}
	}
}

func boolValue(on bool) float64 {
	if on {
		return 1
	}
	return 0
}
