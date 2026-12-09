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
		"echonetlite_dr_electric_energy_meter_ac_electric_power_watts",
		"Measured instantaneous electric power (AC input/output)",
		"", nil, deviceInstance,
	)
	independentOperationInstantaneousElectricPower := buildMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterIndependentOperationInstantaneousElectricPower,
		"echonetlite_dr_electric_energy_meter_independent_operation_electric_power_watts",
		"Measured instantaneous electric power (output during a power outage)",
		"", nil, deviceInstance,
	)
	acInputCumulativeElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterACInputCumulativeElectricEnergy,
		"echonetlite_dr_electric_energy_meter_ac_input_electric_energy_joules_total",
		"Measured cumulative amounts of electric energy (AC input)",
		"", nil, deviceInstance,
	)
	acOutputCumulativeElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterACOutputCumulativeElectricEnergy,
		"echonetlite_dr_electric_energy_meter_ac_output_electric_energy_joules_total",
		"Measured cumulative amounts of electric energy (AC output)",
		"", nil, deviceInstance,
	)
	independentOperationCumulativeElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterIndependentOperationCumulativeElectricEnergy,
		"echonetlite_dr_electric_energy_meter_independent_operation_electric_energy_joules_total",
		"Measured cumulative amounts of electric energy (output during a power outage)",
		"", nil, deviceInstance,
	)
	const prefix = "echonetlite_dr_electric_energy_meter_"
	timeSynchronizationStatus := buildMetricDescriptor(0xDB,
		prefix+"time_synchronization_status", "Time synchronization status", `{"0":"no time synchronization","1":"time synchronization successful","2":"time synchronization failed","255":"time synchronization function not implemented"}`, nil, deviceInstance)
	descs := []*prometheus.Desc{
		acInstantaneousElectricPower, independentOperationInstantaneousElectricPower, acInputCumulativeElectricEnergy, acOutputCumulativeElectricEnergy, independentOperationCumulativeElectricEnergy,
		timeSynchronizationStatus,
	}
	superClass := newSuperClassMetrics(deviceInstance)
	descs = append(descs, superClass.descriptors()...)
	return &DRElectricEnergyMeterCollector{
		instanceCollector: newInstanceCollector(ctx, deviceInstance, descs, get,
			func(reading *echonetlite.DRElectricEnergyMeter) []prometheus.Metric {

				scale := reading.CumulativeAmountsOfElectricEnergyUnit * joulesPerKilowattHour
				var metrics []prometheus.Metric
				if reading.ACInstantaneousElectricPower != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acInstantaneousElectricPower, prometheus.GaugeValue, float64(*reading.ACInstantaneousElectricPower)))
				}
				if reading.IndependentOperationInstantaneousElectricPower != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(independentOperationInstantaneousElectricPower, prometheus.GaugeValue, float64(*reading.IndependentOperationInstantaneousElectricPower)))
				}
				if reading.ACInputCumulativeElectricEnergy != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acInputCumulativeElectricEnergy, prometheus.CounterValue, float64(*reading.ACInputCumulativeElectricEnergy)*scale))
				}
				if reading.ACOutputCumulativeElectricEnergy != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acOutputCumulativeElectricEnergy, prometheus.CounterValue, float64(*reading.ACOutputCumulativeElectricEnergy)*scale))
				}
				if reading.IndependentOperationCumulativeElectricEnergy != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(independentOperationCumulativeElectricEnergy, prometheus.CounterValue, float64(*reading.IndependentOperationCumulativeElectricEnergy)*scale))
				}

				if value := reading.TimeSynchronizationStatus; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(timeSynchronizationStatus, prometheus.GaugeValue, float64(*value)))
				}
				return superClass.appendSamples(metrics, reading.SuperClass)
			},
		),
	}
}
