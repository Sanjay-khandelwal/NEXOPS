package docker

import (
	"testing"
	"time"

	"github.com/moby/moby/api/types/container"
)

func TestContainerMetricsFromStatsCalculatesCPUAndGroupsMetrics(t *testing.T) {
	now := time.Now().UTC()
	sample := container.StatsResponse{
		Read:    now,
		PreRead: now.Add(-15 * time.Second),
		CPUStats: container.CPUStats{
			CPUUsage: container.CPUUsage{
				TotalUsage:        2_000_000_000,
				UsageInUsermode:   1_500_000_000,
				UsageInKernelmode: 500_000_000,
				PercpuUsage:       []uint64{1, 2, 3, 4},
			},
			SystemUsage: 8_000_000_000,
			ThrottlingData: container.ThrottlingData{
				Periods:          50,
				ThrottledPeriods: 8,
				ThrottledTime:    2_500_000_000,
			},
		},
		PreCPUStats: container.CPUStats{
			CPUUsage:    container.CPUUsage{TotalUsage: 1_000_000_000},
			SystemUsage: 4_000_000_000,
			ThrottlingData: container.ThrottlingData{
				Periods:          40,
				ThrottledPeriods: 3,
				ThrottledTime:    1_000_000_000,
			},
		},
		MemoryStats: container.MemoryStats{
			Usage: 100,
			Limit: 500,
			Stats: map[string]uint64{"inactive_file": 10},
		},
		Networks: map[string]container.NetworkStats{
			"eth0": {RxBytes: 120, TxBytes: 80},
			"eth1": {RxBytes: 30, TxBytes: 20},
		},
	}

	metrics := containerMetricsFromStats(sample)
	if metrics.CPU == nil || !metrics.CPU.Sampled ||
		metrics.CPU.UtilizationPercent != 100 ||
		metrics.CPU.UserTimeSeconds != 1.5 ||
		metrics.CPU.SystemTimeSeconds != 0.5 {
		t.Fatalf("CPU metrics = %+v", metrics.CPU)
	}
	if !metrics.CPU.ThrottlingAvailable || metrics.CPU.ThrottledPercent != 50 ||
		metrics.CPU.ThrottledPeriods != 8 || metrics.CPU.ThrottledTimeSeconds != 2.5 {
		t.Fatalf("CPU throttling metrics = %+v", metrics.CPU)
	}
	if metrics.Memory == nil || metrics.Memory.UsageBytes != 90 || metrics.Memory.LimitBytes != 500 {
		t.Fatalf("memory metrics = %+v", metrics.Memory)
	}
	if metrics.Network == nil || metrics.Network.ReceivedBytes != 150 || metrics.Network.SentBytes != 100 {
		t.Fatalf("network metrics = %+v", metrics.Network)
	}
	if metrics.SampledAt == nil || !metrics.SampledAt.Equal(now) {
		t.Fatalf("sample timestamp = %v, want %v", metrics.SampledAt, now)
	}
}
