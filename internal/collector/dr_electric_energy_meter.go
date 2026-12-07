package collector

import (
	"context"
	"time"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// DRElectricEnergyMeterCollector collects and publishes metrics for its ECHONET Lite class.
type DRElectricEnergyMeterCollector struct {
	*deviceObjectCollector
}

// NewDRElectricEnergyMeterCollector creates a DRElectricEnergyMeterCollector.
func NewDRElectricEnergyMeterCollector(
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.DRElectricEnergyMeter, error),
	interval time.Duration,
	targets []echonetlite.DeviceObject,
) *DRElectricEnergyMeterCollector {
	acInstantaneousElectricPower := newPropertyMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterACInstantaneousElectricPower,
		"acInstantaneousElectricPower", "watts", instantaneousReading,
		"echonetlite_dr_electric_energy_meter_ac_electric_power_watts",
		"Measured instantaneous electric power (AC input/output)",
		deviceObjectLabels,
	)
	independentOperationInstantaneousElectricPower := newPropertyMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterIndependentOperationInstantaneousElectricPower,
		"independentOperationInstantaneousElectricPower", "watts", instantaneousReading,
		"echonetlite_dr_electric_energy_meter_independent_operation_electric_power_watts",
		"Measured instantaneous electric power (output during a power outage)",
		deviceObjectLabels,
	)
	acInputCumulativeElectricEnergy := newPropertyMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterACInputCumulativeElectricEnergy,
		"acInputCumulativeElectricEnergy", "joules", cumulativeReading,
		"echonetlite_dr_electric_energy_meter_ac_input_electric_energy_joules_total",
		"Measured cumulative amounts of electric energy (AC input)",
		deviceObjectLabels,
	)
	acOutputCumulativeElectricEnergy := newPropertyMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterACOutputCumulativeElectricEnergy,
		"acOutputCumulativeElectricEnergy", "joules", cumulativeReading,
		"echonetlite_dr_electric_energy_meter_ac_output_electric_energy_joules_total",
		"Measured cumulative amounts of electric energy (AC output)",
		deviceObjectLabels,
	)
	independentOperationCumulativeElectricEnergy := newPropertyMetricDescriptor(
		echonetlite.EPCDRElectricEnergyMeterIndependentOperationCumulativeElectricEnergy,
		"independentOperationCumulativeElectricEnergy", "joules", cumulativeReading,
		"echonetlite_dr_electric_energy_meter_independent_operation_electric_energy_joules_total",
		"Measured cumulative amounts of electric energy (output during a power outage)",
		deviceObjectLabels,
	)
	const classShortName = "dr_electric_energy_meter"
	prefix := "echonetlite_" + classShortName + "_"
	timeSynchronizationStatus := newPropertyMetricDescriptorWithValues(0xDB, "timeSynchronizationStatus",
		prefix+"time_synchronization_status", "Time synchronization status", `{"0":"no time synchronization","1":"time synchronization successful","2":"time synchronization failed","255":"time synchronization function not implemented"}`)
	descs := []metricDescriptor{
		acInstantaneousElectricPower, independentOperationInstantaneousElectricPower, acInputCumulativeElectricEnergy, acOutputCumulativeElectricEnergy, independentOperationCumulativeElectricEnergy,
		timeSynchronizationStatus,
	}
	superClass := newSuperClassMetrics(classShortName)
	descs = append(descs, superClass.descriptors()...)
	return &DRElectricEnergyMeterCollector{
		deviceObjectCollector: newDeviceObjectCollector(interval, targets, descs, get,
			func(deviceObject echonetlite.DeviceObject, reading *echonetlite.DRElectricEnergyMeter) []prometheus.Metric {
				host, eoj := deviceObject.Host(), deviceObject.EOJ().String()
				scale := reading.CumulativeAmountsOfElectricEnergyUnit * joulesPerKilowattHour
				var metrics []prometheus.Metric
				if reading.ACInstantaneousElectricPower != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acInstantaneousElectricPower.desc, prometheus.GaugeValue, float64(*reading.ACInstantaneousElectricPower), host, eoj))
				}
				if reading.IndependentOperationInstantaneousElectricPower != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(independentOperationInstantaneousElectricPower.desc, prometheus.GaugeValue, float64(*reading.IndependentOperationInstantaneousElectricPower), host, eoj))
				}
				if reading.ACInputCumulativeElectricEnergy != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acInputCumulativeElectricEnergy.desc, prometheus.CounterValue, float64(*reading.ACInputCumulativeElectricEnergy)*scale, host, eoj))
				}
				if reading.ACOutputCumulativeElectricEnergy != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acOutputCumulativeElectricEnergy.desc, prometheus.CounterValue, float64(*reading.ACOutputCumulativeElectricEnergy)*scale, host, eoj))
				}
				if reading.IndependentOperationCumulativeElectricEnergy != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(independentOperationCumulativeElectricEnergy.desc, prometheus.CounterValue, float64(*reading.IndependentOperationCumulativeElectricEnergy)*scale, host, eoj))
				}

				if value := reading.TimeSynchronizationStatus; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(timeSynchronizationStatus.desc, prometheus.GaugeValue, float64(*value), host, eoj))
				}
				return superClass.appendSamples(metrics, reading.SuperClass, host, eoj)
			},
		),
	}
}
