package collector

import (
	"context"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// GasMeterCollector collects and publishes metrics for its ECHONET Lite class.
type GasMeterCollector struct {
	*instanceCollector
}

// NewGasMeterCollector creates a GasMeterCollector.
func NewGasMeterCollector(
	ctx context.Context,
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.GasMeter, error),
	deviceInstance echonetlite.Instance,
) *GasMeterCollector {
	cumulativeGasConsumption := buildMetricDescriptor(
		echonetlite.EPCCumulativeGasConsumption,
		"cumulativeGasConsumption", "cubic_meters", cumulativeReading,
		"echonetlite_gas_meter_gas_consumption_cubic_meters_total",
		"Cumulative amount of gas consumption measurement value",
		"", nil, deviceInstance, "",
	)
	descs := []metricDescriptor{cumulativeGasConsumption}
	superClass := newSuperClassMetrics("gas_meter", deviceInstance)
	descs = append(descs, superClass.descriptors()...)
	return &GasMeterCollector{
		instanceCollector: newInstanceCollector(ctx, deviceInstance, descs, get,
			func(reading *echonetlite.GasMeter) []prometheus.Metric {

				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(cumulativeGasConsumption.desc, prometheus.CounterValue, float64(reading.CumulativeGasConsumption)/1_000),
				}
				return superClass.appendSamples(metrics, reading.SuperClass)
			},
		),
	}
}
