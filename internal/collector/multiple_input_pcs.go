package collector

import (
	"context"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// MultipleInputPCSCollector collects and publishes metrics for its ECHONET Lite class.
type MultipleInputPCSCollector struct {
	*instanceCollector
}

// NewMultipleInputPCSCollector creates a MultipleInputPCSCollector.
func NewMultipleInputPCSCollector(
	ctx context.Context,
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.MultipleInputPCS, error),
	deviceInstance echonetlite.Instance,
) *MultipleInputPCSCollector {
	instantaneousElectricPower := buildMetricDescriptor(
		echonetlite.EPCMultipleInputPCSInstantaneousElectricPower,
		"instantaneousElectricPower", "watts", instantaneousReading,
		"echonetlite_multiple_input_pcs_electric_power_watts",
		"Measured instantaneous electric power",
		"", nil, deviceInstance, "",
	)
	normalDirectionElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCMultipleInputPCSNormalDirectionElectricEnergy,
		"normalDirectionElectricEnergy", "joules", cumulativeReading,
		"echonetlite_multiple_input_pcs_normal_direction_electric_energy_joules_total",
		"Measured cumulative amount of electric energy (normal direction)",
		"", nil, deviceInstance, "",
	)
	reverseDirectionElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCMultipleInputPCSReverseDirectionElectricEnergy,
		"reverseDirectionElectricEnergy", "joules", cumulativeReading,
		"echonetlite_multiple_input_pcs_reverse_direction_electric_energy_joules_total",
		"Measured cumulative amount of electric energy (reverse direction)",
		"", nil, deviceInstance, "",
	)
	const classShortName = "multiple_input_pcs"
	prefix := "echonetlite_" + classShortName + "_"
	powerSystemInterconnectionStatus := buildMetricDescriptor(0xD0, "powerSystemInterconnectionStatus", "", gaugeReading,
		prefix+"power_system_interconnection_status", "System interconnection status", `{"0":"System-interconnected type (reverse power flow acceptable)","1":"Independent type","2":"System-interconnected type (reverse power flow not acceptable)"}`, nil, deviceInstance, "")
	descs := []metricDescriptor{
		instantaneousElectricPower, normalDirectionElectricEnergy, reverseDirectionElectricEnergy,
		powerSystemInterconnectionStatus,
	}
	superClass := newSuperClassMetrics(classShortName, deviceInstance)
	descs = append(descs, superClass.descriptors()...)
	return &MultipleInputPCSCollector{
		instanceCollector: newInstanceCollector(ctx, deviceInstance, descs, get,
			func(reading *echonetlite.MultipleInputPCS) []prometheus.Metric {

				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(instantaneousElectricPower.desc, prometheus.GaugeValue, float64(reading.InstantaneousElectricPower)),
					prometheus.MustNewConstMetric(normalDirectionElectricEnergy.desc, prometheus.CounterValue, float64(reading.NormalDirectionElectricEnergy)*joulesPerWattHour),
					prometheus.MustNewConstMetric(reverseDirectionElectricEnergy.desc, prometheus.CounterValue, float64(reading.ReverseDirectionElectricEnergy)*joulesPerWattHour),
				}

				if value := reading.PowerSystemInterconnectionStatus; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(powerSystemInterconnectionStatus.desc, prometheus.GaugeValue, float64(*value)))
				}
				return superClass.appendSamples(metrics, reading.SuperClass)
			},
		),
	}
}
