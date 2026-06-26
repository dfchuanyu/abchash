package resource

import (
	"context"
)

// Service handles resource business logic
type Service struct {
	repo *Repository
}

// NewService creates a new resource service
func NewService() *Service {
	return &Service{
		repo: NewRepository(),
	}
}

// GetByID gets a resource by ID
func (s *Service) GetByID(ctx context.Context, id int64) (*Resource, error) {
	return s.repo.FindByID(ctx, id)
}

// List lists resources with filters
func (s *Service) List(ctx context.Context, query ListResourcesQuery) ([]*Resource, int64, error) {
	return s.repo.List(ctx, query)
}

// Allocate allocates a resource to a job
func (s *Service) Allocate(ctx context.Context, resourceID, jobID, userID int64) (*ResourceAllocation, error) {
	return s.repo.Allocate(ctx, resourceID, jobID, userID)
}

// Release releases an allocated resource
func (s *Service) Release(ctx context.Context, allocationID int64) error {
	return s.repo.Release(ctx, allocationID)
}

// GetAvailableByGPUModel gets available resources by GPU model
func (s *Service) GetAvailableByGPUModel(ctx context.Context, gpuModel string) ([]*Resource, error) {
	return s.repo.FindAvailableByGPUModel(ctx, gpuModel)
}

// Create creates a new resource
func (s *Service) Create(ctx context.Context, r *Resource) error {
	return s.repo.Create(ctx, r)
}

// UpdateResource updates a resource
func (s *Service) UpdateResource(ctx context.Context, r *Resource) error {
	return s.repo.Update(ctx, r)
}

// DeleteResource deletes a resource by ID
func (s *Service) DeleteResource(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}
