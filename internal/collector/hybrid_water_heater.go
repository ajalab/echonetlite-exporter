package collector

import (
	"context"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// HybridWaterHeaterCollector collects and publishes metrics for its ECHONET Lite class.
type HybridWaterHeaterCollector struct {
	*instanceCollector
}

// NewHybridWaterHeaterCollector creates a HybridWaterHeaterCollector.
func NewHybridWaterHeaterCollector(
	ctx context.Context,
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.HybridWaterHeater, error),
	deviceInstance echonetlite.Instance,
) *HybridWaterHeaterCollector {
	linkageModeForSolarPowerGeneration := buildMetricDescriptor(
		echonetlite.EPCLinkageModeForSolarPowerGeneration,
		"linkageModeForSolarPowerGeneration", "", gaugeReading,
		"echonetlite_hybrid_water_heater_linkage_mode_for_solar_power_generation",
		"Linkage mode setting for solar power generation",
		`{"65":"Mode off","66":"Household consumption","67":"Prioritizing electricity sales","68":"Economic efficiency"}`, nil, deviceInstance, "",
	)
	const waterHeatingValues = `{"65":"Water is heating.","66":"Water is not heating."}`
	waterHeatingStatus := buildMetricDescriptor(
		echonetlite.EPCWaterHeatingStatus,
		"waterHeatingStatus", "", gaugeReading,
		"echonetlite_hybrid_water_heater_water_heating_status",
		"Water heating status",
		waterHeatingValues, nil, deviceInstance, "",
	)
	heaterStatus := buildMetricDescriptor(
		echonetlite.EPCHeaterStatus,
		"heaterStatus", "", gaugeReading,
		"echonetlite_hybrid_water_heater_heater_status",
		"Heater status",
		waterHeatingValues, nil, deviceInstance, "",
	)
	hotWaterSupplyStatus := buildMetricDescriptor(
		echonetlite.EPCHotWaterSupplyStatus,
		"hotWaterSupplyStatus", "", gaugeReading,
		"echonetlite_hybrid_water_heater_hot_water_supply_status",
		"Hot water supply status",
		`{"65":"Supplying hot water","66":"Not supplying hot water"}`, nil, deviceInstance, "",
	)
	remainingWater := buildMetricDescriptor(
		echonetlite.EPCRemainingWater,
		"remainingWater", "cubic_meters", gaugeReading,
		"echonetlite_hybrid_water_heater_remaining_water_cubic_meters",
		"Measured amount of hot water remaining in tank",
		"", nil, deviceInstance, "",
	)
	tankCapacity := buildMetricDescriptor(
		echonetlite.EPCTankCapacity,
		"tankCapacity", "cubic_meters", gaugeReading,
		"echonetlite_hybrid_water_heater_tank_capacity_cubic_meters",
		"Tank capacity",
		"", nil, deviceInstance, "",
	)
	const classShortName = "hybrid_water_heater"
	prefix := "echonetlite_" + classShortName + "_"
	automaticWaterHeating := buildMetricDescriptor(0xB0, "automaticWaterHeating", "", gaugeReading,
		prefix+"automatic_water_heating", "Automatic water heating setting", `{"65":"Automatic water heating","66":"Manual water heating","67":"Water heating manual stop"}`, nil, deviceInstance, "")
	hotWaterSupplyModeForAuxiliaryHeatSourceMachine := buildMetricDescriptor(0xB6, "hotWaterSupplyModeForAuxiliaryHeatSourceMachine", "", gaugeReading,
		prefix+"hot_water_supply_mode_for_auxiliary_heat_source_machine", "Hot water supply mode setting for auxiliary heat source machine", `{"65":"Set","66":"No setting"}`, nil, deviceInstance, "")
	heaterModeForAuxiliaryHeatSourceMachine := buildMetricDescriptor(0xB7, "heaterModeForAuxiliaryHeatSourceMachine", "", gaugeReading,
		prefix+"heater_mode_for_auxiliary_heat_source_machine", "Heater mode setting for auxiliary heat source machine.", `{"65":"Set","66":"No setting"}`, nil, deviceInstance, "")
	descs := []metricDescriptor{
		linkageModeForSolarPowerGeneration, waterHeatingStatus, heaterStatus, hotWaterSupplyStatus, remainingWater, tankCapacity,
		automaticWaterHeating,
		hotWaterSupplyModeForAuxiliaryHeatSourceMachine, heaterModeForAuxiliaryHeatSourceMachine,
	}
	superClass := newSuperClassMetrics(classShortName, deviceInstance)
	descs = append(descs, superClass.descriptors()...)
	return &HybridWaterHeaterCollector{
		instanceCollector: newInstanceCollector(ctx, deviceInstance, descs, get,
			func(reading *echonetlite.HybridWaterHeater) []prometheus.Metric {
				// TODO: Migrate these legacy 0/1 state metrics to ECHONET Lite numeric codes.

				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(linkageModeForSolarPowerGeneration.desc, prometheus.GaugeValue, float64(reading.LinkageModeForSolarPowerGeneration)),
				}
				if reading.WaterHeatingStatus != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(waterHeatingStatus.desc, prometheus.GaugeValue, float64(*reading.WaterHeatingStatus)))
				}
				if reading.HeaterStatus != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(heaterStatus.desc, prometheus.GaugeValue, float64(*reading.HeaterStatus)))
				}
				if reading.HotWaterSupplyStatus != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(hotWaterSupplyStatus.desc, prometheus.GaugeValue, float64(*reading.HotWaterSupplyStatus)))
				}
				if reading.RemainingWater != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(remainingWater.desc, prometheus.GaugeValue, float64(*reading.RemainingWater)/1_000))
				}
				if reading.TankCapacity != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(tankCapacity.desc, prometheus.GaugeValue, float64(*reading.TankCapacity)/1_000))
				}

				if value := reading.AutomaticWaterHeating; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(automaticWaterHeating.desc, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.HotWaterSupplyModeForAuxiliaryHeatSourceMachine; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(hotWaterSupplyModeForAuxiliaryHeatSourceMachine.desc, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.HeaterModeForAuxiliaryHeatSourceMachine; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(heaterModeForAuxiliaryHeatSourceMachine.desc, prometheus.GaugeValue, float64(*value)))
				}
				return superClass.appendSamples(metrics, reading.SuperClass)
			},
		),
	}
}
