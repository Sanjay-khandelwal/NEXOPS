package telemetry

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/domain"
	collectormetrics "go.opentelemetry.io/proto/otlp/collector/metrics/v1"
	metricdata "go.opentelemetry.io/proto/otlp/metrics/v1"
	"google.golang.org/protobuf/proto"
)

func TestContainerMetricsExporterSendsDockerMetricsOverOTLP(t *testing.T) {
	requests := make(chan struct {
		path        string
		contentType string
		body        []byte
	}, 4)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Errorf("read OTLP request body: %v", err)
		}
		requests <- struct {
			path        string
			contentType string
			body        []byte
		}{request.URL.Path, request.Header.Get("Content-Type"), body}
		writer.Header().Set("Content-Type", "application/x-protobuf")
		writer.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", server.URL)
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", "")

	networkAvailable := true
	exporter, err := NewContainerMetricsExporter(context.Background(), "agent-1", "test")
	if err != nil {
		t.Fatalf("create OpenTelemetry exporter: %v", err)
	}
	exporter.Record([]domain.Container{
		{
			ID:    "container-1",
			Name:  "api",
			Image: "example/api:latest",
			State: "running",
			Metrics: &domain.ContainerMetrics{
				CPU: &domain.CPUMetrics{
					Sampled:              true,
					UtilizationPercent:   25,
					UserTimeSeconds:      10,
					SystemTimeSeconds:    2,
					LimitAvailable:       true,
					LimitCores:           floatPointer(1),
					ThrottlingAvailable:  true,
					Periods:              100,
					ThrottledPeriods:     10,
					ThrottledTimeSeconds: 0.5,
					ThrottledPercent:     10,
				},
				Memory: &domain.MemoryMetrics{
					UsageBytes: 1024,
					LimitBytes: 4096,
				},
				Network: &domain.NetworkMetrics{
					Available: &networkAvailable,
					Interfaces: []domain.NetworkInterfaceMetrics{{
						Name:            "eth0",
						ReceivedBytes:   10,
						SentBytes:       20,
						ReceivedPackets: 3,
						SentPackets:     4,
						ReceivedErrors:  1,
						SentErrors:      2,
						ReceivedDropped: 5,
						SentDropped:     6,
					}},
				},
				DiskIO: &domain.DiskIOMetrics{
					Available:           true,
					OperationsAvailable: true,
					ReadBytes:           100,
					WriteBytes:          200,
					ReadOperations:      7,
					WriteOperations:     8,
				},
			},
		},
		{
			ID:    "container-2",
			Name:  "worker",
			Image: "example/worker:latest",
			State: "running",
			Metrics: &domain.ContainerMetrics{
				Memory: &domain.MemoryMetrics{UsageBytes: 512, LimitBytes: 2048},
			},
		},
		{
			ID:    "container-3",
			Name:  "worker-without-io",
			Image: "example/worker:latest",
			State: "running",
			Metrics: &domain.ContainerMetrics{
				Network: &domain.NetworkMetrics{Available: boolPointer(false)},
				DiskIO: &domain.DiskIOMetrics{
					Available:           true,
					OperationsAvailable: false,
					ReadBytes:           50,
					WriteBytes:          60,
				},
			},
		},
	})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := exporter.Shutdown(ctx); err != nil {
		t.Fatalf("flush and shut down OpenTelemetry exporter: %v", err)
	}

	select {
	case request := <-requests:
		if request.path != "/v1/metrics" ||
			!strings.HasPrefix(request.contentType, "application/x-protobuf") ||
			len(request.body) == 0 {
			t.Fatalf("OTLP request path=%q content-type=%q body-size=%d",
				request.path, request.contentType, len(request.body))
		}
		var payload collectormetrics.ExportMetricsServiceRequest
		if err := proto.Unmarshal(request.body, &payload); err != nil {
			t.Fatalf("decode OTLP metrics payload: %v", err)
		}
		found := make(map[string]bool)
		hasInterfaceAttribute := false
		hasMemoryOnlyContainer := false
		hasUnavailableNetwork := false
		hasUnavailableDiskOperations := false
		for _, resourceMetrics := range payload.ResourceMetrics {
			for _, scopeMetrics := range resourceMetrics.ScopeMetrics {
				for _, exportedMetric := range scopeMetrics.Metrics {
					hasData := len(exportedMetric.GetGauge().GetDataPoints()) > 0 ||
						len(exportedMetric.GetSum().GetDataPoints()) > 0
					if !hasData {
						continue
					}
					found[exportedMetric.Name] = true
					if exportedMetric.Name == "nexops.container.network.received_bytes" {
						for _, point := range exportedMetric.GetSum().GetDataPoints() {
							for _, attribute := range point.Attributes {
								if attribute.Key == "network.interface.name" &&
									attribute.Value.GetStringValue() == "eth0" {
									hasInterfaceAttribute = true
								}
							}
						}
					}
					if exportedMetric.Name == "nexops.container.memory.usage" {
						for _, point := range exportedMetric.GetGauge().GetDataPoints() {
							for _, attribute := range point.Attributes {
								if attribute.Key == "container.id" &&
									attribute.Value.GetStringValue() == "container-2" {
									hasMemoryOnlyContainer = true
								}
							}
							switch exportedMetric.Name {
							case "nexops.container.network.received_bytes":
								hasUnavailableNetwork = hasUnavailableNetwork ||
									hasContainerAttribute(exportedMetric.GetSum().GetDataPoints(), "container-3")
							case "nexops.container.disk.read_operations":
								hasUnavailableDiskOperations = hasUnavailableDiskOperations ||
									hasContainerAttribute(exportedMetric.GetSum().GetDataPoints(), "container-3")
							}
						}
					}
				}
			}
		}
		expectedMetrics := []string{
			"nexops.container.cpu.utilization",
			"nexops.container.memory.usage",
			"nexops.container.memory.limit",
			"nexops.container.network.received_bytes",
			"nexops.container.network.sent_bytes",
			"nexops.container.network.received_packets",
			"nexops.container.network.sent_packets",
			"nexops.container.network.received_errors",
			"nexops.container.network.sent_errors",
			"nexops.container.network.received_dropped",
			"nexops.container.network.sent_dropped",
			"nexops.container.disk.read_bytes",
			"nexops.container.disk.write_bytes",
			"nexops.container.disk.read_operations",
			"nexops.container.disk.write_operations",
		}
		for _, name := range expectedMetrics {
			if !found[name] {
				t.Errorf("OTLP payload is missing metric %q", name)
			}
		}
		if !hasInterfaceAttribute {
			t.Error("network metric is missing network.interface.name=eth0")
		}
		if !hasMemoryOnlyContainer {
			t.Error("memory metrics were not exported for a container without a CPU sample")
		}
		if hasUnavailableNetwork {
			t.Error("network metrics were exported while Docker marked them unavailable")
		}
		if hasUnavailableDiskOperations {
			t.Error("disk operations were exported while Docker marked them unavailable")
		}
	default:
		t.Fatal("OpenTelemetry metrics were not sent to the configured OTLP endpoint")
	}
}

func floatPointer(value float64) *float64 {
	return &value
}

func boolPointer(value bool) *bool {
	return &value
}

func hasContainerAttribute(points []*metricdata.NumberDataPoint, containerID string) bool {
	for _, point := range points {
		for _, attribute := range point.Attributes {
			if attribute.Key == "container.id" && attribute.Value.GetStringValue() == containerID {
				return true
			}
		}
	}
	return false
}
