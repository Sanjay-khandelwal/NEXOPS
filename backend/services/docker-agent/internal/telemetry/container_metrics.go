package telemetry

import (
	"context"
	"errors"
	"os"
	"strings"
	"sync"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/domain"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetrichttp"
	"go.opentelemetry.io/otel/metric"
	sdkmetric "go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"
)

type ContainerMetricsExporter struct {
	mu           sync.RWMutex
	agentID      string
	containers   []domain.Container
	provider     *sdkmetric.MeterProvider
	registration metric.Registration

	cpuUtilization      metric.Float64ObservableGauge
	cpuTime             metric.Float64ObservableCounter
	cpuUserTime         metric.Float64ObservableCounter
	cpuSystemTime       metric.Float64ObservableCounter
	cpuLimit            metric.Float64ObservableGauge
	cpuPeriods          metric.Float64ObservableCounter
	cpuThrottledPeriods metric.Float64ObservableCounter
	cpuThrottledTime    metric.Float64ObservableCounter
	cpuThrottleRatio    metric.Float64ObservableGauge
}

func NewContainerMetricsExporter(ctx context.Context, agentID, version string) (*ContainerMetricsExporter, error) {
	if strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT")) == "" &&
		strings.TrimSpace(os.Getenv("OTEL_EXPORTER_OTLP_METRICS_ENDPOINT")) == "" {
		return nil, nil
	}

	exporter, err := otlpmetrichttp.New(ctx)
	if err != nil {
		return nil, err
	}
	provider := sdkmetric.NewMeterProvider(
		sdkmetric.WithReader(sdkmetric.NewPeriodicReader(exporter)),
		sdkmetric.WithResource(resource.NewSchemaless(
			attribute.String("service.name", "nexops-docker-agent"),
			attribute.String("service.version", version),
		)),
	)
	meter := provider.Meter("github.com/Sanjay-khandelwal/NEXOPS/docker-agent")
	metrics := &ContainerMetricsExporter{agentID: agentID, provider: provider}
	if metrics.cpuUtilization, err = meter.Float64ObservableGauge(
		"nexops.container.cpu.utilization",
		metric.WithDescription("Container CPU utilization as a ratio of host CPU capacity."),
		metric.WithUnit("1"),
	); err != nil {
		return nil, errors.Join(err, provider.Shutdown(ctx))
	}
	if metrics.cpuTime, err = meter.Float64ObservableCounter(
		"nexops.container.cpu.time",
		metric.WithDescription("Cumulative container CPU time."),
		metric.WithUnit("s"),
	); err != nil {
		return nil, errors.Join(err, provider.Shutdown(ctx))
	}
	if metrics.cpuUserTime, err = meter.Float64ObservableCounter(
		"nexops.container.cpu.user_time",
		metric.WithDescription("Cumulative container CPU time spent in user mode."),
		metric.WithUnit("s"),
	); err != nil {
		return nil, errors.Join(err, provider.Shutdown(ctx))
	}
	if metrics.cpuSystemTime, err = meter.Float64ObservableCounter(
		"nexops.container.cpu.system_time",
		metric.WithDescription("Cumulative container CPU time spent in system mode."),
		metric.WithUnit("s"),
	); err != nil {
		return nil, errors.Join(err, provider.Shutdown(ctx))
	}
	if metrics.cpuLimit, err = meter.Float64ObservableGauge(
		"nexops.container.cpu.limit",
		metric.WithDescription("Configured hard CPU limit in CPU cores; absent means no hard CPU limit is configured."),
		metric.WithUnit("{cpu}"),
	); err != nil {
		return nil, errors.Join(err, provider.Shutdown(ctx))
	}
	if metrics.cpuPeriods, err = meter.Float64ObservableCounter(
		"nexops.container.cpu.periods",
		metric.WithDescription("Cumulative CPU scheduling periods."),
		metric.WithUnit("{period}"),
	); err != nil {
		return nil, errors.Join(err, provider.Shutdown(ctx))
	}
	if metrics.cpuThrottledPeriods, err = meter.Float64ObservableCounter(
		"nexops.container.cpu.throttled_periods",
		metric.WithDescription("Cumulative CPU scheduling periods in which the container was throttled."),
		metric.WithUnit("{period}"),
	); err != nil {
		return nil, errors.Join(err, provider.Shutdown(ctx))
	}
	if metrics.cpuThrottledTime, err = meter.Float64ObservableCounter(
		"nexops.container.cpu.throttled_time",
		metric.WithDescription("Cumulative time the container was throttled."),
		metric.WithUnit("s"),
	); err != nil {
		return nil, errors.Join(err, provider.Shutdown(ctx))
	}
	if metrics.cpuThrottleRatio, err = meter.Float64ObservableGauge(
		"nexops.container.cpu.throttled_ratio",
		metric.WithDescription("Share of CPU scheduling periods throttled in the latest sample."),
		metric.WithUnit("1"),
	); err != nil {
		return nil, errors.Join(err, provider.Shutdown(ctx))
	}

	metrics.registration, err = meter.RegisterCallback(metrics.observe,
		metrics.cpuUtilization,
		metrics.cpuTime,
		metrics.cpuUserTime,
		metrics.cpuSystemTime,
		metrics.cpuLimit,
		metrics.cpuPeriods,
		metrics.cpuThrottledPeriods,
		metrics.cpuThrottledTime,
		metrics.cpuThrottleRatio,
	)
	if err != nil {
		return nil, errors.Join(err, provider.Shutdown(ctx))
	}
	return metrics, nil
}

