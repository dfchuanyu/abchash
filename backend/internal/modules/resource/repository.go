package resource

import (
	"context"
	"time"

	"cloud-platform/backend/internal/shared/db"
	"xorm.io/xorm"
)

// Repository handles resource data access
type Repository struct{}

// NewRepository creates a new resource repository
func NewRepository() *Repository {
	return &Repository{}
}

// Create creates a new resource
func (r *Repository) Create(ctx context.Context, resource *Resource) error {
	_, err := db.Engine().Insert(resource)
	return err
}

// FindByID finds a resource by ID
func (r *Repository) FindByID(ctx context.Context, id int64) (*Resource, error) {
	resource := &Resource{}
	has, err := db.Engine().ID(id).Get(resource)
	if err != nil {
		return nil, err
	}
	if !has {
		return nil, nil
	}
	return resource, nil
}

// Update updates a resource
func (r *Repository) Update(ctx context.Context, resource *Resource) error {
	_, err := db.Engine().ID(resource.ID).Update(resource)
	return err
}

// Delete deletes a resource
func (r *Repository) Delete(ctx context.Context, id int64) error {
	_, err := db.Engine().ID(id).Delete(&Resource{})
	return err
}

// List lists resources with filters
func (r *Repository) List(ctx context.Context, query ListResourcesQuery) ([]*Resource, int64, error) {
	resources := make([]*Resource, 0)
	session := db.Engine().NewSession()
	defer session.Close()

	if query.GPUModel != "" {
		session = session.Where("gpu_model = ?", query.GPUModel)
	}
	if query.Region != "" {
		session = session.Where("region = ?", query.Region)
	}
	if query.Status != "" {
		session = session.Where("status = ?", query.Status)
	}

	total, err := session.
		Limit(query.PageSize, (query.Page-1)*query.PageSize).
		FindAndCount(&resources)
	if err != nil {
		return nil, 0, err
	}

	return resources, total, nil
}

// FindAvailableByGPUModel finds available resources by GPU model
func (r *Repository) FindAvailableByGPUModel(ctx context.Context, gpuModel string) ([]*Resource, error) {
	resources := make([]*Resource, 0)
	err := db.Engine().
		Where("gpu_model = ?", gpuModel).
		Where("status = ?", ResourceStatusAvailable).
		Find(&resources)
	return resources, err
}

// Allocate allocates a resource
func (r *Repository) Allocate(ctx context.Context, resourceID, jobID, userID int64) (*ResourceAllocation, error) {
	allocation := &ResourceAllocation{
		ResourceID:  resourceID,
		JobID:       jobID,
		UserID:      userID,
		AllocatedAt: time.Now(),
		Status:      "active",
	}

	return allocation, db.Transaction(func(session *xorm.Session) error {
		// Update resource status
		_, err := session.Exec("UPDATE resources SET status = ? WHERE id = ?", ResourceStatusAllocated, resourceID)
		if err != nil {
			return err
		}

		// Create allocation record
		_, err = session.Insert(allocation)
		return err
	})
}

// Release releases an allocated resource
func (r *Repository) Release(ctx context.Context, allocationID int64) error {
	return db.Transaction(func(session *xorm.Session) error {
		allocation := &ResourceAllocation{}
		has, err := session.ID(allocationID).Get(allocation)
		if err != nil || !has {
			return err
		}

		now := time.Now()
		allocation.ReleasedAt = &now
		allocation.Status = "released"

		// Update allocation
		_, err = session.ID(allocationID).Update(allocation)
		if err != nil {
			return err
		}

		// Update resource status
		_, err = session.Exec("UPDATE resources SET status = ? WHERE id = ?", ResourceStatusAvailable, allocation.ResourceID)
		return err
	})
}
