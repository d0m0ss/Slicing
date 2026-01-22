package slicing

import (
	"database/sql"
	"net/http"

	"log/slog"

	"github.com/gin-gonic/gin"
	"slicing/internal/app/entities"
)

type Handlers struct {
	slicingUseCase UseCases
	logger         *slog.Logger
}

func New(uc UseCases, logger *slog.Logger) *Handlers {
	if logger == nil {
		logger = slog.Default()
	}
	return &Handlers{slicingUseCase: uc, logger: logger}
}

// RegisterRoutes registers slicing routes on router group.
func (h *Handlers) RegisterRoutes(r *gin.Engine) {
	api := r.Group("/api/v1")
	{
		api.GET("/materials", h.GetMaterials)
		api.POST("/jobs", h.CreateJob)
		api.POST("/jobs/:id/run", h.RunJob)
		api.GET("/jobs/:id/result", h.GetResult)
		api.POST("/jobs/:id/cost", h.CalculateCost)
	}
}

type createJobRequest struct {
	MaterialID string                     `json:"material_id" binding:"required"`
	Settings   jobSettingsBody            `json:"settings" binding:"required"`
	Details    []entities.CreateDetailDTO `json:"details" binding:"required"`
}

type jobSettingsBody struct {
	Kerf          float64 `json:"kerf" binding:"required"`
	AllowRotation bool    `json:"allow_rotation"`
	CuttingSpeed  float64 `json:"cutting_speed" binding:"gte=0"`
}

// GetMaterials @Summary Список материалов
// @Description Получить список всех доступных материалов
// @Tags materials
// @Accept json
// @Produce json
// @Success 200 {array} entities.Material
// @Failure 500 {object} map[string]string
// @Router /materials [get]
func (h *Handlers) GetMaterials(c *gin.Context) {
	list, err := h.slicingUseCase.ListMaterials(c.Request.Context())
	if err != nil {
		h.logger.Error("failed to list materials", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to list materials"})
		return
	}
	c.JSON(http.StatusOK, list)
}

// CreateJob @Summary Создать задачу
// @Description Создать новую задачу на раскрой
// @Tags jobs
// @Accept json
// @Produce json
// @Param request body createJobRequest true "Данные задачи"
// @Success 200 {object} map[string]string "job_id"
// @Failure 400 {object} map[string]string
// @Router /jobs [post]
func (h *Handlers) CreateJob(c *gin.Context) {
	var req createJobRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	settings := entities.JobSettings{
		Kerf:          req.Settings.Kerf,
		AllowRotation: req.Settings.AllowRotation,
		CuttingSpeed:  req.Settings.CuttingSpeed,
	}

	jobID, err := h.slicingUseCase.CreateJob(c.Request.Context(), req.MaterialID, settings, req.Details)
	if err != nil {
		h.logger.Error("failed to create job", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"job_id": jobID})
}

// RunJob @Summary Запустить расчет
// @Description Запустить расчет раскроя для задачи
// @Tags jobs
// @Accept json
// @Produce json
// @Param id path string true "ID задачи"
// @Success 200 {object} map[string]interface{} "status, result"
// @Failure 400 {object} map[string]string
// @Router /jobs/{id}/run [post]
func (h *Handlers) RunJob(c *gin.Context) {
	jobID := c.Param("id")
	res, err := h.slicingUseCase.RunJob(c.Request.Context(), jobID)
	if err != nil {
		h.logger.Error("failed to run job", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"status": "done", "result": res})
}

// GetResult @Summary Получить результат
// @Description Получить результат раскроя для задачи
// @Tags jobs
// @Accept json
// @Produce json
// @Param id path string true "ID задачи"
// @Success 200 {object} entities.LayoutResult
// @Failure 404 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /jobs/{id}/result [get]
func (h *Handlers) GetResult(c *gin.Context) {
	jobID := c.Param("id")
	res, err := h.slicingUseCase.GetResult(c.Request.Context(), jobID)
	if err != nil {
		if err == sql.ErrNoRows {
			c.JSON(http.StatusNotFound, gin.H{"error": "result not found"})
			return
		}
		h.logger.Error("failed to get result", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to get result"})
		return
	}
	c.JSON(http.StatusOK, res)
}

// CalculateCost @Summary Рассчитать стоимость
// @Description Рассчитать стоимость раскроя
// @Tags jobs
// @Accept json
// @Produce json
// @Param id path string true "ID задачи"
// @Success 200 {object} entities.CostBreakdown
// @Failure 400 {object} map[string]string
// @Router /jobs/{id}/cost [post]
func (h *Handlers) CalculateCost(c *gin.Context) {
	jobID := c.Param("id")
	res, err := h.slicingUseCase.CalculateCost(c.Request.Context(), jobID)
	if err != nil {
		h.logger.Error("failed to calculate cost", "error", err)
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, res)
}
