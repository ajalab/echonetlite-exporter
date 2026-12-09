package collector

import (
	"context"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// WattHourMeterCollector collects and publishes metrics for its ECHONET Lite class.
type WattHourMeterCollector struct {
	*instanceCollector
}

// NewWattHourMeterCollector creates a WattHourMeterCollector.
func NewWattHourMeterCollector(
	ctx context.Context,
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.WattHourMeter, error),
	deviceInstance echonetlite.Instance,
) *WattHourMeterCollector {
	cumulativeElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCCumulativeElectricEnergy,
		"cumulativeElectricEnergy", "joules", cumulativeReading,
		"echonetlite_watt_hour_meter_electric_energy_joules_total",
		"Cumulative amounts of electric energy measurement value",
		"", nil, deviceInstance, "",
	)
	descs := []metricDescriptor{cumulativeElectricEnergy}
	superClass := newSuperClassMetrics("watt_hour_meter", deviceInstance)
	descs = append(descs, superClass.descriptors()...)
	return &WattHourMeterCollector{
		instanceCollector: newInstanceCollector(ctx, deviceInstance, descs, get,
			func(reading *echonetlite.WattHourMeter) []prometheus.Metric {

				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(cumulativeElectricEnergy.desc, prometheus.CounterValue, float64(reading.CumulativeElectricEnergy)*reading.CumulativeAmountsOfElectricEnergyUnit*joulesPerKilowattHour),
				}
				return superClass.appendSamples(metrics, reading.SuperClass)
			},
		),
	}
}
