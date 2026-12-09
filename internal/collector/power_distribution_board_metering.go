package collector

import (
	"context"
	"strconv"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// PowerDistributionBoardMeteringCollector collects and publishes metrics for its ECHONET Lite class.
type PowerDistributionBoardMeteringCollector struct {
	*instanceCollector
}

// NewPowerDistributionBoardMeteringCollector creates a PowerDistributionBoardMeteringCollector.
func NewPowerDistributionBoardMeteringCollector(
	ctx context.Context,
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.PowerDistributionBoardMetering, error),
	deviceInstance echonetlite.Instance,
) *PowerDistributionBoardMeteringCollector {
	labels := []string{"channel"}
	instantaneousElectricPowerListSimplex := buildMetricDescriptor(
		echonetlite.EPCInstantaneousElectricPowerListSimplex,
		"echonetlite_power_distribution_board_metering_electric_power_list_simplex_watts",
		"Measured instantaneous power consumption list (simplex)",
		"", labels, deviceInstance,
	)
	cumulativeElectricEnergyListSimplex := buildMetricDescriptor(
		echonetlite.EPCCumulativeElectricEnergyListSimplex,
		"echonetlite_power_distribution_board_metering_electric_energy_list_simplex_joules_total",
		"Measured cumulative amount of electric power consumption list (simplex)",
		"", labels, deviceInstance,
	)
	const prefix = "echonetlite_power_distribution_board_metering_"
	masterRatedCapacity := buildMetricDescriptor(0xB0,
		prefix+"master_rated_capacity_amperes", "Master rated capacity", "", nil, deviceInstance)
	numberOfMeasurementChannelsSimplex := buildMetricDescriptor(0xB1,
		prefix+"number_of_measurement_channels_simplex", "Number of measurement channels (simplex)", "", nil, deviceInstance)
	numberOfMeasurementChannelsDuplex := buildMetricDescriptor(0xB8,
		prefix+"number_of_measurement_channels_duplex", "Number of measurement channels (duplex)", "", nil, deviceInstance)
	normalDirectionCumulativeElectricEnergy := buildMetricDescriptor(0xC0,
		prefix+"normal_direction_electric_energy_joules_total", "Measured cumulative amount of electric energy (normal direction)", "", nil, deviceInstance)
	reverseDirectionCumulativeElectricEnergy := buildMetricDescriptor(0xC1,
		prefix+"reverse_direction_electric_energy_joules_total", "Measured cumulative amount of electric energy (reverse direction)", "", nil, deviceInstance)
	instantaneousElectricPower := buildMetricDescriptor(0xC6,
		prefix+"electric_power_watts", "Measured instantaneous amount of electric energy", "", nil, deviceInstance)
	phaseLabels := []string{"phase"}
	channelPhaseLabels := []string{"channel", "phase"}
	directionLabels := []string{"channel", "direction"}
	voltageLabels := []string{"line_pair"}
	instantaneousCurrentListSimplex := buildMetricDescriptor(0xB5,
		prefix+"current_list_simplex_amperes", "Measured instantaneous current list (simplex)", "", channelPhaseLabels, deviceInstance)
	cumulativeElectricEnergyListDuplex := buildMetricDescriptor(0xBA,
		prefix+"electric_energy_list_duplex_joules_total", "Measured cumulative amount of electric power consumption list (duplex)", "", directionLabels, deviceInstance)
	instantaneousCurrentListDuplex := buildMetricDescriptor(0xBC,
		prefix+"current_list_duplex_amperes", "Measured instantaneous current list (duplex)", "", channelPhaseLabels, deviceInstance)
	instantaneousElectricPowerListDuplex := buildMetricDescriptor(0xBE,
		prefix+"electric_power_list_duplex_watts", "Measured instantaneous power consumption list (duplex)", "", labels, deviceInstance)
	instantaneousCurrent := buildMetricDescriptor(0xC7,
		prefix+"current_amperes", "Measured instantaneous currents", "", phaseLabels, deviceInstance)
	instantaneousVoltage := buildMetricDescriptor(0xC8,
		prefix+"voltage_volts", "Measured instantaneous voltages", "", voltageLabels, deviceInstance)
	descs := []*prometheus.Desc{
		instantaneousElectricPowerListSimplex, cumulativeElectricEnergyListSimplex,
		masterRatedCapacity,
		numberOfMeasurementChannelsSimplex, numberOfMeasurementChannelsDuplex, normalDirectionCumulativeElectricEnergy, reverseDirectionCumulativeElectricEnergy, instantaneousElectricPower,
		instantaneousCurrentListSimplex, cumulativeElectricEnergyListDuplex, instantaneousCurrentListDuplex, instantaneousElectricPowerListDuplex, instantaneousCurrent,
		instantaneousVoltage,
	}
	var channelEnergy, channelCurrent [32]*prometheus.Desc
	for i := range channelEnergy {
		channel := strconv.Itoa(i + 1)
		epc := 0xD0 + uint8(i)
		help := "Measurement channel " + channel
		channelEnergy[i] = buildMetricDescriptor(epc,
			prefix+"measurement_channel"+channel+"_joules_total", help, "", nil, deviceInstance)
		channelCurrent[i] = buildMetricDescriptor(epc,
			prefix+"measurement_channel"+channel+"_amperes", help, "", phaseLabels, deviceInstance)
		descs = append(descs, channelEnergy[i], channelCurrent[i])
	}
	superClass := newSuperClassMetrics(deviceInstance)
	descs = append(descs, superClass.descriptors()...)
	return &PowerDistributionBoardMeteringCollector{
		instanceCollector: newInstanceCollector(ctx, deviceInstance, descs, get,
			func(reading *echonetlite.PowerDistributionBoardMetering) []prometheus.Metric {

				var metrics []prometheus.Metric
				powers := reading.InstantaneousElectricPowerListSimplex
				for i, value := range powers.InstantaneousElectricPower {
					if value != nil {
						channel := strconv.Itoa(int(powers.StartChannel) + i)
						metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousElectricPowerListSimplex, prometheus.GaugeValue, float64(*value), channel))
					}
				}
				energies := reading.CumulativeElectricEnergyListSimplex
				scale := reading.UnitForCumulativeElectricEnergy * joulesPerKilowattHour
				for i, value := range energies.ElectricEnergy {
					if value != nil {
						channel := strconv.Itoa(int(energies.StartChannel) + i)
						metrics = append(metrics, prometheus.MustNewConstMetric(cumulativeElectricEnergyListSimplex, prometheus.CounterValue, float64(*value)*scale, channel))
					}
				}

				if value := reading.MasterRatedCapacity; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(masterRatedCapacity, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.NumberOfMeasurementChannelsSimplex; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(numberOfMeasurementChannelsSimplex, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.NumberOfMeasurementChannelsDuplex; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(numberOfMeasurementChannelsDuplex, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.NormalDirectionCumulativeElectricEnergy; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(normalDirectionCumulativeElectricEnergy, prometheus.CounterValue, float64(*value)*scale))
				}
				if value := reading.ReverseDirectionCumulativeElectricEnergy; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(reverseDirectionCumulativeElectricEnergy, prometheus.CounterValue, float64(*value)*scale))
				}
				if value := reading.InstantaneousElectricPower; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousElectricPower, prometheus.GaugeValue, float64(*value)))
				}
				if list := reading.InstantaneousCurrentListSimplex; list != nil {
					for i, value := range list.InstantaneousCurrent {
						channel := strconv.Itoa(int(list.StartChannel) + i)
						if value.RPhase != nil {
							metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousCurrentListSimplex, prometheus.GaugeValue, float64(*value.RPhase)*0.1, channel, "r"))
						}
						if value.TPhase != nil {
							metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousCurrentListSimplex, prometheus.GaugeValue, float64(*value.TPhase)*0.1, channel, "t"))
						}
					}
				}
				if list := reading.CumulativeElectricEnergyListDuplex; list != nil {
					for i, value := range list.ElectricEnergy {
						channel := strconv.Itoa(int(list.StartChannel) + i)
						if value.NormalDirectionElectricEnergy != nil {
							metrics = append(metrics, prometheus.MustNewConstMetric(cumulativeElectricEnergyListDuplex, prometheus.CounterValue, float64(*value.NormalDirectionElectricEnergy)*scale, channel, "forward"))
						}
						if value.ReverseDirectionElectricEnergy != nil {
							metrics = append(metrics, prometheus.MustNewConstMetric(cumulativeElectricEnergyListDuplex, prometheus.CounterValue, float64(*value.ReverseDirectionElectricEnergy)*scale, channel, "reverse"))
						}
					}
				}
				if list := reading.InstantaneousCurrentListDuplex; list != nil {
					for i, value := range list.InstantaneousCurrent {
						channel := strconv.Itoa(int(list.StartChannel) + i)
						if value.RPhase != nil {
							metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousCurrentListDuplex, prometheus.GaugeValue, float64(*value.RPhase)*0.1, channel, "r"))
						}
						if value.TPhase != nil {
							metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousCurrentListDuplex, prometheus.GaugeValue, float64(*value.TPhase)*0.1, channel, "t"))
						}
					}
				}
				if list := reading.InstantaneousElectricPowerListDuplex; list != nil {
					for i, value := range list.InstantaneousElectricPower {
						if value != nil {
							channel := strconv.Itoa(int(list.StartChannel) + i)
							metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousElectricPowerListDuplex, prometheus.GaugeValue, float64(*value), channel))
						}
					}
				}
				if value := reading.InstantaneousCurrent; value != nil {
					if value.RPhase != nil {
						metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousCurrent, prometheus.GaugeValue, float64(*value.RPhase)*0.1, "r"))
					}
					if value.TPhase != nil {
						metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousCurrent, prometheus.GaugeValue, float64(*value.TPhase)*0.1, "t"))
					}
				}
				if value := reading.InstantaneousVoltage; value != nil {
					if value.RS != nil {
						metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousVoltage, prometheus.GaugeValue, float64(*value.RS)*0.1, "r_s"))
					}
					if value.ST != nil {
						metrics = append(metrics, prometheus.MustNewConstMetric(instantaneousVoltage, prometheus.GaugeValue, float64(*value.ST)*0.1, "s_t"))
					}
				}

				channels := [32]*echonetlite.MeasurementChannel{
					reading.MeasurementChannel1, reading.MeasurementChannel2, reading.MeasurementChannel3, reading.MeasurementChannel4,
					reading.MeasurementChannel5, reading.MeasurementChannel6, reading.MeasurementChannel7, reading.MeasurementChannel8,
					reading.MeasurementChannel9, reading.MeasurementChannel10, reading.MeasurementChannel11, reading.MeasurementChannel12,
					reading.MeasurementChannel13, reading.MeasurementChannel14, reading.MeasurementChannel15, reading.MeasurementChannel16,
					reading.MeasurementChannel17, reading.MeasurementChannel18, reading.MeasurementChannel19, reading.MeasurementChannel20,
					reading.MeasurementChannel21, reading.MeasurementChannel22, reading.MeasurementChannel23, reading.MeasurementChannel24,
					reading.MeasurementChannel25, reading.MeasurementChannel26, reading.MeasurementChannel27, reading.MeasurementChannel28,
					reading.MeasurementChannel29, reading.MeasurementChannel30, reading.MeasurementChannel31, reading.MeasurementChannel32,
				}
				for i, value := range channels {
					if value == nil {
						continue
					}
					if value.ElectricEnergy != nil {
						metrics = append(metrics, prometheus.MustNewConstMetric(channelEnergy[i], prometheus.CounterValue, float64(*value.ElectricEnergy)*scale))
					}
					if value.CurrentRPhase != nil {
						metrics = append(metrics, prometheus.MustNewConstMetric(channelCurrent[i], prometheus.GaugeValue, float64(*value.CurrentRPhase)*0.1, "r"))
					}
					if value.CurrentTPhase != nil {
						metrics = append(metrics, prometheus.MustNewConstMetric(channelCurrent[i], prometheus.GaugeValue, float64(*value.CurrentTPhase)*0.1, "t"))
					}
				}
				return superClass.appendSamples(metrics, reading.SuperClass)
			},
		),
	}
}
