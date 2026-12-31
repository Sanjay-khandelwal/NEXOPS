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
		BlkioStats: container.BlkioStats{
			IoServiceBytesRecursive: []container.BlkioStatEntry{
				{Op: "Read", Value: 600},
				{Op: "Write", Value: 300},
			},
			IoServicedRecursive: []container.BlkioStatEntry{
				{Op: "Read", Value: 6},
				{Op: "Write", Value: 3},
			},
		},
		Networks: map[string]container.NetworkStats{
			"eth0": {
				RxBytes: 120, TxBytes: 80, RxPackets: 10, TxPackets: 8,
				RxErrors: 1, TxErrors: 2, RxDropped: 3, TxDropped: 4,
			},
			"eth1": {
				RxBytes: 30, TxBytes: 20, RxPackets: 5, TxPackets: 4,
				RxErrors: 2, TxErrors: 1, RxDropped: 1, TxDropped: 2,
			},
		},
	}

	metrics := containerMetricsFromStats(sample)
	networkAvailable := metrics.Network != nil &&
		metrics.Network.Available != nil &&
		*metrics.Network.Available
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
	if metrics.Network == nil ||
		!networkAvailable ||
		metrics.Network.ReceivedBytes != 150 ||
		metrics.Network.SentBytes != 100 ||
		metrics.Network.ReceivedPackets != 15 ||
		metrics.Network.SentPackets != 12 ||
		metrics.Network.ReceivedErrors != 3 ||
		metrics.Network.SentErrors != 3 ||
		metrics.Network.ReceivedDropped != 4 ||
		metrics.Network.SentDropped != 6 ||
		len(metrics.Network.Interfaces) != 2 ||
		metrics.Network.Interfaces[0].Name != "eth0" ||
		metrics.Network.Interfaces[1].Name != "eth1" {
		t.Fatalf("network metrics = %+v", metrics.Network)
	}
	if metrics.DiskIO == nil ||
		!metrics.DiskIO.Available ||
		!metrics.DiskIO.OperationsAvailable ||
		metrics.DiskIO.ReadBytes != 600 ||
		metrics.DiskIO.WriteBytes != 300 ||
		metrics.DiskIO.ReadOperations != 6 ||
		metrics.DiskIO.WriteOperations != 3 {
		t.Fatalf("disk I/O metrics = %+v", metrics.DiskIO)
	}
	if metrics.SampledAt == nil || !metrics.SampledAt.Equal(now) {
		t.Fatalf("sample timestamp = %v, want %v", metrics.SampledAt, now)
	}
}

func TestDiskIOMetricsFromWindowsStats(t *testing.T) {
	metrics := diskIOMetricsFromStats(container.StatsResponse{
		OSType: "windows",
		StorageStats: container.StorageStats{
			ReadSizeBytes:        2048,
			WriteSizeBytes:       1024,
			ReadCountNormalized:  12,
			WriteCountNormalized: 7,
		},
	})
	if !metrics.Available ||
		!metrics.OperationsAvailable ||
		metrics.ReadBytes != 2048 ||
		metrics.WriteBytes != 1024 ||
		metrics.ReadOperations != 12 ||
		metrics.WriteOperations != 7 {
		t.Fatalf("Windows disk I/O metrics = %+v", metrics)
	}
}
