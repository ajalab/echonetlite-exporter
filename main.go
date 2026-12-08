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
	collectorInterval     = flag.Duration("collector.interval", 15*time.Second, "Interval for collecting metrics from ECHONET Lite device instances")
	responseWait          = flag.Duration("collector.timeout", 10*time.Second, "Response wait per ECHONET Lite Get request, subject to the applicable AIF minimum")
)

type startCollector interface {
	prometheus.Collector
	Start(context.Context)
}

type Exporter struct {
	collectors []startCollector
}

func NewExporter(conn *echonetlite.Connection, deviceInstancesByClass map[uint16][]echonetlite.Instance) *Exporter {
	interval := *collectorInterval
	return &Exporter{
		collectors: []startCollector{
			collector.NewPowerDistributionBoardMeteringCollector(
				echonetlite.NewPowerDistributionBoardMeteringClient(conn).Get,
				interval, deviceInstancesByClass[echonetlite.ClassPowerDistributionBoardMetering],
			),
			collector.NewDRElectricEnergyMeterCollector(
				echonetlite.NewDRElectricEnergyMeterClient(conn).Get,
				interval, deviceInstancesByClass[echonetlite.ClassDRElectricEnergyMeter],
			),
			collector.NewPVPowerGenerationCollector(
				echonetlite.NewPVPowerGenerationClient(conn).Get,
				interval, deviceInstancesByClass[echonetlite.ClassPVPowerGeneration],
			),
			collector.NewStorageBatteryCollector(
				echonetlite.NewStorageBatteryClient(conn).Get,
				interval, deviceInstancesByClass[echonetlite.ClassStorageBattery],
			),
			collector.NewMultipleInputPCSCollector(
				echonetlite.NewMultipleInputPCSClient(conn).Get,
				interval, deviceInstancesByClass[echonetlite.ClassMultipleInputPCS],
			),
			collector.NewInstantaneousWaterHeaterCollector(
				echonetlite.NewInstantaneousWaterHeaterClient(conn).Get,
				interval, deviceInstancesByClass[echonetlite.ClassInstantaneousWaterHeater],
			),
			collector.NewWattHourMeterCollector(
				echonetlite.NewWattHourMeterClient(conn).Get,
				interval, deviceInstancesByClass[echonetlite.ClassWattHourMeter],
			),
			collector.NewWaterFlowMeterCollector(
				echonetlite.NewWaterFlowMeterClient(conn).Get,
				interval, deviceInstancesByClass[echonetlite.ClassWaterFlowMeter],
			),
			collector.NewGasMeterCollector(
				echonetlite.NewGasMeterClient(conn).Get,
				interval, deviceInstancesByClass[echonetlite.ClassGasMeter],
			),
			collector.NewHybridWaterHeaterCollector(
				echonetlite.NewHybridWaterHeaterClient(conn).Get,
				interval, deviceInstancesByClass[echonetlite.ClassHybridWaterHeater],
			),
		},
	}
}

func (e *Exporter) RegisterCollectors() {
	for _, c := range e.collectors {
		prometheus.MustRegister(c)
	}
}

func (e *Exporter) Start(ctx context.Context) {
	for _, c := range e.collectors {
		c.Start(ctx)
	}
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

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	info, _ := debug.ReadBuildInfo()
	prometheus.MustRegister(collector.NewBuildInfoCollector(info))
	http.Handle("/metrics", promhttp.Handler())
	server := &http.Server{Addr: *webListenAddr}

	go func() {
		slog.Info(fmt.Sprintf("listening on %s", *webListenAddr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("http server error: %v", err)
		}
	}()

	conn, err := echonetlite.NewConnection(*netMulticastInterface, *responseWait)
	if err != nil {
		log.Fatalf("connection error: %v", err)
	}
	defer conn.Close()

	deviceInstancesByClass, err := scanDeviceInstances(ctx, conn)
	if err != nil {
		log.Fatalf("startup failed: failed to scan nodes: %v", err)
	}

	exporter := NewExporter(conn, deviceInstancesByClass)
	exporter.RegisterCollectors()
	exporter.Start(ctx)

	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		slog.Error("http shutdown error", "err", err)
	}
}
