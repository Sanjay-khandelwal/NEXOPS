package telemetry

import (
	"context"
	"errors"
	"fmt"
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

	memory  memoryInstruments
	network networkInstruments
	disk    diskInstruments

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

type memoryInstruments struct {
	usage metric.Float64ObservableGauge
	limit metric.Float64ObservableGauge
}

type networkInstruments struct {
	receivedBytes   metric.Float64ObservableCounter
	sentBytes       metric.Float64ObservableCounter
	receivedPackets metric.Float64ObservableCounter
	sentPackets     metric.Float64ObservableCounter
	receivedErrors  metric.Float64ObservableCounter
	sentErrors      metric.Float64ObservableCounter
	receivedDropped metric.Float64ObservableCounter
	sentDropped     metric.Float64ObservableCounter
}

type diskInstruments struct {
	readBytes       metric.Float64ObservableCounter
	writeBytes      metric.Float64ObservableCounter
	readOperations  metric.Float64ObservableCounter
	writeOperations metric.Float64ObservableCounter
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
	if err := metrics.createResourceInstruments(meter); err != nil {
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
		metrics.memory.usage,
		metrics.memory.limit,
		metrics.network.receivedBytes,
		metrics.network.sentBytes,
		metrics.network.receivedPackets,
		metrics.network.sentPackets,
		metrics.network.receivedErrors,
		metrics.network.sentErrors,
		metrics.network.receivedDropped,
		metrics.network.sentDropped,
		metrics.disk.readBytes,
		metrics.disk.writeBytes,
		metrics.disk.readOperations,
		metrics.disk.writeOperations,
	)
	if err != nil {
		return nil, errors.Join(err, provider.Shutdown(ctx))
	}
	return metrics, nil
}

func (m *ContainerMetricsExporter) createResourceInstruments(meter metric.Meter) error {
	var err error
	if m.memory.usage, err = meter.Float64ObservableGauge(
		"nexops.container.memory.usage",
		metric.WithDescription("Container memory usage excluding inactive file cache."),
		metric.WithUnit("By"),
	); err != nil {
		return fmt.Errorf("create memory usage instrument: %w", err)
	}
	if m.memory.limit, err = meter.Float64ObservableGauge(
		"nexops.container.memory.limit",
		metric.WithDescription("Container memory limit reported by Docker."),
		metric.WithUnit("By"),
	); err != nil {
		return fmt.Errorf("create memory limit instrument: %w", err)
	}

	if m.network.receivedBytes, err = meter.Float64ObservableCounter(
		"nexops.container.network.received_bytes",
		metric.WithDescription("Cumulative bytes received by a container network interface."),
		metric.WithUnit("By"),
	); err != nil {
		return fmt.Errorf("create received network bytes instrument: %w", err)
	}
	if m.network.sentBytes, err = meter.Float64ObservableCounter(
		"nexops.container.network.sent_bytes",
		metric.WithDescription("Cumulative bytes sent by a container network interface."),
		metric.WithUnit("By"),
	); err != nil {
		return fmt.Errorf("create sent network bytes instrument: %w", err)
	}
	if m.network.receivedPackets, err = meter.Float64ObservableCounter(
		"nexops.container.network.received_packets",
		metric.WithDescription("Cumulative packets received by a container network interface."),
		metric.WithUnit("{packet}"),
	); err != nil {
		return fmt.Errorf("create received network packets instrument: %w", err)
	}
	if m.network.sentPackets, err = meter.Float64ObservableCounter(
		"nexops.container.network.sent_packets",
		metric.WithDescription("Cumulative packets sent by a container network interface."),
		metric.WithUnit("{packet}"),
	); err != nil {
		return fmt.Errorf("create sent network packets instrument: %w", err)
	}
	if m.network.receivedErrors, err = meter.Float64ObservableCounter(
		"nexops.container.network.received_errors",
		metric.WithDescription("Cumulative receive errors reported by a container network interface."),
		metric.WithUnit("{error}"),
	); err != nil {
		return fmt.Errorf("create received network errors instrument: %w", err)
	}
	if m.network.sentErrors, err = meter.Float64ObservableCounter(
		"nexops.container.network.sent_errors",
		metric.WithDescription("Cumulative transmit errors reported by a container network interface."),
		metric.WithUnit("{error}"),
	); err != nil {
		return fmt.Errorf("create sent network errors instrument: %w", err)
	}
	if m.network.receivedDropped, err = meter.Float64ObservableCounter(
		"nexops.container.network.received_dropped",
		metric.WithDescription("Cumulative received packets dropped by a container network interface."),
		metric.WithUnit("{packet}"),
	); err != nil {
		return fmt.Errorf("create received network drops instrument: %w", err)
	}
	if m.network.sentDropped, err = meter.Float64ObservableCounter(
		"nexops.container.network.sent_dropped",
		metric.WithDescription("Cumulative transmitted packets dropped by a container network interface."),
		metric.WithUnit("{packet}"),
	); err != nil {
		return fmt.Errorf("create sent network drops instrument: %w", err)
	}

	if m.disk.readBytes, err = meter.Float64ObservableCounter(
		"nexops.container.disk.read_bytes",
		metric.WithDescription("Cumulative bytes read from container block devices."),
		metric.WithUnit("By"),
	); err != nil {
		return fmt.Errorf("create disk read bytes instrument: %w", err)
	}
	if m.disk.writeBytes, err = meter.Float64ObservableCounter(
		"nexops.container.disk.write_bytes",
		metric.WithDescription("Cumulative bytes written to container block devices."),
		metric.WithUnit("By"),
	); err != nil {
		return fmt.Errorf("create disk write bytes instrument: %w", err)
	}
	if m.disk.readOperations, err = meter.Float64ObservableCounter(
		"nexops.container.disk.read_operations",
		metric.WithDescription("Cumulative container block-device read operations."),
		metric.WithUnit("{operation}"),
	); err != nil {
		return fmt.Errorf("create disk read operations instrument: %w", err)
	}
	if m.disk.writeOperations, err = meter.Float64ObservableCounter(
		"nexops.container.disk.write_operations",
		metric.WithDescription("Cumulative container block-device write operations."),
		metric.WithUnit("{operation}"),
	); err != nil {
		return fmt.Errorf("create disk write operations instrument: %w", err)
	}
	return nil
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
		if container.State != "running" || container.Metrics == nil {
			continue
		}
		attributes := []attribute.KeyValue{
			attribute.String("agent.id", m.agentID),
			attribute.String("container.id", container.ID),
			attribute.String("container.name", container.Name),
			attribute.String("container.image", container.Image),
			attribute.String("container.started_at", container.StartedAt),
		}
		containerAttributes := metric.WithAttributes(attributes...)
		if cpu := container.Metrics.CPU; cpu != nil && cpu.Sampled {
			observer.ObserveFloat64(m.cpuUtilization, cpu.UtilizationPercent/100, containerAttributes)
			observer.ObserveFloat64(m.cpuTime, cpu.UserTimeSeconds+cpu.SystemTimeSeconds, containerAttributes)
			observer.ObserveFloat64(m.cpuUserTime, cpu.UserTimeSeconds, containerAttributes)
			observer.ObserveFloat64(m.cpuSystemTime, cpu.SystemTimeSeconds, containerAttributes)
			if cpu.LimitAvailable && cpu.LimitCores != nil {
				observer.ObserveFloat64(m.cpuLimit, *cpu.LimitCores, containerAttributes)
			}
			if cpu.ThrottlingAvailable {
				observer.ObserveFloat64(m.cpuPeriods, float64(cpu.Periods), containerAttributes)
				observer.ObserveFloat64(m.cpuThrottledPeriods, float64(cpu.ThrottledPeriods), containerAttributes)
				observer.ObserveFloat64(m.cpuThrottledTime, cpu.ThrottledTimeSeconds, containerAttributes)
				observer.ObserveFloat64(m.cpuThrottleRatio, cpu.ThrottledPercent/100, containerAttributes)
			}
		}
		if memory := container.Metrics.Memory; memory != nil {
			observer.ObserveFloat64(m.memory.usage, float64(memory.UsageBytes), containerAttributes)
			observer.ObserveFloat64(m.memory.limit, float64(memory.LimitBytes), containerAttributes)
		}
		if network := container.Metrics.Network; network != nil &&
			(network.Available == nil || *network.Available) {
			for _, networkInterface := range network.Interfaces {
				interfaceAttributes := append(
					append([]attribute.KeyValue(nil), attributes...),
					attribute.String("network.interface.name", networkInterface.Name),
				)
				interfaceOptions := metric.WithAttributes(interfaceAttributes...)
				observer.ObserveFloat64(m.network.receivedBytes, float64(networkInterface.ReceivedBytes), interfaceOptions)
				observer.ObserveFloat64(m.network.sentBytes, float64(networkInterface.SentBytes), interfaceOptions)
				observer.ObserveFloat64(m.network.receivedPackets, float64(networkInterface.ReceivedPackets), interfaceOptions)
				observer.ObserveFloat64(m.network.sentPackets, float64(networkInterface.SentPackets), interfaceOptions)
				observer.ObserveFloat64(m.network.receivedErrors, float64(networkInterface.ReceivedErrors), interfaceOptions)
				observer.ObserveFloat64(m.network.sentErrors, float64(networkInterface.SentErrors), interfaceOptions)
				observer.ObserveFloat64(m.network.receivedDropped, float64(networkInterface.ReceivedDropped), interfaceOptions)
				observer.ObserveFloat64(m.network.sentDropped, float64(networkInterface.SentDropped), interfaceOptions)
			}
		}
		if disk := container.Metrics.DiskIO; disk != nil && disk.Available {
			observer.ObserveFloat64(m.disk.readBytes, float64(disk.ReadBytes), containerAttributes)
			observer.ObserveFloat64(m.disk.writeBytes, float64(disk.WriteBytes), containerAttributes)
			if disk.OperationsAvailable {
				observer.ObserveFloat64(m.disk.readOperations, float64(disk.ReadOperations), containerAttributes)
				observer.ObserveFloat64(m.disk.writeOperations, float64(disk.WriteOperations), containerAttributes)
			}
		}
	}
	return nil
}
