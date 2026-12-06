package collector

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

func TestBuildInfoMetric(t *testing.T) {
	const revision = "0123456789abcdef0123456789abcdef01234567"
	for _, tc := range []struct {
		name         string
		info         *debug.BuildInfo
		wantVersion  string
		wantRevision string
	}{
		{
			name: "tagged checkout",
			info: &debug.BuildInfo{
				Main: debug.Module{Version: "v0.2.0"},
				Settings: []debug.BuildSetting{
					{Key: "vcs", Value: "git"},
					{Key: "vcs.revision", Value: revision},
				},
			},
			wantVersion:  "v0.2.0",
			wantRevision: revision,
		},
		{
			name: "untagged checkout",
			info: &debug.BuildInfo{
				Main:     debug.Module{Version: "v0.0.0-20261205000000-0123456789ab"},
				Settings: []debug.BuildSetting{{Key: "vcs.revision", Value: revision}},
			},
			wantVersion:  "v0.0.0-20261205000000-0123456789ab",
			wantRevision: revision,
		},
		{
			name:         "go install without VCS settings",
			info:         &debug.BuildInfo{Main: debug.Module{Version: "v0.2.0"}},
			wantVersion:  "v0.2.0",
			wantRevision: "unknown",
		},
		{
			name:         "no build info",
			wantVersion:  "(devel)",
			wantRevision: "unknown",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			registry := prometheus.NewPedanticRegistry()
			registry.MustRegister(NewBuildInfoCollector(tc.info))
			want := fmt.Sprintf(`# HELP echonetlite_exporter_build_info Build information for echonetlite-exporter.
# TYPE echonetlite_exporter_build_info gauge
echonetlite_exporter_build_info{goarch=%q,goos=%q,goversion=%q,revision=%q,version=%q} 1
`, runtime.GOARCH, runtime.GOOS, runtime.Version(), tc.wantRevision, tc.wantVersion)
			if err := testutil.GatherAndCompare(registry, strings.NewReader(want)); err != nil {
				t.Fatal(err)
			}
		})
	}
}
