package collector

import (
	"fmt"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

type superClassMetrics struct {
	info                                  *prometheus.Desc
	operationStatus                       *prometheus.Desc
	instantaneousElectricPowerConsumption *prometheus.Desc
	consumedCumulativeElectricEnergy      *prometheus.Desc
	currentLimit                          *prometheus.Desc
	faultStatus                           *prometheus.Desc
	faultDescription                      *prometheus.Desc
	powerSaving                           *prometheus.Desc
	powerLimit                            *prometheus.Desc
	hourMeter                             *prometheus.Desc
}

const (
	commonDevicePrefix   = "echonetlite_device_"
	deviceInfoMetricName = commonDevicePrefix + "info"
)

func newSuperClassMetrics(deviceInstance echonetlite.Instance) superClassMetrics {
	return superClassMetrics{
		info: prometheus.NewDesc(deviceInfoMetricName,
			"Standard version information (EPC=0x82), Manufacturer code (EPC=0x8A), and Product code (EPC=0x8C).",
			[]string{"appendix_version", "manufacturer_code", "product_code"}, newInstanceLabels(deviceInstance)),
		operationStatus: buildMetricDescriptor(echonetlite.EPCOperationStatus,
			commonDevicePrefix+"operation_status", "Operation status", `{"48":"ON","49":"OFF"}`, nil, deviceInstance),
		instantaneousElectricPowerConsumption: buildMetricDescriptor(echonetlite.EPCInstantaneousElectricPowerConsumption,
			commonDevicePrefix+"electric_power_consumption_watts", "Measured instantaneous power consumption", "", nil, deviceInstance),
		consumedCumulativeElectricEnergy: buildMetricDescriptor(echonetlite.EPCConsumedCumulativeElectricEnergy,
			commonDevicePrefix+"consumed_electric_energy_joules_total", "Measured cumulative electric energy consumption", "", nil, deviceInstance),
		currentLimit: buildMetricDescriptor(echonetlite.EPCCurrentLimit,
			commonDevicePrefix+"current_limit_ratio", "Current limit setting", "", nil, deviceInstance),
		faultStatus: buildMetricDescriptor(echonetlite.EPCFaultStatus,
			commonDevicePrefix+"fault_status", "Fault status", `{"65":"Fault occurred.","66":"No fault has occurred."}`, nil, deviceInstance),
		faultDescription: buildMetricDescriptor(echonetlite.EPCFaultDescription,
			commonDevicePrefix+"fault_description", "Fault description", `{"0":"No fault","1":"Faults that can be recovered from by turn off the power or unplug and reoperate.","2":"Faults that can be recovered from by pressing the reset button.",`+
				`"3":"Device set incorrectly","4":"Supply","5":"Cleaning (filters, etc.)",`+
				`"6":"Changing the battery","7":"Recover operation no required","9":"User-definable domain 1",`+
				`"10...19":"Abnormal event or the tripping of a safety device.","20...29":"Fault in a switch","30...59":"Fault in the sensor system",`+
				`"60...89":"Fault in a component such as an actuator.","90...110":"Fault in a control circuit board.","111...1000":"User-definable domain 2",`+
				`"1001":"Repair location unknown","1023":"Fault"}`, nil, deviceInstance),
		powerSaving: buildMetricDescriptor(echonetlite.EPCPowerSaving,
			commonDevicePrefix+"power_saving", "Power-saving operation setting", `{"65":"Power saving Operation","66":"Normal Operation"}`, nil, deviceInstance),
		powerLimit: buildMetricDescriptor(echonetlite.EPCPowerLimit,
			commonDevicePrefix+"power_limit_watts", "Power limit setting", "", nil, deviceInstance),
		hourMeter: buildMetricDescriptor(echonetlite.EPCHourMeter,
			commonDevicePrefix+"hour_meter_seconds_total", "Cumulative operating time", "", nil, deviceInstance),
	}
}

func (m superClassMetrics) descriptors() []*prometheus.Desc {
	return []*prometheus.Desc{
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
		metrics = append(metrics, prometheus.MustNewConstMetric(m.info, prometheus.GaugeValue, 1,
			reading.Protocol.String(), fmt.Sprintf("0x%X", *reading.Manufacturer), productCode))
	}
	if value := reading.OperationStatus; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.operationStatus, prometheus.GaugeValue, float64(*value)))
	}
	if value := reading.InstantaneousElectricPowerConsumption; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.instantaneousElectricPowerConsumption, prometheus.GaugeValue, float64(*value)))
	}
	if value := reading.ConsumedCumulativeElectricEnergy; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.consumedCumulativeElectricEnergy, prometheus.CounterValue, float64(*value)*joulesPerWattHour))
	}
	if value := reading.CurrentLimit; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.currentLimit, prometheus.GaugeValue, float64(*value)*0.01))
	}
	if value := reading.FaultStatus; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.faultStatus, prometheus.GaugeValue, float64(*value)))
	}
	if value := reading.FaultDescription; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.faultDescription, prometheus.GaugeValue, float64(*value)))
	}
	if value := reading.PowerSaving; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.powerSaving, prometheus.GaugeValue, float64(*value)))
	}
	if value := reading.PowerLimit; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.powerLimit, prometheus.GaugeValue, float64(*value)))
	}
	if value := reading.HourMeter; value != nil {
		metrics = append(metrics, prometheus.MustNewConstMetric(m.hourMeter, prometheus.CounterValue, float64(*value)))
	}
	return metrics
}
