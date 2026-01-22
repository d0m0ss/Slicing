package slicing

import (
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"
	"slicing/internal/app/entities"
)

func setupRouter(mockUC *MockUseCases) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	logger := slog.Default()
	handlers := New(mockUC, logger)
	handlers.RegisterRoutes(router)
	return router
}

func TestHandlers_GetMaterials(t *testing.T) {
	testCases := map[string]struct {
		initMock func(mockUC *MockUseCases)
		wantCode int
		wantErr  string
		wantData []entities.Material
	}{
		"success": {
			initMock: func(mockUC *MockUseCases) {
				materials := []entities.Material{
					{
						ID:                uuid.MustParse("11111111-1111-1111-1111-111111111111"),
						Name:              "acrylic_12mm",
						SheetLength:       3680,
						SheetWidth:        760,
						Thickness:         12,
						PricePerSheet:     100.0,
						CuttingCostPerMin: 5.0,
						LaborCostPerJob:   0.0,
					},
				}
				mockUC.EXPECT().
					ListMaterials(gomock.Any()).
					Return(materials, nil)
			},
			wantCode: http.StatusOK,
			wantData: []entities.Material{
				{
					ID:                uuid.MustParse("11111111-1111-1111-1111-111111111111"),
					Name:              "acrylic_12mm",
					SheetLength:       3680,
					SheetWidth:        760,
					Thickness:         12,
					PricePerSheet:     100.0,
					CuttingCostPerMin: 5.0,
					LaborCostPerJob:   0.0,
				},
			},
		},
		"usecase_error": {
			initMock: func(mockUC *MockUseCases) {
				mockUC.EXPECT().
					ListMaterials(gomock.Any()).
					Return(nil, errors.New("db error"))
			},
			wantCode: http.StatusInternalServerError,
			wantErr:  "failed to list materials",
		},
	}

	for name, tc := range testCases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUC := NewMockUseCases(ctrl)
			if tc.initMock != nil {
				tc.initMock(mockUC)
			}

			router := setupRouter(mockUC)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/materials", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.wantCode, w.Code, "body: %s", w.Body.String())

			if tc.wantCode == http.StatusOK {
				var body []entities.Material
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
				assert.Equal(t, tc.wantData, body)
			} else {
				var body map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
				errMsg, _ := body["error"].(string)
				assert.Equal(t, tc.wantErr, errMsg)
			}
		})
	}
}

func TestHandlers_CreateJob(t *testing.T) {
	validUUID := "11111111-1111-1111-1111-111111111111"
	validJobID := "22222222-2222-2222-2222-222222222222"

	testCases := map[string]struct {
		body     string
		initMock func(mockUC *MockUseCases)
		wantCode int
		wantErr  string
		wantJobID string
	}{
		"invalid_request_body": {
			body:     `{"invalid": "json"`,
			initMock: nil,
			wantCode: http.StatusBadRequest,
			wantErr:  "invalid request body",
		},
		"missing_material_id": {
			body: `{
				"settings": {"kerf": 3, "allow_rotation": true, "cutting_speed": 500},
				"details": [{"length": 100, "width": 50, "qty": 1}]
			}`,
			initMock: nil,
			wantCode: http.StatusBadRequest,
			wantErr:  "invalid request body",
		},
		"usecase_error": {
			body: `{
				"material_id": "` + validUUID + `",
				"settings": {"kerf": 3, "allow_rotation": true, "cutting_speed": 500},
				"details": [{"length": 100, "width": 50, "qty": 1}]
			}`,
			initMock: func(mockUC *MockUseCases) {
				mockUC.EXPECT().
					CreateJob(gomock.Any(), validUUID, gomock.Any(), gomock.Any()).
					Return("", errors.New("material not found"))
			},
			wantCode: http.StatusBadRequest,
			wantErr:  "material not found",
		},
		"success": {
			body: `{
				"material_id": "` + validUUID + `",
				"settings": {"kerf": 3, "allow_rotation": true, "cutting_speed": 500},
				"details": [{"length": 100, "width": 50, "qty": 1}]
			}`,
			initMock: func(mockUC *MockUseCases) {
				mockUC.EXPECT().
					CreateJob(gomock.Any(), validUUID, gomock.Any(), gomock.Any()).
					Return(validJobID, nil)
			},
			wantCode:  http.StatusOK,
			wantJobID: validJobID,
		},
	}

	for name, tc := range testCases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUC := NewMockUseCases(ctrl)
			if tc.initMock != nil {
				tc.initMock(mockUC)
			}

			router := setupRouter(mockUC)
			var req *http.Request
			if tc.body != "" {
				req = httptest.NewRequest(http.MethodPost, "/api/v1/jobs", bytes.NewBufferString(tc.body))
				req.Header.Set("Content-Type", "application/json")
			} else {
				req = httptest.NewRequest(http.MethodPost, "/api/v1/jobs", nil)
				req.Header.Set("Content-Type", "application/json")
			}
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.wantCode, w.Code, "body: %s", w.Body.String())

			if tc.wantCode == http.StatusOK {
				var body map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
				jobID, _ := body["job_id"].(string)
				assert.Equal(t, tc.wantJobID, jobID)
			} else {
				var body map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
				errMsg, _ := body["error"].(string)
				assert.Equal(t, tc.wantErr, errMsg)
			}
		})
	}
}

