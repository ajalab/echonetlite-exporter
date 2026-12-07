package collector

import (
	"context"
	"time"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// WaterFlowMeterCollector collects and publishes metrics for its ECHONET Lite class.
type WaterFlowMeterCollector struct {
	*deviceObjectCollector
}

// NewWaterFlowMeterCollector creates a WaterFlowMeterCollector.
func NewWaterFlowMeterCollector(
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.WaterFlowMeter, error),
	interval time.Duration,
	targets []echonetlite.DeviceObject,
) *WaterFlowMeterCollector {
	cumulativeFlowingWater := newPropertyMetricDescriptor(
		echonetlite.EPCCumulativeFlowingWater,
		"cumulativeFlowingWater", "cubic_meters", cumulativeReading,
		"echonetlite_water_flow_meter_flowing_water_cubic_meters_total",
		"Measured cumulative amount of flowing water",
		deviceObjectLabels,
	)
	const classShortName = "water_flow_meter"
	prefix := "echonetlite_" + classShortName + "_"
	abnormalDetection := newPropertyMetricDescriptorWithValues(0xE3, "abnormalDetection",
		prefix+"abnormal_detection", "Detection of abnormal value in metering data", `{"65":"Detected","66":"Not detected"}`)
	securityDataInformation := newPropertyMetricDescriptor(0xE4, "securityDataInformation", "", gaugeReading,
		prefix+"security_data_information", "Security data information", deviceObjectLabels)
	descs := []metricDescriptor{
		cumulativeFlowingWater,
		abnormalDetection,
		securityDataInformation,
	}
	superClass := newSuperClassMetrics(classShortName)
	descs = append(descs, superClass.descriptors()...)
	return &WaterFlowMeterCollector{
		deviceObjectCollector: newDeviceObjectCollector(interval, targets, descs, get,
			func(deviceObject echonetlite.DeviceObject, reading *echonetlite.WaterFlowMeter) []prometheus.Metric {
				host, eoj := deviceObject.Host(), deviceObject.EOJ().String()
				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(cumulativeFlowingWater.desc, prometheus.CounterValue, float64(reading.CumulativeFlowingWater)*reading.UnitForCumulativeFlowingWater, host, eoj),
				}

				if value := reading.AbnormalDetection; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(abnormalDetection.desc, prometheus.GaugeValue, float64(*value), host, eoj))
				}
				if value := reading.SecurityDataInformation; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(securityDataInformation.desc, prometheus.GaugeValue, float64(*value), host, eoj))
				}
				return superClass.appendSamples(metrics, reading.SuperClass, host, eoj)
			},
		),
	}
}
