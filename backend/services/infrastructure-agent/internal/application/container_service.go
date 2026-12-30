package application

import (
	"context"

	"github.com/Sanjay-khandelwal/NEXOPS/backend/services/infrastructure-agent/internal/domain"
)

type ContainerDiscoverer interface {
	DiscoverContainers(ctx context.Context, all bool) ([]domain.Container, error)
}

type ContainerService struct {
	discoverer ContainerDiscoverer
}

func NewContainerService(discoverer ContainerDiscoverer) *ContainerService {
	return &ContainerService{discoverer: discoverer}
}

func (s *ContainerService) ListContainers(ctx context.Context, all bool) ([]domain.Container, error) {
	containers, err := s.discoverer.DiscoverContainers(ctx, all)
	if err != nil {
		return nil, err
	}
	if containers == nil {
		return []domain.Container{}, nil
	}
	return containers, nil
}
