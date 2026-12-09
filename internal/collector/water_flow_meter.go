package collector

import (
	"context"

	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

// WaterFlowMeterCollector collects and publishes metrics for its ECHONET Lite class.
type WaterFlowMeterCollector struct {
	*instanceCollector
}

// NewWaterFlowMeterCollector creates a WaterFlowMeterCollector.
func NewWaterFlowMeterCollector(
	ctx context.Context,
	get func(context.Context, string, echonetlite.EOJ) (*echonetlite.WaterFlowMeter, error),
	deviceInstance echonetlite.Instance,
) *WaterFlowMeterCollector {
	cumulativeFlowingWater := buildMetricDescriptor(
		echonetlite.EPCCumulativeFlowingWater,
		"cumulativeFlowingWater", "cubic_meters", cumulativeReading,
		"echonetlite_water_flow_meter_flowing_water_cubic_meters_total",
		"Measured cumulative amount of flowing water",
		"", nil, deviceInstance, "",
	)
	const classShortName = "water_flow_meter"
	prefix := "echonetlite_" + classShortName + "_"
	abnormalDetection := buildMetricDescriptor(0xE3, "abnormalDetection", "", gaugeReading,
		prefix+"abnormal_detection", "Detection of abnormal value in metering data", `{"65":"Detected","66":"Not detected"}`, nil, deviceInstance, "")
	securityDataInformation := buildMetricDescriptor(0xE4, "securityDataInformation", "", gaugeReading,
		prefix+"security_data_information", "Security data information", "", nil, deviceInstance, "")
	descs := []metricDescriptor{
		cumulativeFlowingWater,
		abnormalDetection,
		securityDataInformation,
	}
	superClass := newSuperClassMetrics(classShortName, deviceInstance)
	descs = append(descs, superClass.descriptors()...)
	return &WaterFlowMeterCollector{
		instanceCollector: newInstanceCollector(ctx, deviceInstance, descs, get,
			func(reading *echonetlite.WaterFlowMeter) []prometheus.Metric {

				metrics := []prometheus.Metric{
					prometheus.MustNewConstMetric(cumulativeFlowingWater.desc, prometheus.CounterValue, float64(reading.CumulativeFlowingWater)*reading.UnitForCumulativeFlowingWater),
				}

				if value := reading.AbnormalDetection; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(abnormalDetection.desc, prometheus.GaugeValue, float64(*value)))
				}
				if value := reading.SecurityDataInformation; value != nil {
					metrics = append(metrics, prometheus.MustNewConstMetric(securityDataInformation.desc, prometheus.GaugeValue, float64(*value)))
				}
				return superClass.appendSamples(metrics, reading.SuperClass)
			},
		),
	}
}
