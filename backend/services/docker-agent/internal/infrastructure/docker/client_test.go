package docker

import (
	"testing"

	"github.com/moby/moby/api/types/container"
)

func TestConfiguredCPULimit(t *testing.T) {
	tests := []struct {
		name      string
		resources container.Resources
		want      float64
		wantLimit bool
		wantErr   bool
	}{
		{
			name:      "nano cpus",
			resources: container.Resources{NanoCPUs: 1_500_000_000},
			want:      1.5,
			wantLimit: true,
		},
		{
			name:      "quota and period",
			resources: container.Resources{CPUQuota: 150_000, CPUPeriod: 100_000},
			want:      1.5,
			wantLimit: true,
		},
		{
			name:      "cpuset range and individual cpu",
			resources: container.Resources{CpusetCpus: "0-2,5"},
			want:      4,
			wantLimit: true,
		},
		{
			name: "effective limit combines quota and cpuset",
			resources: container.Resources{
				CPUQuota:   150_000,
				CPUPeriod:  100_000,
				CpusetCpus: "0-1",
			},
			want:      1.5,
			wantLimit: true,
		},
		{
			name:      "unlimited",
			resources: container.Resources{},
		},
		{
			name:      "quota without period",
			resources: container.Resources{CPUQuota: 100_000},
			wantErr:   true,
		},
		{
			name:      "invalid cpuset",
			resources: container.Resources{CpusetCpus: "2-1"},
			wantErr:   true,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := configuredCPULimit(&container.HostConfig{Resources: test.resources})
			if (err != nil) != test.wantErr {
				t.Fatalf("configuredCPULimit() error = %v, wantErr %v", err, test.wantErr)
			}
			if test.wantErr {
				return
			}
			if (got != nil) != test.wantLimit {
				t.Fatalf("configuredCPULimit() = %v, wantLimit %v", got, test.wantLimit)
			}
			if got != nil && *got != test.want {
				t.Fatalf("configuredCPULimit() = %v, want %v", *got, test.want)
			}
		})
	}
}
