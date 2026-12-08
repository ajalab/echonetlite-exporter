package collector

import (
	"context"
	"time"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// WattHourMeterCollector collects and publishes metrics for its ECHONET Lite class.
type WattHourMeterCollector struct {
	*instanceCollector
}

// NewWattHourMeterCollector creates a WattHourMeterCollector.
func NewWattHourMeterCollector(
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.WattHourMeter, error),
	interval time.Duration,
	deviceInstances []echonetlite.Instance,
) *WattHourMeterCollector {
	cumulativeElectricEnergy := newPropertyMetricDescriptor(
		echonetlite.EPCCumulativeElectricEnergy,
		"cumulativeElectricEnergy", "joules", cumulativeReading,
		"echonetlite_watt_hour_meter_electric_energy_joules_total",
		"Cumulative amounts of electric energy measurement value",
		instanceLabels,
	)
	descs := []metricDescriptor{cumulativeElectricEnergy}
	superClass := newSuperClassMetrics("watt_hour_meter")
	descs = append(descs, superClass.descriptors()...)
	return &WattHourMeterCollector{
		instanceCollector: newInstanceCollector(interval, deviceInstances, descs, get,
			func(deviceInstance echonetlite.Instance, reading *echonetlite.WattHourMeter) []prometheus.Metric {
				host, eoj := deviceInstance.Host(), deviceInstance.EOJ().String()
				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(cumulativeElectricEnergy.desc, prometheus.CounterValue, float64(reading.CumulativeElectricEnergy)*reading.CumulativeAmountsOfElectricEnergyUnit*joulesPerKilowattHour, host, eoj),
				}
				return superClass.appendSamples(metrics, reading.SuperClass, host, eoj)
			},
		),
	}
}
