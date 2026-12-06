package collector

import (
	"cmp"
	"runtime"
	"runtime/debug"

	"github.com/prometheus/client_golang/prometheus"
)

func NewBuildInfoCollector(info *debug.BuildInfo) prometheus.Collector {
	var moduleVersion, vcsRevision string
	if info != nil {
		moduleVersion = info.Main.Version
		for _, setting := range info.Settings {
			if setting.Key == "vcs.revision" {
				vcsRevision = setting.Value
				break
			}
		}
	}

	return prometheus.NewGaugeFunc(prometheus.GaugeOpts{
		Name: "echonetlite_exporter_build_info",
		Help: "Build information for echonetlite-exporter.",
		ConstLabels: prometheus.Labels{
			"version":   cmp.Or(moduleVersion, "(devel)"),
			"revision":  cmp.Or(vcsRevision, "unknown"),
			"goversion": runtime.Version(),
			"goos":      runtime.GOOS,
			"goarch":    runtime.GOARCH,
		},
	}, func() float64 { return 1 })
}
