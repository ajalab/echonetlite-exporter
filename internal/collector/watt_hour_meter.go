package collector

import (
	"context"
	"time"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// WattHourMeterCollector collects and publishes metrics for its ECHONET Lite class.
type WattHourMeterCollector struct {
	*deviceObjectCollector
}

// NewWattHourMeterCollector creates a WattHourMeterCollector.
func NewWattHourMeterCollector(
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.WattHourMeter, error),
	interval time.Duration,
	targets []echonetlite.DeviceObject,
) *WattHourMeterCollector {
	cumulativeElectricEnergy := newPropertyMetricDescriptor(
		echonetlite.EPCCumulativeElectricEnergy,
		"cumulativeElectricEnergy", "joules", cumulativeReading,
		"echonetlite_watt_hour_meter_electric_energy_joules_total",
		"Cumulative amounts of electric energy measurement value",
		deviceObjectLabels,
	)
	descs := []metricDescriptor{cumulativeElectricEnergy}
	superClass := newSuperClassMetrics("watt_hour_meter")
	descs = append(descs, superClass.descriptors()...)
	return &WattHourMeterCollector{
		deviceObjectCollector: newDeviceObjectCollector(interval, targets, descs, get,
			func(deviceObject echonetlite.DeviceObject, reading *echonetlite.WattHourMeter) []prometheus.Metric {
				host, eoj := deviceObject.Host(), deviceObject.EOJ().String()
				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(cumulativeElectricEnergy.desc, prometheus.CounterValue, float64(reading.CumulativeElectricEnergy)*reading.CumulativeAmountsOfElectricEnergyUnit*joulesPerKilowattHour, host, eoj),
				}
				return superClass.appendSamples(metrics, reading.SuperClass, host, eoj)
			},
		),
	}
}
