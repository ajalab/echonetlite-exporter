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

// instanceCollector polls the supplied instances of one device object class.
// It publishes the last successful metrics for each instance.
type instanceCollector struct {
	interval  time.Duration
	instances []echonetlite.Instance
	descs     []metricDescriptor
	read      func(context.Context, echonetlite.Instance) ([]prometheus.Metric, error)

	successDescs map[echonetlite.Instance]*prometheus.Desc

	mu      sync.RWMutex
	metrics map[echonetlite.Instance]instanceMetrics
}

type instanceMetrics struct {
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
	interval time.Duration,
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
		interval:     interval,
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
		metrics: make(map[echonetlite.Instance]instanceMetrics),
	}
}

func (c *instanceCollector) Start(ctx context.Context) {
	go c.run(ctx)
}

func (c *instanceCollector) run(ctx context.Context) {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	c.poll(ctx)
	for {
		select {
		case <-ticker.C:
			c.poll(ctx)
		case <-ctx.Done():
			return
		}
	}
}

func (c *instanceCollector) Describe(ch chan<- *prometheus.Desc) {
	for _, desc := range c.successDescs {
		ch <- desc
	}
	for _, desc := range c.descs {
		ch <- desc.desc
	}
}

func (c *instanceCollector) Collect(ch chan<- prometheus.Metric) {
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

func (c *instanceCollector) poll(ctx context.Context) {
	for _, instance := range c.instances {
		if ctx.Err() != nil {
			return
		}
		metrics, err := c.read(ctx, instance)
		if ctx.Err() != nil {
			return
		}
		c.mu.Lock()
		state := c.metrics[instance]
		if err == nil {
			state.values = metrics
		}
		state.success = prometheus.MustNewConstMetric(c.successDescs[instance], prometheus.GaugeValue, boolValue(err == nil))
		c.metrics[instance] = state
		c.mu.Unlock()
		if err != nil {
			slog.Warn("failed to collect stats", "host", instance.Host(), "eoj", instance.EOJ().String(), "err", err)
		}
	}
}

func boolValue(on bool) float64 {
	if on {
		return 1
	}
	return 0
}
