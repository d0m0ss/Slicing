package slicing

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"slicing/internal/app/entities"
)

func TestUseCases_CreateJob(t *testing.T) {
	validMaterialID := "11111111-1111-1111-1111-111111111111"
	validJobID := "22222222-2222-2222-2222-222222222222"

	testCases := map[string]struct {
		materialID string
		settings   entities.JobSettings
		details    []entities.CreateDetailDTO
		initMock   func(mockRepo *MockRepository)
		wantJobID  string
		wantErr    string
	}{
		"empty_material_id": {
			materialID: "",
			settings: entities.JobSettings{
				Kerf:          3,
				AllowRotation: true,
				CuttingSpeed:  500,
			},
			details: []entities.CreateDetailDTO{
				{Length: 100, Width: 50, Qty: 1},
			},
			initMock: nil,
			wantErr:  "material_id is required",
		},
		"empty_details": {
			materialID: validMaterialID,
			settings: entities.JobSettings{
				Kerf:          3,
				AllowRotation: true,
				CuttingSpeed:  500,
			},
			details:  []entities.CreateDetailDTO{},
			initMock: nil,
			wantErr:  "details are required",
		},
		"default_cutting_speed": {
			materialID: validMaterialID,
			settings: entities.JobSettings{
				Kerf:          3,
				AllowRotation: true,
				CuttingSpeed:  0, // should default to 1000
			},
			details: []entities.CreateDetailDTO{
				{Length: 100, Width: 50, Qty: 1},
			},
			initMock: func(mockRepo *MockRepository) {
				settings := entities.JobSettings{
					Kerf:          3,
					AllowRotation: true,
					CuttingSpeed:  1000, // default applied
				}
				mockRepo.EXPECT().
					CreateJob(gomock.Any(), validMaterialID, settings, gomock.Any()).
					Return(validJobID, nil)
			},
			wantJobID: validJobID,
		},
		"repository_error": {
			materialID: validMaterialID,
			settings: entities.JobSettings{
				Kerf:          3,
				AllowRotation: true,
				CuttingSpeed:  500,
			},
			details: []entities.CreateDetailDTO{
				{Length: 100, Width: 50, Qty: 1},
			},
			initMock: func(mockRepo *MockRepository) {
				mockRepo.EXPECT().
					CreateJob(gomock.Any(), validMaterialID, gomock.Any(), gomock.Any()).
					Return("", errors.New("db error"))
			},
			wantErr: "db error",
		},
		"success": {
			materialID: validMaterialID,
			settings: entities.JobSettings{
				Kerf:          3,
				AllowRotation: true,
				CuttingSpeed:  500,
			},
			details: []entities.CreateDetailDTO{
				{Length: 100, Width: 50, Qty: 1},
			},
			initMock: func(mockRepo *MockRepository) {
				mockRepo.EXPECT().
					CreateJob(gomock.Any(), validMaterialID, gomock.Any(), gomock.Any()).
					Return(validJobID, nil)
			},
			wantJobID: validJobID,
		},
	}

	for name, tc := range testCases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := NewMockRepository(ctrl)
			if tc.initMock != nil {
				tc.initMock(mockRepo)
			}

			uc := New(mockRepo)
			jobID, err := uc.CreateJob(context.Background(), tc.materialID, tc.settings, tc.details)

			if tc.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
			} else {
				require.NoError(t, err)
				assert.Equal(t, tc.wantJobID, jobID)
			}
		})
	}
}

