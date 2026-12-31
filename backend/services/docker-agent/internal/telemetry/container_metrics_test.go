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
)

func TestContainerMetricsExporterSendsGroupedCPUMetricsOverOTLP(t *testing.T) {
	requests := make(chan struct {
		path        string
		contentType string
		bodySize    int
	}, 4)
	server := httptest.NewServer(http.HandlerFunc(func(writer http.ResponseWriter, request *http.Request) {
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Errorf("read OTLP request body: %v", err)
		}
		requests <- struct {
			path        string
			contentType string
			bodySize    int
		}{request.URL.Path, request.Header.Get("Content-Type"), len(body)}
		writer.Header().Set("Content-Type", "application/x-protobuf")
		writer.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	t.Setenv("OTEL_EXPORTER_OTLP_ENDPOINT", server.URL)
	t.Setenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT", "")

	exporter, err := NewContainerMetricsExporter(context.Background(), "agent-1", "test")
	if err != nil {
		t.Fatalf("create OpenTelemetry exporter: %v", err)
	}
	exporter.Record([]domain.Container{{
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
		},
	}})

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := exporter.Shutdown(ctx); err != nil {
		t.Fatalf("flush and shut down OpenTelemetry exporter: %v", err)
	}

	select {
	case request := <-requests:
		if request.path != "/v1/metrics" ||
			!strings.HasPrefix(request.contentType, "application/x-protobuf") ||
			request.bodySize == 0 {
			t.Fatalf("OTLP request = %+v", request)
		}
	default:
		t.Fatal("OpenTelemetry metrics were not sent to the configured OTLP endpoint")
	}
}

func floatPointer(value float64) *float64 {
	return &value
}
