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

func newDeviceInstanceCollectors(ctx context.Context, conn *echonetlite.Connection, deviceInstancesByClass map[uint16][]echonetlite.Instance) []prometheus.Collector {
	return []prometheus.Collector{
		collector.NewPowerDistributionBoardMeteringCollector(
			ctx,
			echonetlite.NewPowerDistributionBoardMeteringClient(conn).Get,
			deviceInstancesByClass[echonetlite.ClassPowerDistributionBoardMetering],
		),
		collector.NewDRElectricEnergyMeterCollector(
			ctx,
			echonetlite.NewDRElectricEnergyMeterClient(conn).Get,
			deviceInstancesByClass[echonetlite.ClassDRElectricEnergyMeter],
		),
		collector.NewPVPowerGenerationCollector(
			ctx,
			echonetlite.NewPVPowerGenerationClient(conn).Get,
			deviceInstancesByClass[echonetlite.ClassPVPowerGeneration],
		),
		collector.NewStorageBatteryCollector(
			ctx,
			echonetlite.NewStorageBatteryClient(conn).Get,
			deviceInstancesByClass[echonetlite.ClassStorageBattery],
		),
		collector.NewMultipleInputPCSCollector(
			ctx,
			echonetlite.NewMultipleInputPCSClient(conn).Get,
			deviceInstancesByClass[echonetlite.ClassMultipleInputPCS],
		),
		collector.NewInstantaneousWaterHeaterCollector(
			ctx,
			echonetlite.NewInstantaneousWaterHeaterClient(conn).Get,
			deviceInstancesByClass[echonetlite.ClassInstantaneousWaterHeater],
		),
		collector.NewWattHourMeterCollector(
			ctx,
			echonetlite.NewWattHourMeterClient(conn).Get,
			deviceInstancesByClass[echonetlite.ClassWattHourMeter],
		),
		collector.NewWaterFlowMeterCollector(
			ctx,
			echonetlite.NewWaterFlowMeterClient(conn).Get,
			deviceInstancesByClass[echonetlite.ClassWaterFlowMeter],
		),
		collector.NewGasMeterCollector(
			ctx,
			echonetlite.NewGasMeterClient(conn).Get,
			deviceInstancesByClass[echonetlite.ClassGasMeter],
		),
		collector.NewHybridWaterHeaterCollector(
			ctx,
			echonetlite.NewHybridWaterHeaterClient(conn).Get,
			deviceInstancesByClass[echonetlite.ClassHybridWaterHeater],
		),
	}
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

func scanDeviceInstances(ctx context.Context, conn *echonetlite.Connection) (map[uint16][]echonetlite.Instance, error) {
	reqCtx, cancel := context.WithTimeout(ctx, *discoveryScanDuration)
	defer cancel()

	nodeScanner := echonetlite.NewNodeScanner(conn)

	slog.Info("scanning ECHONET Lite nodes")
	nodes, err := nodeScanner.Scan(reqCtx)
	if err != nil {
		return nil, err
	}
	slog.Info(fmt.Sprintf("scanned %d ECHONET Lite nodes", len(nodes)))

	deviceInstancesByClass := make(map[uint16][]echonetlite.Instance)
	for _, node := range nodes {
		for _, deviceInstanceEOJ := range node.NodeProfile.SelfNodeInstanceListS {
			class := deviceInstanceEOJ.Class()
			deviceInstancesByClass[class] = append(deviceInstancesByClass[class], echonetlite.NewInstance(node.Host, deviceInstanceEOJ))
		}
	}
	return deviceInstancesByClass, nil
}

func main() {
	flag.Parse()

	conn, err := echonetlite.NewConnection(*netMulticastInterface, *responseWait)
	if err != nil {
		log.Fatalf("connection error: %v", err)
	}
	defer conn.Close()

	deviceInstancesByClass, err := scanDeviceInstances(context.Background(), conn)
	if err != nil {
		log.Fatalf("startup failed: failed to scan nodes: %v", err)
	}

	info, _ := debug.ReadBuildInfo()
	prometheus.MustRegister(collector.NewBuildInfoCollector(info))
	mux := http.NewServeMux()
	mux.Handle("/metrics", newMetricsHandler(func(ctx context.Context) []prometheus.Collector {
		return newDeviceInstanceCollectors(ctx, conn, deviceInstancesByClass)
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