func TestUseCases_RunJob(t *testing.T) {
	validJobID := "11111111-1111-1111-1111-111111111111"
	validMaterialID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	testCases := map[string]struct {
		jobID    string
		initMock func(mockRepo *MockRepository)
		wantErr  string
	}{
		"job_not_found": {
			jobID: validJobID,
			initMock: func(mockRepo *MockRepository) {
				mockRepo.EXPECT().
					GetJobWithDetails(gomock.Any(), validJobID).
					Return(nil, nil, nil, errors.New("job not found"))
			},
			wantErr: "job not found",
		},
		"job_already_done": {
			jobID: validJobID,
			initMock: func(mockRepo *MockRepository) {
				job := &entities.Job{
					ID:         uuid.MustParse(validJobID),
					MaterialID: validMaterialID,
					Status:     entities.JobStatusDone,
				}
				stepHeight := 700 // quartz_b_20mm step
				material := &entities.Material{
					ID:          validMaterialID,
					Name:        "test_material",
					SheetLength: 3000,
					SheetWidth:  1400,
					Thickness:   20,
					StepHeight:  &stepHeight,
				}
				mockRepo.EXPECT().
					GetJobWithDetails(gomock.Any(), validJobID).
					Return(job, []entities.Detail{}, material, nil)
				mockRepo.EXPECT().
					LoadLayout(gomock.Any(), validJobID).
					Return([]entities.Sheet{}, []entities.Placement{}, material, nil)
			},
			wantErr: "",
		},
		"update_status_error": {
			jobID: validJobID,
			initMock: func(mockRepo *MockRepository) {
				job := &entities.Job{
					ID:         uuid.MustParse(validJobID),
					MaterialID: validMaterialID,
					Status:     entities.JobStatusCreated,
				}
				stepHeight := 700 // quartz_b_20mm step
				material := &entities.Material{
					ID:          validMaterialID,
					Name:        "test_material",
					SheetLength: 3000,
					SheetWidth:  1400,
					Thickness:   20,
					StepHeight:  &stepHeight,
				}
				mockRepo.EXPECT().
					GetJobWithDetails(gomock.Any(), validJobID).
					Return(job, []entities.Detail{}, material, nil)
				mockRepo.EXPECT().
					UpdateJobStatus(gomock.Any(), validJobID, entities.JobStatusRunning).
					Return(errors.New("db error"))
			},
			wantErr: "db error",
		},
		"packing_error": {
			jobID: validJobID,
			initMock: func(mockRepo *MockRepository) {
				job := &entities.Job{
					ID:         uuid.MustParse(validJobID),
					MaterialID: validMaterialID,
					Status:     entities.JobStatusCreated,
					Settings: entities.JobSettings{
						Kerf:          3,
						AllowRotation: true,
						CuttingSpeed:  500,
					},
				}
				details := []entities.Detail{
					{
						ID:     uuid.New(),
						JobID:  uuid.MustParse(validJobID),
						Length: 5000, // too large for sheet
						Width:  5000,
						Qty:    1,
					},
				}
				stepHeight := 700 // quartz_b_20mm step
				material := &entities.Material{
					ID:          validMaterialID,
					Name:        "test_material",
					SheetLength: 3000,
					SheetWidth:  1400,
					Thickness:   20,
					StepHeight:  &stepHeight,
				}
				mockRepo.EXPECT().
					GetJobWithDetails(gomock.Any(), validJobID).
					Return(job, details, material, nil)
				mockRepo.EXPECT().
					UpdateJobStatus(gomock.Any(), validJobID, entities.JobStatusRunning).
					Return(nil)
				mockRepo.EXPECT().
					UpdateJobStatus(gomock.Any(), validJobID, entities.JobStatusFailed).
					Return(nil)
			},
			wantErr: "detail exceeds sheet size",
		},
		"success": {
			jobID: validJobID,
			initMock: func(mockRepo *MockRepository) {
				job := &entities.Job{
					ID:         uuid.MustParse(validJobID),
					MaterialID: validMaterialID,
					Status:     entities.JobStatusCreated,
					Settings: entities.JobSettings{
						Kerf:          3,
						AllowRotation: true,
						CuttingSpeed:  500,
					},
				}
				details := []entities.Detail{
					{
						ID:     uuid.New(),
						JobID:  uuid.MustParse(validJobID),
						Length: 1000,
						Width:  500,
						Qty:    1,
					},
				}
				stepHeight := 700 // quartz_b_20mm step
				material := &entities.Material{
					ID:          validMaterialID,
					Name:        "test_material",
					SheetLength: 3000,
					SheetWidth:  1400,
					Thickness:   20,
					StepHeight:  &stepHeight,
				}
				mockRepo.EXPECT().
					GetJobWithDetails(gomock.Any(), validJobID).
					Return(job, details, material, nil)
				mockRepo.EXPECT().
					UpdateJobStatus(gomock.Any(), validJobID, entities.JobStatusRunning).
					Return(nil)
				mockRepo.EXPECT().
					SaveLayout(gomock.Any(), validJobID, gomock.Any(), gomock.Any()).
					Return(nil)
				mockRepo.EXPECT().
					UpdateJobStatus(gomock.Any(), validJobID, entities.JobStatusDone).
					Return(nil)
			},
			wantErr: "",
		},
	}

	for name, tc := range testCases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := NewMockRepository(ctrl)
			if tc.initMock != nil {
				tc.initMock(mockRepo)
			}

			uc := New(mockRepo)
			result, err := uc.RunJob(context.Background(), tc.jobID)

			if tc.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, result)
			}
		})
	}
}

