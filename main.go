package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"runtime/debug"
	"syscall"
	"time"

	"github.com/ajalab/echonetlite-exporter/internal/collector"
	"github.com/ajalab/echonetlite-exporter/internal/echonetlite"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

var (
	webListenAddr         = flag.String("web.listenAddr", ":9200", "Address to listen on for HTTP requests")
	netMulticastInterface = flag.String("net.multicastInterface", "", "Network interface for UDP multicast")
	discoveryScanDuration = flag.Duration("discovery.scanDuration", 10*time.Second, "Duration for scanning ECHONET Lite nodes")
	responseWait          = flag.Duration("collector.timeout", 10*time.Second, "Response wait per ECHONET Lite Get request, subject to the applicable AIF minimum")
)

func newDeviceInstanceCollectors(ctx context.Context, conn *echonetlite.Connection, deviceInstances map[echonetlite.Instance]struct{}) []prometheus.Collector {
	collectors := make([]prometheus.Collector, 0, len(deviceInstances))
	for deviceInstance := range deviceInstances {
		var c prometheus.Collector
		switch deviceInstance.EOJ().Class() {
		case echonetlite.ClassPowerDistributionBoardMetering:
			client := echonetlite.NewPowerDistributionBoardMeteringClient(conn)
			c = collector.NewPowerDistributionBoardMeteringCollector(ctx, client.Get, deviceInstance)
		case echonetlite.ClassDRElectricEnergyMeter:
			client := echonetlite.NewDRElectricEnergyMeterClient(conn)
			c = collector.NewDRElectricEnergyMeterCollector(ctx, client.Get, deviceInstance)
		case echonetlite.ClassPVPowerGeneration:
			client := echonetlite.NewPVPowerGenerationClient(conn)
			c = collector.NewPVPowerGenerationCollector(ctx, client.Get, deviceInstance)
		case echonetlite.ClassStorageBattery:
			client := echonetlite.NewStorageBatteryClient(conn)
			c = collector.NewStorageBatteryCollector(ctx, client.Get, deviceInstance)
		case echonetlite.ClassMultipleInputPCS:
			client := echonetlite.NewMultipleInputPCSClient(conn)
			c = collector.NewMultipleInputPCSCollector(ctx, client.Get, deviceInstance)
		case echonetlite.ClassInstantaneousWaterHeater:
			client := echonetlite.NewInstantaneousWaterHeaterClient(conn)
			c = collector.NewInstantaneousWaterHeaterCollector(ctx, client.Get, deviceInstance)
		case echonetlite.ClassWattHourMeter:
			client := echonetlite.NewWattHourMeterClient(conn)
			c = collector.NewWattHourMeterCollector(ctx, client.Get, deviceInstance)
		case echonetlite.ClassWaterFlowMeter:
			client := echonetlite.NewWaterFlowMeterClient(conn)
			c = collector.NewWaterFlowMeterCollector(ctx, client.Get, deviceInstance)
		case echonetlite.ClassGasMeter:
			client := echonetlite.NewGasMeterClient(conn)
			c = collector.NewGasMeterCollector(ctx, client.Get, deviceInstance)
		case echonetlite.ClassHybridWaterHeater:
			client := echonetlite.NewHybridWaterHeaterClient(conn)
			c = collector.NewHybridWaterHeaterCollector(ctx, client.Get, deviceInstance)
		default:
			continue
		}
		collectors = append(collectors, c)
	}
	return collectors
}

func newMetricsHandler(newCollectors func(context.Context) []prometheus.Collector) http.Handler {
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		registry := prometheus.NewRegistry()
		registry.MustRegister(newCollectors(r.Context())...)
		gatherers := prometheus.Gatherers{registry, prometheus.DefaultGatherer}
		promhttp.HandlerFor(gatherers, promhttp.HandlerOpts{}).ServeHTTP(w, r)
	})
	return promhttp.InstrumentMetricHandler(prometheus.DefaultRegisterer, handler)
}

func scanDeviceInstances(ctx context.Context, conn *echonetlite.Connection) (map[echonetlite.Instance]struct{}, error) {
	reqCtx, cancel := context.WithTimeout(ctx, *discoveryScanDuration)
	defer cancel()

	nodeScanner := echonetlite.NewNodeScanner(conn)

	slog.Info("scanning ECHONET Lite nodes")
	nodes, err := nodeScanner.Scan(reqCtx)
	if err != nil {
		return nil, err
	}
	slog.Info(fmt.Sprintf("scanned %d ECHONET Lite nodes", len(nodes)))

	deviceInstances := make(map[echonetlite.Instance]struct{})
	for _, node := range nodes {
		for _, deviceInstanceEOJ := range node.NodeProfile.SelfNodeInstanceListS {
			deviceInstances[echonetlite.NewInstance(node.Host, deviceInstanceEOJ)] = struct{}{}
		}
	}
	return deviceInstances, nil
}

func main() {
	flag.Parse()

	conn, err := echonetlite.NewConnection(*netMulticastInterface, *responseWait)
	if err != nil {
		log.Fatalf("connection error: %v", err)
	}
	defer conn.Close()

	deviceInstances, err := scanDeviceInstances(context.Background(), conn)
	if err != nil {
		log.Fatalf("startup failed: failed to scan nodes: %v", err)
	}

	info, _ := debug.ReadBuildInfo()
	prometheus.MustRegister(collector.NewBuildInfoCollector(info))
	mux := http.NewServeMux()
	mux.Handle("/metrics", newMetricsHandler(func(ctx context.Context) []prometheus.Collector {
		return newDeviceInstanceCollectors(ctx, conn, deviceInstances)
	}))
	server := &http.Server{Addr: *webListenAddr, Handler: mux}

	go func() {
		slog.Info(fmt.Sprintf("listening on %s", *webListenAddr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("http shutdown error", "err", err)
	}
}