func (m *ContainerMetricsExporter) Record(containers []domain.Container) {
	if m == nil {
		return
	}
	m.mu.Lock()
	m.containers = append(m.containers[:0], containers...)
	m.mu.Unlock()
}

func (m *ContainerMetricsExporter) Shutdown(ctx context.Context) error {
	if m == nil {
		return nil
	}
	flushErr := m.provider.ForceFlush(ctx)
	var unregisterErr error
	if m.registration != nil {
		unregisterErr = m.registration.Unregister()
	}
	return errors.Join(flushErr, unregisterErr, m.provider.Shutdown(ctx))
}

func (m *ContainerMetricsExporter) observe(_ context.Context, observer metric.Observer) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	for _, container := range m.containers {
		if container.State != "running" || container.Metrics == nil ||
			container.Metrics.CPU == nil || !container.Metrics.CPU.Sampled {
			continue
		}
		cpu := container.Metrics.CPU
		attributes := metric.WithAttributes(
			attribute.String("agent.id", m.agentID),
			attribute.String("container.id", container.ID),
			attribute.String("container.name", container.Name),
			attribute.String("container.image", container.Image),
			attribute.String("container.started_at", container.StartedAt),
		)
		observer.ObserveFloat64(m.cpuUtilization, cpu.UtilizationPercent/100, attributes)
		observer.ObserveFloat64(m.cpuTime, cpu.UserTimeSeconds+cpu.SystemTimeSeconds, attributes)
		observer.ObserveFloat64(m.cpuUserTime, cpu.UserTimeSeconds, attributes)
		observer.ObserveFloat64(m.cpuSystemTime, cpu.SystemTimeSeconds, attributes)
		if cpu.LimitAvailable && cpu.LimitCores != nil {
			observer.ObserveFloat64(m.cpuLimit, *cpu.LimitCores, attributes)
		}
		if cpu.ThrottlingAvailable {
			observer.ObserveFloat64(m.cpuPeriods, float64(cpu.Periods), attributes)
			observer.ObserveFloat64(m.cpuThrottledPeriods, float64(cpu.ThrottledPeriods), attributes)
			observer.ObserveFloat64(m.cpuThrottledTime, cpu.ThrottledTimeSeconds, attributes)
			observer.ObserveFloat64(m.cpuThrottleRatio, cpu.ThrottledPercent/100, attributes)
		}
	}
	return nil
}