func TestUseCases_GetResult(t *testing.T) {
	validJobID := "11111111-1111-1111-1111-111111111111"
	validMaterialID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	testCases := map[string]struct {
		jobID    string
		initMock func(mockRepo *MockRepository)
		wantErr  string
	}{
		"not_found": {
			jobID: validJobID,
			initMock: func(mockRepo *MockRepository) {
				mockRepo.EXPECT().
					LoadLayout(gomock.Any(), validJobID).
					Return(nil, nil, nil, sql.ErrNoRows)
			},
			wantErr: "no rows",
		},
		"repository_error": {
			jobID: validJobID,
			initMock: func(mockRepo *MockRepository) {
				mockRepo.EXPECT().
					LoadLayout(gomock.Any(), validJobID).
					Return(nil, nil, nil, errors.New("db error"))
			},
			wantErr: "db error",
		},
		"success": {
			jobID: validJobID,
			initMock: func(mockRepo *MockRepository) {
				stepHeight := 700 // quartz_b_20mm step
				material := &entities.Material{
					ID:          validMaterialID,
					Name:        "test_material",
					SheetLength: 3000,
					SheetWidth:  1400,
					Thickness:   20,
					StepHeight:  &stepHeight,
				}
				sheets := []entities.Sheet{
					{
						ID:          uuid.New(),
						JobID:       uuid.MustParse(validJobID),
						SheetIndex:  0,
						SheetLength: 3000,
						SheetWidth:  1400,
						UsedArea:    1000000,
						WasteArea:   3200000,
					},
				}
				placements := []entities.Placement{
					{
						ID:             uuid.New(),
						JobID:          uuid.MustParse(validJobID),
						SheetID:        sheets[0].ID,
						PlacementIndex: 0,
						X:              0,
						Y:              0,
						W:              1000,
						H:              1000,
						QtyPlaced:      1,
					},
				}
				mockRepo.EXPECT().
					LoadLayout(gomock.Any(), validJobID).
					Return(sheets, placements, material, nil)
			},
			wantErr: "",
		},
	}

	for name, tc := range testCases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := NewMockRepository(ctrl)
			if tc.initMock != nil {
				tc.initMock(mockRepo)
			}

			uc := New(mockRepo)
			result, err := uc.GetResult(context.Background(), tc.jobID)

			if tc.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
				assert.Nil(t, result)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, result)
			}
		})
	}
}

