package slicing

import (
	"context"

	"slicing/internal/app/entities"
)

type Repository interface {
	GetMaterialByID(ctx context.Context, id string) (*entities.Material, error)
	ListMaterials(ctx context.Context) ([]entities.Material, error)

	CreateJob(ctx context.Context, materialID string, settings entities.JobSettings, details []entities.CreateDetailDTO) (string, error)
	GetJobWithDetails(ctx context.Context, jobID string) (*entities.Job, []entities.Detail, *entities.Material, error)

	SaveLayout(ctx context.Context, jobID string, sheets []entities.Sheet, placements []entities.Placement) error
	LoadLayout(ctx context.Context, jobID string) ([]entities.Sheet, []entities.Placement, *entities.Material, error)

	UpdateJobStatus(ctx context.Context, jobID string, status entities.JobStatus) error
}
