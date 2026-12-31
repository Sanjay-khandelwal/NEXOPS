package domain

import "time"

type ContainerPort struct {
	IP          string `json:"ip,omitempty"`
	PrivatePort uint16 `json:"private_port"`
	PublicPort  uint16 `json:"public_port,omitempty"`
	Protocol    string `json:"protocol"`
}

type Container struct {
	ID           string            `json:"id"`
	Name         string            `json:"name"`
	Image        string            `json:"image"`
	State        string            `json:"state"`
	Status       string            `json:"status"`
	HealthStatus string            `json:"health_status,omitempty"`
	Ports        []ContainerPort   `json:"ports,omitempty"`
	StartedAt    string            `json:"started_at,omitempty"`
	RestartCount *int              `json:"restart_count,omitempty"`
	Metrics      *ContainerMetrics `json:"metrics,omitempty"`
}

type ContainerEvent struct {
	Action        string    `json:"action"`
	ContainerID   string    `json:"container_id"`
	ContainerName string    `json:"container_name,omitempty"`
	OccurredAt    time.Time `json:"occurred_at"`
}

type ContainerCommand struct {
	ID          string `json:"id"`
	ContainerID string `json:"container_id"`
	Action      string `json:"action"`
	Tail        int    `json:"tail,omitempty"`
}

type ContainerCommandResult struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Output  string `json:"output,omitempty"`
}

type ContainerMetrics struct {
	SampledAt *time.Time      `json:"sampled_at,omitempty"`
	CPU       *CPUMetrics     `json:"cpu,omitempty"`
	Memory    *MemoryMetrics  `json:"memory,omitempty"`
	Network   *NetworkMetrics `json:"network,omitempty"`
	DiskIO    *DiskIOMetrics  `json:"disk_io,omitempty"`
}

type CPUMetrics struct {
	Sampled              bool     `json:"sampled"`
	UtilizationPercent   float64  `json:"utilization_percent,omitempty"`
	OnlineCores          int      `json:"online_cores,omitempty"`
	UserTimeSeconds      float64  `json:"user_time_seconds,omitempty"`
	SystemTimeSeconds    float64  `json:"system_time_seconds,omitempty"`
	LimitAvailable       bool     `json:"limit_available,omitempty"`
	LimitCores           *float64 `json:"limit_cores,omitempty"`
	ThrottlingAvailable  bool     `json:"throttling_available,omitempty"`
	Periods              uint64   `json:"periods,omitempty"`
	ThrottledPeriods     uint64   `json:"throttled_periods,omitempty"`
	ThrottledTimeSeconds float64  `json:"throttled_time_seconds,omitempty"`
	ThrottledPercent     float64  `json:"throttled_percent,omitempty"`
}

type MemoryMetrics struct {
	UsageBytes uint64 `json:"usage_bytes"`
	LimitBytes uint64 `json:"limit_bytes"`
}

type NetworkMetrics struct {
	Available        bool                          `json:"available"`
	ReceivedBytes    uint64                        `json:"received_bytes"`
	SentBytes        uint64                        `json:"sent_bytes"`
	ReceivedPackets  uint64                        `json:"received_packets"`
	SentPackets      uint64                        `json:"sent_packets"`
	ReceivedErrors   uint64                        `json:"received_errors"`
	SentErrors       uint64                        `json:"sent_errors"`
	ReceivedDropped  uint64                        `json:"received_dropped"`
	SentDropped      uint64                        `json:"sent_dropped"`
	Interfaces       []NetworkInterfaceMetrics    `json:"interfaces,omitempty"`
}

type NetworkInterfaceMetrics struct {
	Name            string `json:"name"`
	ReceivedBytes   uint64 `json:"received_bytes"`
	SentBytes       uint64 `json:"sent_bytes"`
	ReceivedPackets uint64 `json:"received_packets"`
	SentPackets     uint64 `json:"sent_packets"`
	ReceivedErrors  uint64 `json:"received_errors"`
	SentErrors      uint64 `json:"sent_errors"`
	ReceivedDropped uint64 `json:"received_dropped"`
	SentDropped     uint64 `json:"sent_dropped"`
}

type DiskIOMetrics struct {
	Available       bool   `json:"available"`
	OperationsAvailable bool `json:"operations_available"`
	ReadBytes       uint64 `json:"read_bytes"`
	WriteBytes      uint64 `json:"write_bytes"`
	ReadOperations  uint64 `json:"read_operations"`
	WriteOperations uint64 `json:"write_operations"`
}
