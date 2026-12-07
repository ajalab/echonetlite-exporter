package collector

import (
	"context"
	"time"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// GasMeterCollector collects and publishes metrics for its ECHONET Lite class.
type GasMeterCollector struct {
	*deviceObjectCollector
}

// NewGasMeterCollector creates a GasMeterCollector.
func NewGasMeterCollector(
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.GasMeter, error),
	interval time.Duration,
	targets []echonetlite.DeviceObject,
) *GasMeterCollector {
	cumulativeGasConsumption := newPropertyMetricDescriptor(
		echonetlite.EPCCumulativeGasConsumption,
		"cumulativeGasConsumption", "cubic_meters", cumulativeReading,
		"echonetlite_gas_meter_gas_consumption_cubic_meters_total",
		"Cumulative amount of gas consumption measurement value",
		deviceObjectLabels,
	)
	descs := []metricDescriptor{cumulativeGasConsumption}
	superClass := newSuperClassMetrics("gas_meter")
	descs = append(descs, superClass.descriptors()...)
	return &GasMeterCollector{
		deviceObjectCollector: newDeviceObjectCollector(interval, targets, descs, get,
			func(deviceObject echonetlite.DeviceObject, reading *echonetlite.GasMeter) []prometheus.Metric {
				host, eoj := deviceObject.Host(), deviceObject.EOJ().String()
				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(cumulativeGasConsumption.desc, prometheus.CounterValue, float64(reading.CumulativeGasConsumption)/1_000, host, eoj),
				}
				return superClass.appendSamples(metrics, reading.SuperClass, host, eoj)
			},
		),
	}
}
