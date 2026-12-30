package domain

type ContainerPort struct {
	IP          string `json:"ip,omitempty"`
	PrivatePort uint16 `json:"private_port"`
	PublicPort  uint16 `json:"public_port,omitempty"`
	Protocol    string `json:"protocol"`
}

type Container struct {
	ID               string          `json:"id"`
	Name             string          `json:"name"`
	Image            string          `json:"image"`
	State            string          `json:"state"`
	Status           string          `json:"status"`
	Ports            []ContainerPort `json:"ports,omitempty"`
	StartedAt        string          `json:"started_at,omitempty"`
	RestartCount     *int            `json:"restart_count,omitempty"`
	MetricsAvailable bool            `json:"metrics_available,omitempty"`
	CPUPercent       float64         `json:"cpu_percent,omitempty"`
	CPUCount         int             `json:"cpu_count,omitempty"`
	MemoryUsage      uint64          `json:"memory_usage,omitempty"`
	MemoryLimit      uint64          `json:"memory_limit,omitempty"`
	NetworkRx        uint64          `json:"network_rx,omitempty"`
	NetworkTx        uint64          `json:"network_tx,omitempty"`
}
