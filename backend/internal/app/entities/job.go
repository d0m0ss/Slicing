package entities

import (
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

type JobStatus string

const (
	JobStatusCreated JobStatus = "created"
	JobStatusRunning JobStatus = "running"
	JobStatusDone    JobStatus = "done"
	JobStatusFailed  JobStatus = "failed"
)

type JobSettings struct {
	Kerf          float64 `json:"kerf"`           // mm
	AllowRotation bool    `json:"allow_rotation"` // orientation allowed
	CuttingSpeed  float64 `json:"cutting_speed"`  // mm/min
}

type Job struct {
	ID         uuid.UUID   `db:"id" json:"id"`
	UserID     *uuid.UUID  `db:"user_id" json:"user_id,omitempty"`
	MaterialID uuid.UUID   `db:"material_id" json:"material_id"`
	Settings   JobSettings `db:"settings_json" json:"settings"`
	Status     JobStatus   `db:"status" json:"status"`
	ResultID   *uuid.UUID  `db:"result_id" json:"result_id,omitempty"`
	CreatedAt  time.Time   `db:"created_at" json:"created_at"`
	UpdatedAt  time.Time   `db:"updated_at" json:"updated_at"`
}

// Scan реализует sql.Scanner — позволяет базе сканировать JSON в JobSettings.
func (s *JobSettings) Scan(src interface{}) error {
	if src == nil {
		// оставить нулевую структуру
		*s = JobSettings{}
		return nil
	}

	b, ok := src.([]byte)
	if !ok {
		return fmt.Errorf("JobSettings: unsupported Scan, expected []byte but got %T", src)
	}
	if len(b) == 0 {
		*s = JobSettings{}
		return nil
	}
	if err := json.Unmarshal(b, s); err != nil {
		return fmt.Errorf("JobSettings: unmarshal error: %w", err)
	}
	return nil
}

// Value реализует driver.Valuer — позволяет записывать JobSettings в JSON поле.
func (s JobSettings) Value() (driver.Value, error) {
	return json.Marshal(s)
}

type Detail struct {
	ID        uuid.UUID `db:"id" json:"id"`
	JobID     uuid.UUID `db:"job_id" json:"job_id"`
	Length    int       `db:"length" json:"length"`
	Width     int       `db:"width" json:"width"`
	Qty       int       `db:"qty" json:"qty"`
	CreatedAt time.Time `db:"created_at" json:"created_at"`
}

type Sheet struct {
	ID          uuid.UUID `db:"id" json:"id"`
	JobID       uuid.UUID `db:"job_id" json:"job_id"`
	SheetIndex  int       `db:"sheet_index" json:"sheet_index"`
	SheetLength int       `db:"sheet_length" json:"sheet_length"`
	SheetWidth  int       `db:"sheet_width" json:"sheet_width"`
	UsedArea    int64     `db:"used_area" json:"used_area"`
	WasteArea   int64     `db:"waste_area" json:"waste_area"`
}

type Placement struct {
	ID             uuid.UUID  `db:"id" json:"id"`
	JobID          uuid.UUID  `db:"job_id" json:"job_id"`
	SheetID        uuid.UUID  `db:"sheet_id" json:"sheet_id"`
	PlacementIndex int        `db:"placement_index" json:"placement_index"`
	DetailID       *uuid.UUID `db:"detail_id" json:"detail_id,omitempty"`
	QtyPlaced      int        `db:"qty_placed" json:"qty_placed"`
	X              int        `db:"x" json:"x"`
	Y              int        `db:"y" json:"y"`
	W              int        `db:"w" json:"w"`
	H              int        `db:"h" json:"h"`
	Rotation       bool       `db:"rotation" json:"rotation"`
}

type LayoutSheet struct {
	SheetIndex int           `json:"sheet_index"`
	Length     int           `json:"length"`
	Width      int           `json:"width"`
	Placements []Placement2D `json:"placements"`
	UsedArea   int64         `json:"used_area"`
	WasteArea  int64         `json:"waste_area"`
}

type Placement2D struct {
	DetailID uuid.UUID `json:"detail_id"`
	X        int       `json:"x"`
	Y        int       `json:"y"`
	W        int       `json:"w"`
	H        int       `json:"h"`
	Rotation bool      `json:"rotation"`
}

type LayoutResult struct {
	JobID       uuid.UUID     `json:"job_id"`
	Material    Material      `json:"material"`
	Sheets      []LayoutSheet `json:"sheets"`
	TotalSheets int           `json:"total_sheets"`
	TotalArea   int64         `json:"total_area"`
	UsedArea    int64         `json:"used_area"`
	WasteArea   int64         `json:"waste_area"`
}

type CostBreakdown struct {
	MaterialCost float64 `json:"material_cost"`
	CuttingCost  float64 `json:"cutting_cost"`
	LaborCost    float64 `json:"labor_cost"`
	MarkupAmount float64 `json:"markup_amount"`
	Total        float64 `json:"total"`
}

type CreateDetailDTO struct {
	Length int `json:"length"`
	Width  int `json:"width"`
	Qty    int `json:"qty"`
}
