package collector

import (
	"context"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// StorageBatteryCollector collects and publishes metrics for its ECHONET Lite class.
type StorageBatteryCollector struct {
	*instanceCollector
}

// NewStorageBatteryCollector creates a StorageBatteryCollector.
func NewStorageBatteryCollector(
	ctx context.Context,
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.StorageBattery, error),
	deviceInstance echonetlite.Instance,
) *StorageBatteryCollector {
	acChargeableElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCACChargeableElectricEnergy,
		"echonetlite_storage_battery_ac_chargeable_electric_energy_joules",
		"AC chargeable electric energy",
		"", nil, deviceInstance,
	)
	acDischargeableElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCACDischargeableElectricEnergy,
		"echonetlite_storage_battery_ac_dischargeable_electric_energy_joules",
		"AC dischargeable electric energy",
		"", nil, deviceInstance,
	)
	acCumulativeChargingElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCACCumulativeChargingElectricEnergy,
		"echonetlite_storage_battery_ac_charging_electric_energy_joules_total",
		"AC measured cumulative charging electric energy",
		"", nil, deviceInstance,
	)
	acCumulativeDischargingElectricEnergy := buildMetricDescriptor(
		echonetlite.EPCACCumulativeDischargingElectricEnergy,
		"echonetlite_storage_battery_ac_discharging_electric_energy_joules_total",
		"AC measured cumulative discharging electric energy",
		"", nil, deviceInstance,
	)
	boundsLabels := []string{"bound"}
	const prefix = "echonetlite_storage_battery_"
	acEffectiveChargingCapacity := buildMetricDescriptor(0xA0,
		prefix+"ac_effective_charging_capacity_joules", "AC effective capacity (charging)", "", nil, deviceInstance)
	acEffectiveDischargingCapacity := buildMetricDescriptor(0xA1,
		prefix+"ac_effective_discharging_capacity_joules", "AC effective capacity (discharging)", "", nil, deviceInstance)
	acChargeableCapacity := buildMetricDescriptor(0xA2,
		prefix+"ac_chargeable_capacity_joules", "AC chargeable capacity", "", nil, deviceInstance)
	acDischargeableCapacity := buildMetricDescriptor(0xA3,
		prefix+"ac_dischargeable_capacity_joules", "AC dischargeable capacity", "", nil, deviceInstance)
	acChargeUpperLimit := buildMetricDescriptor(0xA6,
		prefix+"ac_charge_upper_limit_ratio", "AC charge upper limit setting", "", nil, deviceInstance)
	acDischargeLowerLimit := buildMetricDescriptor(0xA7,
		prefix+"ac_discharge_lower_limit_ratio", "AC discharge lower limit setting", "", nil, deviceInstance)
	acTargetChargingElectricEnergy := buildMetricDescriptor(0xAA,
		prefix+"ac_target_charging_electric_energy_joules", "AC charge amount setting value", "", nil, deviceInstance)
	acTargetDischargingElectricEnergy := buildMetricDescriptor(0xAB,
		prefix+"ac_target_discharging_electric_energy_joules", "AC discharge amount setting value", "", nil, deviceInstance)
	chargingMethod := buildMetricDescriptor(0xC1,
		prefix+"charging_method", "Charging method",
		`{"0":"Others","1":"Maximum charging electric energy charting","2":"Surplus electric energy charging",`+
			`"3":"Designated electric energy charging","4":"Designated current power charging"}`, nil, deviceInstance)
	dischargingMethod := buildMetricDescriptor(0xC2,
		prefix+"discharging_method", "Discharging method",
		`{"0":"Others","1":"Maximum discharge electric energy discharging","2":"Load following discharge",`+
			`"3":"Designated electric energy discharging","4":"Designated current power discharging"}`, nil, deviceInstance)
	acRatedElectricEnergy := buildMetricDescriptor(0xC7,
		prefix+"ac_rated_electric_energy_joules", "AC rated electric energy", "", nil, deviceInstance)
	minimumAndMaximumChargingElectricPower := buildMetricDescriptor(0xC8,
		prefix+"minimum_and_maximum_charging_electric_power_watts", "Minimum/maximum charging electric power", "", boundsLabels, deviceInstance)
	minimumAndMaximumDischargingElectricPower := buildMetricDescriptor(0xC9,
		prefix+"minimum_and_maximum_discharging_electric_power_watts", "Minimum/maximum discharging electric power", "", boundsLabels, deviceInstance)
	minimumAndMaximumChargingCurrent := buildMetricDescriptor(0xCA,
		prefix+"minimum_and_maximum_charging_current_amperes", "Minimum/maximum charging current", "", boundsLabels, deviceInstance)
	minimumAndMaximumDischargingCurrent := buildMetricDescriptor(0xCB,
		prefix+"minimum_and_maximum_discharging_current_amperes", "Minimum/maximum discharging current", "", boundsLabels, deviceInstance)
	const permissionValues = `{"65":"Permitted","66":"Prohibited"}`
	reInterconnectionPermission := buildMetricDescriptor(0xCC,
		prefix+"re_interconnection_permission", "Re-interconnection permission setting", permissionValues, nil, deviceInstance)
	operationPermission := buildMetricDescriptor(0xCD,
		prefix+"operation_permission", "Operation permission setting", permissionValues, nil, deviceInstance)
	independentOperationPermission := buildMetricDescriptor(0xCE,
		prefix+"independent_operation_permission", "Independent operation permission setting", permissionValues, nil, deviceInstance)
	const operationModeValues = `{"64":"Other","65":"Rapid charging","66":"Charging","67":"Discharging",` +
		`"68":"Standby","69":"Test","70":"Automatic","72":"Restart","73":"Effective capacity recalculation processing"}`
	actualOperationMode := buildMetricDescriptor(0xCF,
		prefix+"actual_operation_mode", "Working operation status", operationModeValues, nil, deviceInstance)
	ratedElectricEnergy := buildMetricDescriptor(0xD0,
		prefix+"rated_electric_energy_joules", "Rated electric energy", "", nil, deviceInstance)
	ratedCapacity := buildMetricDescriptor(0xD1,
		prefix+"rated_capacity_coulombs", "Rated capacity", "", nil, deviceInstance)
	ratedVoltage := buildMetricDescriptor(0xD2,
		prefix+"rated_voltage_volts", "Rated voltage", "", nil, deviceInstance)
	instantaneousChargingAndDischargingElectricPower := buildMetricDescriptor(0xD3,
		prefix+"charging_and_discharging_electric_power_watts", "Measured instantaneous charging/discharging electric energy", "", nil, deviceInstance)
	instantaneousChargingAndDischargingCurrent := buildMetricDescriptor(0xD4,
		prefix+"charging_and_discharging_current_amperes", "Measured instantaneous charging/discharging current", "", nil, deviceInstance)
	instantaneousChargingAndDischargingVoltage := buildMetricDescriptor(0xD5,
		prefix+"charging_and_discharging_voltage_volts", "Measured instantaneous charging/discharging voltage", "", nil, deviceInstance)
	cumulativeDischargingElectricEnergy := buildMetricDescriptor(0xD6,
		prefix+"discharging_electric_energy_joules_total", "Measured cumulative discharging electric energy", "", nil, deviceInstance)
	cumulativeChargingElectricEnergy := buildMetricDescriptor(0xD8,
		prefix+"charging_electric_energy_joules_total", "Measured cumulative charging electric energy", "", nil, deviceInstance)
	operationMode := buildMetricDescriptor(0xDA,
		prefix+"operation_mode", "Operation mode setting", operationModeValues, nil, deviceInstance)
	powerSystemInterconnectionStatus := buildMetricDescriptor(0xDB,
		prefix+"power_system_interconnection_status", "System-interconnected type", `{"0":"System interconnection (reverse power flow acceptable)","1":"Independent type","2":"System-interconnected type (reverse power flow not acceptable)"}`, nil, deviceInstance)
	minimumAndMaximumChargingPowerAtIndependent := buildMetricDescriptor(0xDC,
		prefix+"minimum_and_maximum_charging_power_at_independent_watts", "Minimum/maximum charging power (Independent)", "", boundsLabels, deviceInstance)
	minimumAndMaximumDischargingPowerAtIndependent := buildMetricDescriptor(0xDD,
		prefix+"minimum_and_maximum_discharging_power_at_independent_watts", "Minimum/maximum discharging power (Independent)", "", boundsLabels, deviceInstance)
	minimumAndMaximumChargingCurrentAtIndependent := buildMetricDescriptor(0xDE,
		prefix+"minimum_and_maximum_charging_current_at_independent_amperes", "Minimum/maximum charging current (Independent)", "", boundsLabels, deviceInstance)
	minimumAndMaximumDischargingCurrentAtIndependent := buildMetricDescriptor(0xDF,
		prefix+"minimum_and_maximum_discharging_current_at_independent_amperes", "Minimum/maximum discharging current (Independent)", "", boundsLabels, deviceInstance)
	remainingCapacity1 := buildMetricDescriptor(0xE2,
		prefix+"remaining_capacity1_joules", "Remaining stored electricity 1", "", nil, deviceInstance)
	remainingCapacity2 := buildMetricDescriptor(0xE3,
		prefix+"remaining_capacity2_coulombs", "Remaining stored electricity 2", "", nil, deviceInstance)
	remainingCapacity3 := buildMetricDescriptor(0xE4,
		prefix+"remaining_capacity3_ratio", "Remaining stored electricity 3", "", nil, deviceInstance)
	batteryHealthState := buildMetricDescriptor(0xE5,
		prefix+"battery_health_state_ratio", "Battery state of health", "", nil, deviceInstance)
	descs := []*prometheus.Desc{
		acChargeableElectricEnergy, acDischargeableElectricEnergy, acCumulativeChargingElectricEnergy, acCumulativeDischargingElectricEnergy,
		acEffectiveChargingCapacity,
		acEffectiveDischargingCapacity, acChargeableCapacity, acDischargeableCapacity, acChargeUpperLimit, acDischargeLowerLimit,
		acTargetChargingElectricEnergy, acTargetDischargingElectricEnergy, chargingMethod, dischargingMethod, acRatedElectricEnergy,
		minimumAndMaximumChargingElectricPower, minimumAndMaximumDischargingElectricPower, minimumAndMaximumChargingCurrent, minimumAndMaximumDischargingCurrent, reInterconnectionPermission,
		operationPermission, independentOperationPermission, actualOperationMode, ratedElectricEnergy, ratedCapacity,
		ratedVoltage, instantaneousChargingAndDischargingElectricPower, instantaneousChargingAndDischargingCurrent, instantaneousChargingAndDischargingVoltage, cumulativeDischargingElectricEnergy,
		cumulativeChargingElectricEnergy, operationMode, powerSystemInterconnectionStatus, minimumAndMaximumChargingPowerAtIndependent, minimumAndMaximumDischargingPowerAtIndependent,
		minimumAndMaximumChargingCurrentAtIndependent, minimumAndMaximumDischargingCurrentAtIndependent, remainingCapacity1, remainingCapacity2, remainingCapacity3,
		batteryHealthState,
	}
	superClass := newSuperClassMetrics(deviceInstance)
	descs = append(descs, superClass.descriptors()...)
	return &StorageBatteryCollector{
		instanceCollector: newInstanceCollector(ctx, deviceInstance, descs, get,
			func(reading *echonetlite.StorageBattery) []prometheus.Metric {

				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(acChargeableElectricEnergy, prometheus.GaugeValue, float64(reading.ACChargeableElectricEnergy)*joulesPerWattHour),
					prometheus.MustNewConstMetric(acDischargeableElectricEnergy, prometheus.GaugeValue, float64(reading.ACDischargeableElectricEnergy)*joulesPerWattHour),
					prometheus.MustNewConstMetric(acCumulativeChargingElectricEnergy, prometheus.CounterValue, float64(reading.ACCumulativeChargingElectricEnergy)*joulesPerWattHour),
					prometheus.MustNewConstMetric(acCumulativeDischargingElectricEnergy, prometheus.CounterValue, float64(reading.ACCumulativeDischargingElectricEnergy)*joulesPerWattHour),
				}

				if value := reading.ACEffectiveChargingCapacity; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acEffectiveChargingCapacity, prometheus.GaugeValue, float64(*value)*joulesPerWattHour))
				}
				if value := reading.ACEffectiveDischargingCapacity; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acEffectiveDischargingCapacity, prometheus.GaugeValue, float64(*value)*joulesPerWattHour))
				}
				if value := reading.ACChargeableCapacity; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acChargeableCapacity, prometheus.GaugeValue, float64(*value)*joulesPerWattHour))
				}
				if value := reading.ACDischargeableCapacity; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acDischargeableCapacity, prometheus.GaugeValue, float64(*value)*joulesPerWattHour))
				}
				if value := reading.ACChargeUpperLimit; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acChargeUpperLimit, prometheus.GaugeValue, float64(*value)*0.01))
				}
				if value := reading.ACDischargeLowerLimit; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acDischargeLowerLimit, prometheus.GaugeValue, float64(*value)*0.01))
				}
				if value := reading.ACTargetChargingElectricEnergy; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acTargetChargingElectricEnergy, prometheus.GaugeValue, float64(*value)*joulesPerWattHour))
				}
				if value := reading.ACTargetDischargingElectricEnergy; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acTargetDischargingElectricEnergy, prometheus.GaugeValue, float64(*value)*joulesPerWattHour))
				}
				if value := reading.ChargingMethod; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(chargingMethod, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.DischargingMethod; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(dischargingMethod, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.ACRatedElectricEnergy; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(acRatedElectricEnergy, prometheus.GaugeValue, float64(*value)*joulesPerWattHour))
				}
				bounds := [2]string{"min", "max"}
				for _, field := range []struct {
					desc   *prometheus.Desc
					values [2]*uint32
				}{
					{minimumAndMaximumChargingElectricPower, reading.MinimumAndMaximumChargingElectricPower},
					{minimumAndMaximumDischargingElectricPower, reading.MinimumAndMaximumDischargingElectricPower},
					{minimumAndMaximumChargingPowerAtIndependent, reading.MinimumAndMaximumChargingPowerAtIndependent},
					{minimumAndMaximumDischargingPowerAtIndependent, reading.MinimumAndMaximumDischargingPowerAtIndependent},
				} {
					for i, value := range field.values {
						if value != nil {
							metrics = append(metrics, prometheus.MustNewConstMetric(field.desc, prometheus.GaugeValue, float64(*value), bounds[i]))
						}
					}
				}
				for _, field := range []struct {
					desc   *prometheus.Desc
					values [2]*uint16
				}{
					{minimumAndMaximumChargingCurrent, reading.MinimumAndMaximumChargingCurrent},
					{minimumAndMaximumDischargingCurrent, reading.MinimumAndMaximumDischargingCurrent},
					{minimumAndMaximumChargingCurrentAtIndependent, reading.MinimumAndMaximumChargingCurrentAtIndependent},
					{minimumAndMaximumDischargingCurrentAtIndependent, reading.MinimumAndMaximumDischargingCurrentAtIndependent},
				} {
					for i, value := range field.values {
						if value != nil {
							metrics = append(metrics, prometheus.MustNewConstMetric(field.desc, prometheus.GaugeValue, float64(*value)*0.1, bounds[i]))
						}
					}
				}
				if value := reading.ReInterconnectionPermission; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(reInterconnectionPermission, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.OperationPermission; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(operationPermission, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.IndependentOperationPermission; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(independentOperationPermission, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.ActualOperationMode; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(actualOperationMode, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.RatedElectricEnergy; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(ratedElectricEnergy, prometheus.GaugeValue, float64(*value)*joulesPerWattHour))
				}
				if value := reading.RatedCapacity; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(ratedCapacity, prometheus.GaugeValue, float64(*value)*360))
				}
				if value := reading.RatedVoltage; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(ratedVoltage, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.InstantaneousChargingAndDischargingElectricPower; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousChargingAndDischargingElectricPower, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.InstantaneousChargingAndDischargingCurrent; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousChargingAndDischargingCurrent, prometheus.GaugeValue, float64(*value)*0.1))
				}
				if value := reading.InstantaneousChargingAndDischargingVoltage; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousChargingAndDischargingVoltage, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.CumulativeDischargingElectricEnergy; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(cumulativeDischargingElectricEnergy, prometheus.CounterValue, float64(*value)*joulesPerWattHour))
				}
				if value := reading.CumulativeChargingElectricEnergy; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(cumulativeChargingElectricEnergy, prometheus.CounterValue, float64(*value)*joulesPerWattHour))
				}
				if value := reading.OperationMode; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(operationMode, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.PowerSystemInterconnectionStatus; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(powerSystemInterconnectionStatus, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.RemainingCapacity1; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(remainingCapacity1, prometheus.GaugeValue, float64(*value)*joulesPerWattHour))
				}
				if value := reading.RemainingCapacity2; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(remainingCapacity2, prometheus.GaugeValue, float64(*value)*360))
				}
				if value := reading.RemainingCapacity3; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(remainingCapacity3, prometheus.GaugeValue, float64(*value)*0.01))
				}
				if value := reading.BatteryHealthState; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(batteryHealthState, prometheus.GaugeValue, float64(*value)*0.01))
				}
				return superClass.appendSamples(metrics, reading.SuperClass)
			},
		),
	}
}
