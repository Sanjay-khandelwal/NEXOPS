package docker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/docker-agent/internal/domain"
	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

func (c *Client) ContainerStats(ctx context.Context, id string) (domain.ContainerMetrics, error) {
	res, err := c.cli.ContainerStats(ctx, id, client.ContainerStatsOptions{
		IncludePreviousSample: true,
	})
	if err != nil {
		return domain.ContainerMetrics{}, fmt.Errorf("stats for container %q: %w", id, err)
	}
	defer res.Body.Close()

	var sample container.StatsResponse
	if err := json.NewDecoder(res.Body).Decode(&sample); err != nil {
		return domain.ContainerMetrics{}, fmt.Errorf("decode stats: %w", err)
	}

	return containerMetricsFromStats(sample), nil
}

func containerMetricsFromStats(sample container.StatsResponse) domain.ContainerMetrics {
	metrics := domain.ContainerMetrics{
		CPU: &domain.CPUMetrics{
			Sampled:              true,
			OnlineCores:          int(sample.CPUStats.OnlineCPUs),
			UserTimeSeconds:      float64(sample.CPUStats.CPUUsage.UsageInUsermode) / 1e9,
			SystemTimeSeconds:    float64(sample.CPUStats.CPUUsage.UsageInKernelmode) / 1e9,
			Periods:              sample.CPUStats.ThrottlingData.Periods,
			ThrottledPeriods:     sample.CPUStats.ThrottlingData.ThrottledPeriods,
			ThrottledTimeSeconds: float64(sample.CPUStats.ThrottlingData.ThrottledTime) / 1e9,
		},
		Memory: &domain.MemoryMetrics{
			UsageBytes: sample.MemoryStats.Usage,
			LimitBytes: sample.MemoryStats.Limit,
		},
		Network: &domain.NetworkMetrics{},
	}
	if !sample.Read.IsZero() {
		readAt := sample.Read
		metrics.SampledAt = &readAt
	}
	if metrics.CPU.OnlineCores == 0 {
		metrics.CPU.OnlineCores = len(sample.CPUStats.CPUUsage.PercpuUsage)
	}

	// Match Docker's stats display by excluding inactive file cache.
	cache, ok := sample.MemoryStats.Stats["inactive_file"] // cgroup v2
	if !ok {
		cache = sample.MemoryStats.Stats["total_inactive_file"] // cgroup v1
	}
	if cache < metrics.Memory.UsageBytes {
		metrics.Memory.UsageBytes -= cache
	}

	cpuDelta := float64(sample.CPUStats.CPUUsage.TotalUsage) -
		float64(sample.PreCPUStats.CPUUsage.TotalUsage)
	systemDelta := float64(sample.CPUStats.SystemUsage) -
		float64(sample.PreCPUStats.SystemUsage)
	if cpuDelta > 0 && systemDelta > 0 {
		metrics.CPU.UtilizationPercent =
			cpuDelta / systemDelta * float64(metrics.CPU.OnlineCores) * 100
	}

	if !sample.Read.IsZero() && !sample.PreRead.IsZero() && sample.Read.After(sample.PreRead) {
		previous := sample.PreCPUStats.ThrottlingData
		current := sample.CPUStats.ThrottlingData
		if current.Periods >= previous.Periods &&
			current.ThrottledPeriods >= previous.ThrottledPeriods {
			metrics.CPU.ThrottlingAvailable = true
			periods := current.Periods - previous.Periods
			throttledPeriods := current.ThrottledPeriods - previous.ThrottledPeriods
			if periods > 0 {
				metrics.CPU.ThrottledPercent =
					float64(throttledPeriods) / float64(periods) * 100
			}
		}
	}

	for _, network := range sample.Networks {
		metrics.Network.ReceivedBytes += network.RxBytes
		metrics.Network.SentBytes += network.TxBytes
	}

	return metrics
}
