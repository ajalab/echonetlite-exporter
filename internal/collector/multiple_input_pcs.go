package collector

import (
	"context"
	"time"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// MultipleInputPCSCollector collects and publishes metrics for its ECHONET Lite class.
type MultipleInputPCSCollector struct {
	*instanceCollector
}

// NewMultipleInputPCSCollector creates a MultipleInputPCSCollector.
func NewMultipleInputPCSCollector(
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.MultipleInputPCS, error),
	interval time.Duration,
	deviceInstances []echonetlite.Instance,
) *MultipleInputPCSCollector {
	instantaneousElectricPower := newPropertyMetricDescriptor(
		echonetlite.EPCMultipleInputPCSInstantaneousElectricPower,
		"instantaneousElectricPower", "watts", instantaneousReading,
		"echonetlite_multiple_input_pcs_electric_power_watts",
		"Measured instantaneous electric power",
		instanceLabels,
	)
	normalDirectionElectricEnergy := newPropertyMetricDescriptor(
		echonetlite.EPCMultipleInputPCSNormalDirectionElectricEnergy,
		"normalDirectionElectricEnergy", "joules", cumulativeReading,
		"echonetlite_multiple_input_pcs_normal_direction_electric_energy_joules_total",
		"Measured cumulative amount of electric energy (normal direction)",
		instanceLabels,
	)
	reverseDirectionElectricEnergy := newPropertyMetricDescriptor(
		echonetlite.EPCMultipleInputPCSReverseDirectionElectricEnergy,
		"reverseDirectionElectricEnergy", "joules", cumulativeReading,
		"echonetlite_multiple_input_pcs_reverse_direction_electric_energy_joules_total",
		"Measured cumulative amount of electric energy (reverse direction)",
		instanceLabels,
	)
	const classShortName = "multiple_input_pcs"
	prefix := "echonetlite_" + classShortName + "_"
	powerSystemInterconnectionStatus := newPropertyMetricDescriptorWithValues(0xD0, "powerSystemInterconnectionStatus",
		prefix+"power_system_interconnection_status", "System interconnection status", `{"0":"System-interconnected type (reverse power flow acceptable)","1":"Independent type","2":"System-interconnected type (reverse power flow not acceptable)"}`)
	descs := []metricDescriptor{
		instantaneousElectricPower, normalDirectionElectricEnergy, reverseDirectionElectricEnergy,
		powerSystemInterconnectionStatus,
	}
	superClass := newSuperClassMetrics(classShortName)
	descs = append(descs, superClass.descriptors()...)
	return &MultipleInputPCSCollector{
		instanceCollector: newInstanceCollector(interval, deviceInstances, descs, get,
			func(deviceInstance echonetlite.Instance, reading *echonetlite.MultipleInputPCS) []prometheus.Metric {
				host, eoj := deviceInstance.Host(), deviceInstance.EOJ().String()
				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(instantaneousElectricPower.desc, prometheus.GaugeValue, float64(reading.InstantaneousElectricPower), host, eoj),
					prometheus.MustNewConstMetric(normalDirectionElectricEnergy.desc, prometheus.CounterValue, float64(reading.NormalDirectionElectricEnergy)*joulesPerWattHour, host, eoj),
					prometheus.MustNewConstMetric(reverseDirectionElectricEnergy.desc, prometheus.CounterValue, float64(reading.ReverseDirectionElectricEnergy)*joulesPerWattHour, host, eoj),
				}

				if value := reading.PowerSystemInterconnectionStatus; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(powerSystemInterconnectionStatus.desc, prometheus.GaugeValue, float64(*value), host, eoj))
				}
				return superClass.appendSamples(metrics, reading.SuperClass, host, eoj)
			},
		),
	}
}