func TestHandlers_RunJob(t *testing.T) {
	validJobID := "11111111-1111-1111-1111-111111111111"

	testCases := map[string]struct {
		jobID    string
		initMock func(mockUC *MockUseCases)
		wantCode int
		wantErr  string
	}{
		"usecase_error_invalid_job": {
			jobID: "not-a-uuid",
			initMock: func(mockUC *MockUseCases) {
				mockUC.EXPECT().
					RunJob(gomock.Any(), "not-a-uuid").
					Return(nil, errors.New("invalid UUID format"))
			},
			wantCode: http.StatusBadRequest,
			wantErr:  "invalid UUID format",
		},
		"usecase_error": {
			jobID: validJobID,
			initMock: func(mockUC *MockUseCases) {
				mockUC.EXPECT().
					RunJob(gomock.Any(), validJobID).
					Return(nil, errors.New("job not found"))
			},
			wantCode: http.StatusBadRequest,
			wantErr:  "job not found",
		},
		"success": {
			jobID: validJobID,
			initMock: func(mockUC *MockUseCases) {
				result := &entities.LayoutResult{
					JobID:       uuid.MustParse(validJobID),
					TotalSheets: 1,
				}
				mockUC.EXPECT().
					RunJob(gomock.Any(), validJobID).
					Return(result, nil)
			},
			wantCode: http.StatusOK,
		},
	}

	for name, tc := range testCases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUC := NewMockUseCases(ctrl)
			if tc.initMock != nil {
				tc.initMock(mockUC)
			}

			router := setupRouter(mockUC)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/jobs/"+tc.jobID+"/run", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.wantCode, w.Code, "body: %s", w.Body.String())

			if tc.wantCode == http.StatusOK {
				var body map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
				status, _ := body["status"].(string)
				assert.Equal(t, "done", status)
			} else {
				var body map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
				errMsg, _ := body["error"].(string)
				assert.Equal(t, tc.wantErr, errMsg)
			}
		})
	}
}

func TestHandlers_GetResult(t *testing.T) {
	validJobID := "11111111-1111-1111-1111-111111111111"

	testCases := map[string]struct {
		jobID    string
		initMock func(mockUC *MockUseCases)
		wantCode int
		wantErr  string
	}{
		"not_found": {
			jobID: validJobID,
			initMock: func(mockUC *MockUseCases) {
				mockUC.EXPECT().
					GetResult(gomock.Any(), validJobID).
					Return(nil, sql.ErrNoRows)
			},
			wantCode: http.StatusNotFound,
			wantErr:  "result not found",
		},
		"usecase_error": {
			jobID: validJobID,
			initMock: func(mockUC *MockUseCases) {
				mockUC.EXPECT().
					GetResult(gomock.Any(), validJobID).
					Return(nil, errors.New("db error"))
			},
			wantCode: http.StatusInternalServerError,
			wantErr:  "failed to get result",
		},
		"success": {
			jobID: validJobID,
			initMock: func(mockUC *MockUseCases) {
				result := &entities.LayoutResult{
					JobID:       uuid.MustParse(validJobID),
					TotalSheets: 1,
				}
				mockUC.EXPECT().
					GetResult(gomock.Any(), validJobID).
					Return(result, nil)
			},
			wantCode: http.StatusOK,
		},
	}

	for name, tc := range testCases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUC := NewMockUseCases(ctrl)
			if tc.initMock != nil {
				tc.initMock(mockUC)
			}

			router := setupRouter(mockUC)
			req := httptest.NewRequest(http.MethodGet, "/api/v1/jobs/"+tc.jobID+"/result", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.wantCode, w.Code, "body: %s", w.Body.String())

			if tc.wantCode != http.StatusOK {
				var body map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
				errMsg, _ := body["error"].(string)
				assert.Equal(t, tc.wantErr, errMsg)
			}
		})
	}
}

func TestHandlers_CalculateCost(t *testing.T) {
	validJobID := "11111111-1111-1111-1111-111111111111"

	testCases := map[string]struct {
		jobID    string
		initMock func(mockUC *MockUseCases)
		wantCode int
		wantErr  string
	}{
		"usecase_error": {
			jobID: validJobID,
			initMock: func(mockUC *MockUseCases) {
				mockUC.EXPECT().
					CalculateCost(gomock.Any(), validJobID).
					Return(nil, errors.New("result not found"))
			},
			wantCode: http.StatusBadRequest,
			wantErr:  "result not found",
		},
		"success": {
			jobID: validJobID,
			initMock: func(mockUC *MockUseCases) {
				cost := &entities.CostBreakdown{
					MaterialCost: 100.0,
					CuttingCost:  50.0,
					LaborCost:    0.0,
					MarkupAmount: 45.0,
					Total:        195.0,
				}
				mockUC.EXPECT().
					CalculateCost(gomock.Any(), validJobID).
					Return(cost, nil)
			},
			wantCode: http.StatusOK,
		},
	}

	for name, tc := range testCases {
		tc := tc
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			ctrl := gomock.NewController(t)
			defer ctrl.Finish()

			mockUC := NewMockUseCases(ctrl)
			if tc.initMock != nil {
				tc.initMock(mockUC)
			}

			router := setupRouter(mockUC)
			req := httptest.NewRequest(http.MethodPost, "/api/v1/jobs/"+tc.jobID+"/cost", nil)
			w := httptest.NewRecorder()
			router.ServeHTTP(w, req)

			assert.Equal(t, tc.wantCode, w.Code, "body: %s", w.Body.String())

			if tc.wantCode != http.StatusOK {
				var body map[string]any
				require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
				errMsg, _ := body["error"].(string)
				assert.Equal(t, tc.wantErr, errMsg)
			}
		})
	}
}
