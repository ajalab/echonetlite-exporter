package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/synctest"

	"github.com/ajalab/echonetlite-exporter/internal/collector"
	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
)

func TestMetricsHandlerCancelsInstanceRead(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		deviceInstance := echonetlite.NewInstance("192.0.2.10", echonetlite.EOJ{0x02, 0x82, 0x01})
		started := make(chan struct{})
		gasMeter := collector.NewGasMeterCollector(
			func(ctx context.Context, _ string, _ echonetlite.EOJ) (*echonetlite.GasMeter, error) {
				close(started)
				<-ctx.Done()
				return nil, ctx.Err()
			},
			[]echonetlite.Instance{deviceInstance},
		)
		handler := newMetricsHandler([]deviceInstanceCollector{gasMeter})
		ctx, cancel := context.WithCancel(t.Context())
		defer cancel()
		req := httptest.NewRequestWithContext(ctx, http.MethodGet, "/metrics", nil)
		finished := make(chan struct{})
		go func() {
			defer close(finished)
			handler.ServeHTTP(httptest.NewRecorder(), req)
		}()
		<-started
		cancel()
		<-finished
	})
}
