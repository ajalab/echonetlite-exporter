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

func newSuperClassMetrics(classShortName string) superClassMetrics {
	// The class label gives each collector its own descriptor in the metric family.
	classLabel := prometheus.Labels{"class": classShortName}
	property := func(epc uint8, shortName, unit string, reading metricReading, name, help string) metricDescriptor {
		return buildMetricDescriptor(epc, shortName, unit, reading, commonDevicePrefix+name, help, "", deviceObjectLabels, classLabel)
	}
	state := func(epc uint8, shortName, name, help, values string) metricDescriptor {
		return buildMetricDescriptor(epc, shortName, "", gaugeReading, commonDevicePrefix+name, help, values, deviceObjectLabels, classLabel)
	}
	return superClassMetrics{
		info: metricDescriptor{
			name: deviceInfoMetricName,
			desc: prometheus.NewDesc(deviceInfoMetricName,
				"Standard version information (EPC=0x82), Manufacturer code (EPC=0x8A), and Product code (EPC=0x8C).",
				[]string{"host", "eoj", "appendix_version", "manufacturer_code", "product_code"}, classLabel),
		},
		operationStatus: state(echonetlite.EPCOperationStatus, "operationStatus",
			"operation_status", "Operation status", `{"48":"ON","49":"OFF"}`),
		instantaneousElectricPowerConsumption: property(echonetlite.EPCInstantaneousElectricPowerConsumption, "instantaneousElectricPowerConsumption", "watts", instantaneousReading,
			"electric_power_consumption_watts", "Measured instantaneous power consumption"),
		consumedCumulativeElectricEnergy: property(echonetlite.EPCConsumedCumulativeElectricEnergy, "consumedCumulativeElectricEnergy", "joules", cumulativeReading,
			"consumed_electric_energy_joules_total", "Measured cumulative electric energy consumption"),
		currentLimit: property(echonetlite.EPCCurrentLimit, "currentLimit", "ratio", gaugeReading,
			"current_limit_ratio", "Current limit setting"),
		faultStatus: state(echonetlite.EPCFaultStatus, "faultStatus",
			"fault_status", "Fault status", `{"65":"Fault occurred.","66":"No fault has occurred."}`),
		faultDescription: state(echonetlite.EPCFaultDescription, "faultDescription",
			"fault_description", "Fault description", `{"0":"No fault","1":"Faults that can be recovered from by turn off the power or unplug and reoperate.","2":"Faults that can be recovered from by pressing the reset button.",`+
				`"3":"Device set incorrectly","4":"Supply","5":"Cleaning (filters, etc.)",`+
				`"6":"Changing the battery","7":"Recover operation no required","9":"User-definable domain 1",`+
				`"10...19":"Abnormal event or the tripping of a safety device.","20...29":"Fault in a switch","30...59":"Fault in the sensor system",`+
				`"60...89":"Fault in a component such as an actuator.","90...110":"Fault in a control circuit board.","111...1000":"User-definable domain 2",`+
				`"1001":"Repair location unknown","1023":"Fault"}`),
		powerSaving: state(echonetlite.EPCPowerSaving, "powerSaving",
			"power_saving", "Power-saving operation setting", `{"65":"Power saving Operation","66":"Normal Operation"}`),
		powerLimit: property(echonetlite.EPCPowerLimit, "powerLimit", "watts", gaugeReading,
			"power_limit_watts", "Power limit setting"),
		hourMeter: property(echonetlite.EPCHourMeter, "hourMeter", "seconds", cumulativeReading,
			"hour_meter_seconds_total", "Cumulative operating time"),
	}
}

func (m superClassMetrics) descriptors() []metricDescriptor {
	return []metricDescriptor{
		m.info, m.operationStatus, m.instantaneousElectricPowerConsumption, m.consumedCumulativeElectricEnergy,
		m.currentLimit, m.faultStatus, m.faultDescription, m.powerSaving, m.powerLimit, m.hourMeter,
	}
}

func (m superClassMetrics) appendSamples(metrics []prometheus.Metric, reading echonetlite.SuperClass, host, eoj string) []prometheus.Metric {
	if reading.Protocol != nil && reading.Manufacturer != nil {
		productCode := ""
		if reading.ProductCode != nil {
			productCode = *reading.ProductCode
		}
		metrics = append(metrics, prometheus.MustNewConstMetric(m.info.desc, prometheus.GaugeValue, 1,
			host, eoj, reading.Protocol.String(), fmt.Sprintf("0x%X", *reading.Manufacturer), productCode))
	}
	if value := reading.OperationStatus; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.operationStatus.desc, prometheus.GaugeValue, float64(*value), host, eoj))
	}
	if value := reading.InstantaneousElectricPowerConsumption; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.instantaneousElectricPowerConsumption.desc, prometheus.GaugeValue, float64(*value), host, eoj))
	}
	if value := reading.ConsumedCumulativeElectricEnergy; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.consumedCumulativeElectricEnergy.desc, prometheus.CounterValue, float64(*value)*joulesPerWattHour, host, eoj))
	}
	if value := reading.CurrentLimit; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.currentLimit.desc, prometheus.GaugeValue, float64(*value)*0.01, host, eoj))
	}
	if value := reading.FaultStatus; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.faultStatus.desc, prometheus.GaugeValue, float64(*value), host, eoj))
	}
	if value := reading.FaultDescription; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.faultDescription.desc, prometheus.GaugeValue, float64(*value), host, eoj))
	}
	if value := reading.PowerSaving; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.powerSaving.desc, prometheus.GaugeValue, float64(*value), host, eoj))
	}
	if value := reading.PowerLimit; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.powerLimit.desc, prometheus.GaugeValue, float64(*value), host, eoj))
	}
	if value := reading.HourMeter; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.hourMeter.desc, prometheus.CounterValue, float64(*value), host, eoj))
	}
	return metrics
}