func TestUseCases_CalculateCost(t *testing.T) {
	validJobID := "11111111-1111-1111-1111-111111111111"
	validMaterialID := uuid.MustParse("22222222-2222-2222-2222-222222222222")

	testCases := map[string]struct {
		jobID    string
		initMock func(mockRepo *MockRepository)
		wantErr  string
		wantCost float64
	}{
		"not_found": {
			jobID: validJobID,
			initMock: func(mockRepo *MockRepository) {
				mockRepo.EXPECT().
					LoadLayout(gomock.Any(), validJobID).
					Return(nil, nil, nil, sql.ErrNoRows)
			},
			wantErr: "no rows",
		},
		"repository_error": {
			jobID: validJobID,
			initMock: func(mockRepo *MockRepository) {
				mockRepo.EXPECT().
					LoadLayout(gomock.Any(), validJobID).
					Return(nil, nil, nil, errors.New("db error"))
			},
			wantErr: "db error",
		},
		"success": {
			jobID: validJobID,
			initMock: func(mockRepo *MockRepository) {
				material := &entities.Material{
					ID:                validMaterialID,
					Name:              "test_material",
					SheetLength:       3000,
					SheetWidth:        1400,
					Thickness:         20,
					PricePerSheet:     100.0,
					CuttingCostPerMin: 5.0,
					LaborCostPerJob:   10.0,
				}
				sheets := []entities.Sheet{
					{
						ID:          uuid.New(),
						JobID:       uuid.MustParse(validJobID),
						SheetIndex:  0,
						SheetLength: 3000,
						SheetWidth:  1400,
						UsedArea:    1000000,
						WasteArea:   3200000,
					},
				}
				mockRepo.EXPECT().
					LoadLayout(gomock.Any(), validJobID).
					Return(sheets, []entities.Placement{}, material, nil)
			},
			wantErr: "",
			// Material: 1 * 100 = 100
			// Cutting: perimeter = 2*(3000+1400) = 8800mm, time = 8800/1000 = 8.8min, cost = 8.8*5 = 44
			// Labor: 10
			// Subtotal: 100 + 44 + 10 = 154
			// Markup: 154 * 0.3 = 46.2
			// Total: round(154 * 1.3) = round(200.2) = 200
			wantCost: 200.0,
		},
	}

	for name, tc := range testCases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := NewMockRepository(ctrl)
			if tc.initMock != nil {
				tc.initMock(mockRepo)
			}

			uc := New(mockRepo)
			cost, err := uc.CalculateCost(context.Background(), tc.jobID)

			if tc.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
				assert.Nil(t, cost)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, cost)
				assert.Equal(t, tc.wantCost, cost.Total)
			}
		})
	}
}

func TestUseCases_ListMaterials(t *testing.T) {
	testCases := map[string]struct {
		initMock func(mockRepo *MockRepository)
		wantErr  string
		wantLen  int
	}{
		"repository_error": {
			initMock: func(mockRepo *MockRepository) {
				mockRepo.EXPECT().
					ListMaterials(gomock.Any()).
					Return(nil, errors.New("db error"))
			},
			wantErr: "db error",
		},
		"success": {
			initMock: func(mockRepo *MockRepository) {
				materials := []entities.Material{
					{
						ID:                uuid.New(),
						Name:              "acrylic_12mm",
						SheetLength:       3680,
						SheetWidth:        760,
						Thickness:         12,
						PricePerSheet:     100.0,
						CuttingCostPerMin: 5.0,
						LaborCostPerJob:   0.0,
					},
					{
						ID:                uuid.New(),
						Name:              "quartz_a_20mm",
						SheetLength:       3200,
						SheetWidth:        1600,
						Thickness:         20,
						StepHeight:        func() *int { h := 800; return &h }(),
						PricePerSheet:     150.0,
						CuttingCostPerMin: 5.0,
						LaborCostPerJob:   0.0,
					},
				}
				mockRepo.EXPECT().
					ListMaterials(gomock.Any()).
					Return(materials, nil)
			},
			wantErr: "",
			wantLen: 2,
		},
	}

	for name, tc := range testCases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockRepo := NewMockRepository(ctrl)
			if tc.initMock != nil {
				tc.initMock(mockRepo)
			}

			uc := New(mockRepo)
			materials, err := uc.ListMaterials(context.Background())

			if tc.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
				assert.Nil(t, materials)
			} else {
				require.NoError(t, err)
				assert.NotNil(t, materials)
				assert.Equal(t, tc.wantLen, len(materials))
			}
		})
	}
}
