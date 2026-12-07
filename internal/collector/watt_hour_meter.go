package collector

import (
	"context"
	"time"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// WattHourMeterCollector collects and publishes metrics for its ECHONET Lite device class.
type WattHourMeterCollector struct {
	*collector
}

// NewWattHourMeterCollector creates a WattHourMeterCollector.
func NewWattHourMeterCollector(
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.WattHourMeter, error),
	interval time.Duration,
	targets []echonetlite.Device,
) *WattHourMeterCollector {
	energy := newPropertyMetricDescriptor(
		echonetlite.EPCCumulativeElectricEnergy,
		"cumulativeElectricEnergy", "joules", cumulativeReading,
		"echonetlite_watt_hour_meter_electric_energy_joules_total",
		"Cumulative amounts of electric energy measurement value",
		deviceLabels,
	)
	deviceClassName := deviceClassNames[echonetlite.ClassWattHourMeter]
	descs := []metricDescriptor{energy}
	superClass := newSuperClassMetrics(deviceClassName)
	descs = append(descs, superClass.descriptors()...)
	return &WattHourMeterCollector{
		collector: newCollector(interval, targets, descs, get,
			func(device echonetlite.Device, reading *echonetlite.WattHourMeter) []prometheus.Metric {
				host, eoj := device.Host(), device.EOJ().String()
				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(energy.desc, prometheus.CounterValue, float64(reading.CumulativeElectricEnergy)*reading.CumulativeAmountsOfElectricEnergyUnit*joulesPerKilowattHour, host, eoj),
				}
				return superClass.appendSamples(metrics, reading.SuperClass, host, eoj)
			},
		),
	}
}
