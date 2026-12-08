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
				[]echonetlite.Instance{deviceInstance},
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
