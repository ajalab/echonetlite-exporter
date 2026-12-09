package collector

import (
	"fmt"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

type superClassMetrics struct {
	info                                  metricDescriptor
	operationStatus                       metricDescriptor
	instantaneousElectricPowerConsumption metricDescriptor
	consumedCumulativeElectricEnergy      metricDescriptor
	currentLimit                          metricDescriptor
	faultStatus                           metricDescriptor
	faultDescription                      metricDescriptor
	powerSaving                           metricDescriptor
	powerLimit                            metricDescriptor
	hourMeter                             metricDescriptor
}

const (
	commonDevicePrefix   = "echonetlite_device_"
	deviceInfoMetricName = commonDevicePrefix + "info"
)

func newSuperClassMetrics(classShortName string, deviceInstance echonetlite.Instance) superClassMetrics {
	infoLabels := newInstanceLabels(deviceInstance)
	infoLabels["class"] = classShortName
	return superClassMetrics{
		info: metricDescriptor{
			name: deviceInfoMetricName,
			desc: prometheus.NewDesc(deviceInfoMetricName,
				"Standard version information (EPC=0x82), Manufacturer code (EPC=0x8A), and Product code (EPC=0x8C).",
				[]string{"appendix_version", "manufacturer_code", "product_code"}, infoLabels),
		},
		operationStatus: buildMetricDescriptor(echonetlite.EPCOperationStatus, "operationStatus", "", gaugeReading,
			commonDevicePrefix+"operation_status", "Operation status", `{"48":"ON","49":"OFF"}`, nil, deviceInstance, classShortName),
		instantaneousElectricPowerConsumption: buildMetricDescriptor(echonetlite.EPCInstantaneousElectricPowerConsumption, "instantaneousElectricPowerConsumption", "watts", instantaneousReading,
			commonDevicePrefix+"electric_power_consumption_watts", "Measured instantaneous power consumption", "", nil, deviceInstance, classShortName),
		consumedCumulativeElectricEnergy: buildMetricDescriptor(echonetlite.EPCConsumedCumulativeElectricEnergy, "consumedCumulativeElectricEnergy", "joules", cumulativeReading,
			commonDevicePrefix+"consumed_electric_energy_joules_total", "Measured cumulative electric energy consumption", "", nil, deviceInstance, classShortName),
		currentLimit: buildMetricDescriptor(echonetlite.EPCCurrentLimit, "currentLimit", "ratio", gaugeReading,
			commonDevicePrefix+"current_limit_ratio", "Current limit setting", "", nil, deviceInstance, classShortName),
		faultStatus: buildMetricDescriptor(echonetlite.EPCFaultStatus, "faultStatus", "", gaugeReading,
			commonDevicePrefix+"fault_status", "Fault status", `{"65":"Fault occurred.","66":"No fault has occurred."}`, nil, deviceInstance, classShortName),
		faultDescription: buildMetricDescriptor(echonetlite.EPCFaultDescription, "faultDescription", "", gaugeReading,
			commonDevicePrefix+"fault_description", "Fault description", `{"0":"No fault","1":"Faults that can be recovered from by turn off the power or unplug and reoperate.","2":"Faults that can be recovered from by pressing the reset button.",`+
				`"3":"Device set incorrectly","4":"Supply","5":"Cleaning (filters, etc.)",`+
				`"6":"Changing the battery","7":"Recover operation no required","9":"User-definable domain 1",`+
				`"10...19":"Abnormal event or the tripping of a safety device.","20...29":"Fault in a switch","30...59":"Fault in the sensor system",`+
				`"60...89":"Fault in a component such as an actuator.","90...110":"Fault in a control circuit board.","111...1000":"User-definable domain 2",`+
				`"1001":"Repair location unknown","1023":"Fault"}`, nil, deviceInstance, classShortName),
		powerSaving: buildMetricDescriptor(echonetlite.EPCPowerSaving, "powerSaving", "", gaugeReading,
			commonDevicePrefix+"power_saving", "Power-saving operation setting", `{"65":"Power saving Operation","66":"Normal Operation"}`, nil, deviceInstance, classShortName),
		powerLimit: buildMetricDescriptor(echonetlite.EPCPowerLimit, "powerLimit", "watts", gaugeReading,
			commonDevicePrefix+"power_limit_watts", "Power limit setting", "", nil, deviceInstance, classShortName),
		hourMeter: buildMetricDescriptor(echonetlite.EPCHourMeter, "hourMeter", "seconds", cumulativeReading,
			commonDevicePrefix+"hour_meter_seconds_total", "Cumulative operating time", "", nil, deviceInstance, classShortName),
	}
}

func (m superClassMetrics) descriptors() []metricDescriptor {
	return []metricDescriptor{
		m.info, m.operationStatus, m.instantaneousElectricPowerConsumption, m.consumedCumulativeElectricEnergy,
		m.currentLimit, m.faultStatus, m.faultDescription, m.powerSaving, m.powerLimit, m.hourMeter,
	}
}

func (m superClassMetrics) appendSamples(metrics []prometheus.Metric, reading echonetlite.SuperClass) []prometheus.Metric {
	if reading.Protocol != nil && reading.Manufacturer != nil {
		productCode := ""
		if reading.ProductCode != nil {
			productCode = *reading.ProductCode
		}
		metrics = append(metrics, prometheus.MustNewConstMetric(m.info.desc, prometheus.GaugeValue, 1,
			reading.Protocol.String(), fmt.Sprintf("0x%X", *reading.Manufacturer), productCode))
	}
	if value := reading.OperationStatus; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.operationStatus.desc, prometheus.GaugeValue, float64(*value)))
	}
	if value := reading.InstantaneousElectricPowerConsumption; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.instantaneousElectricPowerConsumption.desc, prometheus.GaugeValue, float64(*value)))
	}
	if value := reading.ConsumedCumulativeElectricEnergy; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.consumedCumulativeElectricEnergy.desc, prometheus.CounterValue, float64(*value)*joulesPerWattHour))
	}
	if value := reading.CurrentLimit; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.currentLimit.desc, prometheus.GaugeValue, float64(*value)*0.01))
	}
	if value := reading.FaultStatus; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.faultStatus.desc, prometheus.GaugeValue, float64(*value)))
	}
	if value := reading.FaultDescription; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.faultDescription.desc, prometheus.GaugeValue, float64(*value)))
	}
	if value := reading.PowerSaving; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.powerSaving.desc, prometheus.GaugeValue, float64(*value)))
	}
	if value := reading.PowerLimit; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.powerLimit.desc, prometheus.GaugeValue, float64(*value)))
	}
	if value := reading.HourMeter; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.hourMeter.desc, prometheus.CounterValue, float64(*value)))
	}
	return metrics
}
