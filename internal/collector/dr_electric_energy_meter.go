package collector

import (
	"context"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// DRElectricEnergyMeterCollector collects and publishes metrics for its ECHONET Lite class.
type DRElectricEnergyMeterCollector struct {
	*instanceCollector
}

// NewDRElectricEnergyMeterCollector creates a DRElectricEnergyMeterCollector.
func NewDRElectricEnergyMeterCollector(
	ctx context.Context,
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.DRElectricEnergyMeter, error),
	deviceInstance echonetlite.Instance,
) *DRElectricEnergyMeterCollector {
	acInstantaneousElectricPower := buildMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterACInstantaneousElectricPower,
		"acInstantaneousElectricPower", "watts", instantaneousReading,
		"echonetlite_dr_electric_energy_meter_ac_electric_power_watts",
		"Measured instantaneous electric power (AC input/output)",
		"", nil, deviceInstance, "",
	)
	independentOperationInstantaneousElectricPower := buildMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterIndependentOperationInstantaneousElectricPower,
		"independentOperationInstantaneousElectricPower", "watts", instantaneousReading,
		"echonetlite_dr_electric_energy_meter_independent_operation_electric_power_watts",
		"Measured instantaneous electric power (output during a power outage)",
		"", nil, deviceInstance, "",
	)
	acInputCumulativeElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterACInputCumulativeElectricEnergy,
		"acInputCumulativeElectricEnergy", "joules", cumulativeReading,
		"echonetlite_dr_electric_energy_meter_ac_input_electric_energy_joules_total",
		"Measured cumulative amounts of electric energy (AC input)",
		"", nil, deviceInstance, "",
	)
	acOutputCumulativeElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterACOutputCumulativeElectricEnergy,
		"acOutputCumulativeElectricEnergy", "joules", cumulativeReading,
		"echonetlite_dr_electric_energy_meter_ac_output_electric_energy_joules_total",
		"Measured cumulative amounts of electric energy (AC output)",
		"", nil, deviceInstance, "",
	)
	independentOperationCumulativeElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterIndependentOperationCumulativeElectricEnergy,
		"independentOperationCumulativeElectricEnergy", "joules", cumulativeReading,
		"echonetlite_dr_electric_energy_meter_independent_operation_electric_energy_joules_total",
		"Measured cumulative amounts of electric energy (output during a power outage)",
		"", nil, deviceInstance, "",
	)
	const classShortName = "dr_electric_energy_meter"
	prefix := "echonetlite_" + classShortName + "_"
	timeSynchronizationStatus := buildMetricDescriptor(0xDB, "timeSynchronizationStatus", "", gaugeReading,
		prefix+"time_synchronization_status", "Time synchronization status", `{"0":"no time synchronization","1":"time synchronization successful","2":"time synchronization failed","255":"time synchronization function not implemented"}`, nil, deviceInstance, "")
	descs := []metricDescriptor{
		acInstantaneousElectricPower, independentOperationInstantaneousElectricPower, acInputCumulativeElectricEnergy, acOutputCumulativeElectricEnergy, independentOperationCumulativeElectricEnergy,
		timeSynchronizationStatus,
	}
	superClass := newSuperClassMetrics(classShortName, deviceInstance)
	descs = append(descs, superClass.descriptors()...)
	return &DRElectricEnergyMeterCollector{
		instanceCollector: newInstanceCollector(ctx, deviceInstance, descs, get,
			func(reading *echonetlite.DRElectricEnergyMeter) []prometheus.Metric {

				scale := reading.CumulativeAmountsOfElectricEnergyUnit * joulesPerKilowattHour
				var metrics []prometheus.Metric
				if reading.ACInstantaneousElectricPower != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acInstantaneousElectricPower.desc, prometheus.GaugeValue, float64(*reading.ACInstantaneousElectricPower)))
				}
				if reading.IndependentOperationInstantaneousElectricPower != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(independentOperationInstantaneousElectricPower.desc, prometheus.GaugeValue, float64(*reading.IndependentOperationInstantaneousElectricPower)))
				}
				if reading.ACInputCumulativeElectricEnergy != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acInputCumulativeElectricEnergy.desc, prometheus.CounterValue, float64(*reading.ACInputCumulativeElectricEnergy)*scale))
				}
				if reading.ACOutputCumulativeElectricEnergy != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acOutputCumulativeElectricEnergy.desc, prometheus.CounterValue, float64(*reading.ACOutputCumulativeElectricEnergy)*scale))
				}
				if reading.IndependentOperationCumulativeElectricEnergy != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(independentOperationCumulativeElectricEnergy.desc, prometheus.CounterValue, float64(*reading.IndependentOperationCumulativeElectricEnergy)*scale))
				}

				if value := reading.TimeSynchronizationStatus; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(timeSynchronizationStatus.desc, prometheus.GaugeValue, float64(*value)))
				}
				return superClass.appendSamples(metrics, reading.SuperClass)
			},
		),
	}
}
