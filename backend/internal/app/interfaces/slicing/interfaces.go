package slicing

import (
	"context"

	"slicing/internal/app/entities"
)

type UseCases interface {
	CreateJob(ctx context.Context, materialID string, settings entities.JobSettings, details []entities.CreateDetailDTO) (string, error)
	RunJob(ctx context.Context, jobID string) (*entities.LayoutResult, error)
	GetResult(ctx context.Context, jobID string) (*entities.LayoutResult, error)
	CalculateCost(ctx context.Context, jobID string) (*entities.CostBreakdown, error)
	ListMaterials(ctx context.Context) ([]entities.Material, error)
}
