package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"

	"github.com/ajalab/echonetlite-exporter/internal/collector"
	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
)

func TestNewDeviceInstanceCollectorsRegistersEachSupportedInstance(t *testing.T) {
	deviceInstances := map[echonetlite.Instance]struct{}{
		echonetlite.NewInstance("192.0.2.10", echonetlite.EOJ{0x02, 0x82, 0x01}): {},
		echonetlite.NewInstance("192.0.2.10", echonetlite.EOJ{0x02, 0x82, 0x02}): {},
		echonetlite.NewInstance("192.0.2.11", echonetlite.EOJ{0x02, 0x82, 0x01}): {},
		echonetlite.NewInstance("192.0.2.10", echonetlite.EOJ{0x02, 0x80, 0x01}): {},
		echonetlite.NewInstance("192.0.2.10", echonetlite.EOJ{0x0E, 0xF0, 0x01}): {},
	}
	collectors := newDeviceInstanceCollectors(t.Context(), nil, deviceInstances)
	if got := len(collectors); got != 4 {
		t.Fatalf("got %d collectors, want 4", got)
	}
	registry := prometheus.NewPedanticRegistry()
	for _, c := range collectors {
		if err := registry.Register(c); err != nil {
			t.Fatal(err)
		}
	}
}

func TestMetricsHandlerCancelsInstanceReadForEachScrape(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deviceInstance := echonetlite.NewInstance("192.0.2.10", echonetlite.EOJ{0x02, 0x82, 0x01})
		started := make(chan struct{})
		handler := newMetricsHandler(func(ctx context.Context) []prometheus.Collector {
			return []prometheus.Collector{collector.NewGasMeterCollector(
				ctx,
				func(ctx context.Context, _ string, _ echonetlite.EOJ) (*echonetlite.GasMeter, error) {
					started <- struct{}{}
					<-ctx.Done()
					return nil, ctx.Err()
				},
				deviceInstance,
			)}
		})
		for range 2 {
			ctx, cancel := context.WithCancel(t.Context())
			req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/metrics", nil)
			finished := make(chan struct{})
			go func() {
				defer close(finished)
				handler.ServeHTTP(httptest.NewRecorder(), req)
			}()
			<-started
			cancel()
			<-finished
		}
	})
}
