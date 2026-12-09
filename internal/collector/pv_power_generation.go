package collector

import (
	"context"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// PVPowerGenerationCollector collects and publishes metrics for its ECHONET Lite class.
type PVPowerGenerationCollector struct {
	*instanceCollector
}

// NewPVPowerGenerationCollector creates a PVPowerGenerationCollector.
func NewPVPowerGenerationCollector(
	ctx context.Context,
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.PVPowerGeneration, error),
	deviceInstance echonetlite.Instance,
) *PVPowerGenerationCollector {
	instantaneousElectricPowerGeneration := buildMetricDescriptor(
		echonetlite.EPCInstantaneousElectricPowerGeneration,
		"instantaneousElectricPowerGeneration", "watts", instantaneousReading,
		"echonetlite_pv_power_generation_electric_power_generation_watts",
		"Measured instantaneous amount of electricity generated",
		"", nil, deviceInstance, "",
	)
	cumulativeElectricEnergyOfGeneration := buildMetricDescriptor(
		echonetlite.EPCCumulativeElectricEnergyOfGeneration,
		"cumulativeElectricEnergyOfGeneration", "joules", cumulativeReading,
		"echonetlite_pv_power_generation_electric_energy_of_generation_joules_total",
		"Measured cumulative amount of electric energy generated",
		"", nil, deviceInstance, "",
	)
	const classShortName = "pv_power_generation"
	prefix := "echonetlite_" + classShortName + "_"
	outputPowerControl1 := buildMetricDescriptor(0xA0, "outputPowerControl1", "ratio", gaugeReading,
		prefix+"output_power_control1_ratio", "Output power control setting 1", "", nil, deviceInstance, "")
	outputPowerControl2 := buildMetricDescriptor(0xA1, "outputPowerControl2", "watts", gaugeReading,
		prefix+"output_power_control2_watts", "Output power control setting 2", "", nil, deviceInstance, "")
	upperLimitClip := buildMetricDescriptor(0xB4, "upperLimitClip", "watts", gaugeReading,
		prefix+"upper_limit_clip_watts", "Upper limit clip setting value", "", nil, deviceInstance, "")
	approvedCapacity := buildMetricDescriptor(0xC3, "approvedCapacity", "watts", gaugeReading,
		prefix+"approved_capacity_watts", "Capacity approved by equipment", "", nil, deviceInstance, "")
	powerSystemInterconnectionStatus := buildMetricDescriptor(0xD0, "powerSystemInterconnectionStatus", "", gaugeReading,
		prefix+"power_system_interconnection_status", "System-interconnected type", `{"0":"System-interconnected type (reverse power flow acceptable)","1":"Independent type","2":"System-interconnected type (reverse power flow not acceptable)","3":"Unknown"}`, nil, deviceInstance, "")
	outputPowerRestraintStatus := buildMetricDescriptor(0xD1, "outputPowerRestraintStatus", "", gaugeReading,
		prefix+"output_power_restraint_status", "Output power restraint status", `{"65":"Ongoing restraint (output power control)","66":"Ongoing restraint (except output power control)","67":"Ongoing restraint (reason for restraint is unknown)","68":"Not restraining","69":"Unknown"}`, nil, deviceInstance, "")
	cumulativeElectricEnergySold := buildMetricDescriptor(0xE3, "cumulativeElectricEnergySold", "joules", cumulativeReading,
		prefix+"electric_energy_sold_joules_total", "Measured cumulative amount of electric energy sold", "", nil, deviceInstance, "")
	powerGenerationOutputLimit1 := buildMetricDescriptor(0xE5, "powerGenerationOutputLimit1", "ratio", gaugeReading,
		prefix+"power_generation_output_limit1_ratio", "Power generation output limit setting 1", "", nil, deviceInstance, "")
	powerGenerationOutputLimit2 := buildMetricDescriptor(0xE6, "powerGenerationOutputLimit2", "watts", gaugeReading,
		prefix+"power_generation_output_limit2_watts", "Power generation output limit setting 2", "", nil, deviceInstance, "")
	limitElectricEnergySold := buildMetricDescriptor(0xE7, "limitElectricEnergySold", "watts", gaugeReading,
		prefix+"limit_electric_energy_sold_watts", "Limit setting for the amount of electricity sold", "", nil, deviceInstance, "")
	ratedElectricPowerOfgeneration := buildMetricDescriptor(0xE8, "ratedElectricPowerOfgeneration", "watts", gaugeReading,
		prefix+"rated_electric_power_ofgeneration_watts", "Rated power generation output (System-interconnected)", "", nil, deviceInstance, "")
	ratedElectricPowerOfgenerationIndependent := buildMetricDescriptor(0xE9, "ratedElectricPowerOfgenerationIndependent", "watts", gaugeReading,
		prefix+"rated_electric_power_ofgeneration_independent_watts", "Rated power generation output (Independent)", "", nil, deviceInstance, "")
	descs := []metricDescriptor{
		instantaneousElectricPowerGeneration, cumulativeElectricEnergyOfGeneration,
		outputPowerControl1,
		outputPowerControl2, upperLimitClip, approvedCapacity, powerSystemInterconnectionStatus, outputPowerRestraintStatus,
		cumulativeElectricEnergySold, powerGenerationOutputLimit1, powerGenerationOutputLimit2, limitElectricEnergySold, ratedElectricPowerOfgeneration,
		ratedElectricPowerOfgenerationIndependent,
	}
	superClass := newSuperClassMetrics(classShortName, deviceInstance)
	descs = append(descs, superClass.descriptors()...)
	return &PVPowerGenerationCollector{
		instanceCollector: newInstanceCollector(ctx, deviceInstance, descs, get,
			func(reading *echonetlite.PVPowerGeneration) []prometheus.Metric {

				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(instantaneousElectricPowerGeneration.desc, prometheus.GaugeValue, float64(reading.InstantaneousElectricPowerGeneration)),
					prometheus.MustNewConstMetric(cumulativeElectricEnergyOfGeneration.desc, prometheus.CounterValue, float64(reading.CumulativeElectricEnergyOfGeneration)*joulesPerWattHour),
				}

				if value := reading.OutputPowerControl1; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(outputPowerControl1.desc, prometheus.GaugeValue, float64(*value)*0.01))
				}
				if value := reading.OutputPowerControl2; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(outputPowerControl2.desc, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.UpperLimitClip; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(upperLimitClip.desc, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.ApprovedCapacity; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(approvedCapacity.desc, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.PowerSystemInterconnectionStatus; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(powerSystemInterconnectionStatus.desc, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.OutputPowerRestraintStatus; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(outputPowerRestraintStatus.desc, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.CumulativeElectricEnergySold; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(cumulativeElectricEnergySold.desc, prometheus.CounterValue, float64(*value)*joulesPerWattHour))
				}
				if value := reading.PowerGenerationOutputLimit1; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(powerGenerationOutputLimit1.desc, prometheus.GaugeValue, float64(*value)*0.01))
				}
				if value := reading.PowerGenerationOutputLimit2; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(powerGenerationOutputLimit2.desc, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.LimitElectricEnergySold; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(limitElectricEnergySold.desc, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.RatedElectricPowerOfgeneration; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(ratedElectricPowerOfgeneration.desc, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.RatedElectricPowerOfgenerationIndependent; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(ratedElectricPowerOfgenerationIndependent.desc, prometheus.GaugeValue, float64(*value)))
				}
				return superClass.appendSamples(metrics, reading.SuperClass)
			},
		),
	}
}
