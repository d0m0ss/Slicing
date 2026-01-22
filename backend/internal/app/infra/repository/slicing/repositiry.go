package slicing

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/google/uuid"

	"slicing/internal/app/entities"
	baserepo "slicing/internal/app/infra/repository"
	usecase "slicing/internal/app/usecases/slicing"
)

type Repository struct {
	BaseRepository *baserepo.BaseRepository
}

func New() usecase.Repository {
	baseRepo, err := baserepo.NewBaseRepository()
	if err != nil {
		panic(fmt.Errorf("error initializing base repository: %w", err))
	}
	return &Repository{BaseRepository: baseRepo}
}

func (r *Repository) GetMaterialByID(ctx context.Context, id string) (*entities.Material, error) {
	var m entities.Material
	err := r.BaseRepository.DB.GetContext(ctx, &m, GetMaterialByID, id)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

func (r *Repository) ListMaterials(ctx context.Context) ([]entities.Material, error) {
	var ms []entities.Material
	err := r.BaseRepository.DB.SelectContext(ctx, &ms, ListMaterials)
	return ms, err
}

func (r *Repository) CreateJob(ctx context.Context, materialID string, settings entities.JobSettings, details []entities.CreateDetailDTO) (string, error) {
	tx, err := r.BaseRepository.DB.BeginTxx(ctx, nil)
	if err != nil {
		return "", err
	}
	defer tx.Rollback()

	settingsJSON, err := json.Marshal(settings)
	if err != nil {
		return "", err
	}

	var jobID uuid.UUID
	err = tx.QueryRowContext(ctx, CreateJob, materialID, settingsJSON).Scan(&jobID)
	if err != nil {
		return "", err
	}

	for _, d := range details {
		if d.Length <= 0 || d.Width <= 0 || d.Qty <= 0 {
			return "", fmt.Errorf("invalid detail dimensions or qty")
		}

		_, err = tx.ExecContext(ctx, CreateDetails, jobID, d.Length, d.Width, d.Qty)
		if err != nil {
			return "", err
		}
	}

	if err := tx.Commit(); err != nil {
		return "", err
	}
	return jobID.String(), nil
}

func (r *Repository) GetJobWithDetails(ctx context.Context, jobID string) (*entities.Job, []entities.Detail, *entities.Material, error) {
	var job entities.Job
	err := r.BaseRepository.DB.GetContext(ctx, &job, GetJob, jobID)
	if err != nil {
		return nil, nil, nil, err
	}

	var details []entities.Detail
	err = r.BaseRepository.DB.SelectContext(ctx, &details, GetDetails, jobID)
	if err != nil {
		return nil, nil, nil, err
	}

	material, err := r.GetMaterialByID(ctx, job.MaterialID.String())
	if err != nil {
		return nil, nil, nil, err
	}

	return &job, details, material, nil
}

func (r *Repository) SaveLayout(ctx context.Context, jobID string, sheets []entities.Sheet, placements []entities.Placement) error {
	tx, err := r.BaseRepository.DB.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	jobUUID, err := uuid.Parse(jobID)
	if err != nil {
		return err
	}

	if _, err := tx.ExecContext(ctx, ClearPlacements, jobUUID); err != nil {
		return fmt.Errorf("clear placements: %w", err)
	}
	if _, err := tx.ExecContext(ctx, ClearSheets, jobUUID); err != nil {
		return fmt.Errorf("clear sheets: %w", err)
	}

	for i, s := range sheets {
		if s.ID == uuid.Nil {
			s.ID = uuid.New()
		}
		s.JobID = jobUUID
		s.SheetIndex = i
		_, err = tx.ExecContext(ctx, InsertSheet, s.ID, s.JobID, s.SheetIndex, s.SheetLength, s.SheetWidth, s.UsedArea, s.WasteArea)
		if err != nil {
			return err
		}
		sheets[i] = s
	}

	for i, p := range placements {
		if p.ID == uuid.Nil {
			p.ID = uuid.New()
		}
		p.JobID = jobUUID
		p.PlacementIndex = i
		_, err = tx.ExecContext(ctx, InsertPlacement, p.ID, p.JobID, p.SheetID, p.PlacementIndex, p.DetailID, p.QtyPlaced, p.X, p.Y, p.W, p.H, p.Rotation)
		if err != nil {
			return err
		}
		placements[i] = p
	}

	return tx.Commit()
}

func (r *Repository) LoadLayout(ctx context.Context, jobID string) ([]entities.Sheet, []entities.Placement, *entities.Material, error) {
	var sheets []entities.Sheet
	err := r.BaseRepository.DB.SelectContext(ctx, &sheets, LoadSheets, jobID)
	if err != nil {
		return nil, nil, nil, err
	}

	var placements []entities.Placement
	err = r.BaseRepository.DB.SelectContext(ctx, &placements, LoadPlacements, jobID)
	if err != nil {
		return nil, nil, nil, err
	}

	var material entities.Material
	err = r.BaseRepository.DB.GetContext(ctx, &material, LoadMaterialForJob, jobID)
	if err != nil {
		return nil, nil, nil, err
	}

	return sheets, placements, &material, nil
}

func (r *Repository) UpdateJobStatus(ctx context.Context, jobID string, status entities.JobStatus) error {
	_, err := r.BaseRepository.DB.ExecContext(ctx, UpdateJobStatusQuery, status, jobID)
	return err
}
