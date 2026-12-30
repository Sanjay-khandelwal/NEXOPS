package docker

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/moby/moby/api/types/container"
	"github.com/moby/moby/client"
)

type ContainerStats struct {
	CPUPercent  float64 `json:"cpu_percent"`
	CPUCount    int     `json:"cpu_count"`
	MemoryUsage uint64  `json:"memory_usage"`
	MemoryLimit uint64  `json:"memory_limit"`
	NetworkRx   uint64  `json:"network_rx"`
	NetworkTx   uint64  `json:"network_tx"`
}

func (c *Client) ContainerStats(ctx context.Context, id string) (ContainerStats, error) {
	res, err := c.cli.ContainerStats(ctx, id, client.ContainerStatsOptions{
		IncludePreviousSample: true,
	})
	if err != nil {
		return ContainerStats{}, fmt.Errorf("stats for container %q: %w", id, err)
	}
	defer res.Body.Close()

	var s container.StatsResponse
	if err := json.NewDecoder(res.Body).Decode(&s); err != nil {
		return ContainerStats{}, fmt.Errorf("decode stats: %w", err)
	}

	out := ContainerStats{
		MemoryUsage: s.MemoryStats.Usage,
		MemoryLimit: s.MemoryStats.Limit,
		CPUCount:    int(s.CPUStats.OnlineCPUs),
	}
	if out.CPUCount == 0 {
		out.CPUCount = len(s.CPUStats.CPUUsage.PercpuUsage)
	}

	// Remove file cache, as "docker stats" does.
	cache, ok := s.MemoryStats.Stats["inactive_file"] // cgroup v2
	if !ok {
		cache = s.MemoryStats.Stats["total_inactive_file"] // cgroup v1
	}
	if cache < out.MemoryUsage {
		out.MemoryUsage -= cache
	}

	cpu := float64(s.CPUStats.CPUUsage.TotalUsage) - float64(s.PreCPUStats.CPUUsage.TotalUsage)
	system := float64(s.CPUStats.SystemUsage) - float64(s.PreCPUStats.SystemUsage)
	if cpu > 0 && system > 0 {
		out.CPUPercent = cpu / system * float64(out.CPUCount) * 100
	}

	for _, n := range s.Networks {
		out.NetworkRx += n.RxBytes
		out.NetworkTx += n.TxBytes
	}

	return out, nil
}
