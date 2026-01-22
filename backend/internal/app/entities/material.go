package entities

import "github.com/google/uuid"

type Material struct {
	ID                 uuid.UUID `db:"id" json:"id"`
	Name               string    `db:"name" json:"name"`
	SheetLength        int       `db:"sheet_length" json:"sheet_length"` // mm
	SheetWidth         int       `db:"sheet_width" json:"sheet_width"`   // mm
	Thickness          int       `db:"thickness" json:"thickness"`       // mm
	StepHeight         *int      `db:"step_height" json:"step_height,omitempty"`
	PricePerSheet      float64   `db:"price_per_sheet" json:"price_per_sheet"`
	CuttingCostPerMin  float64   `db:"cutting_cost_per_min" json:"cutting_cost_per_min"`
	LaborCostPerJob    float64   `db:"labor_cost_per_job" json:"labor_cost_per_job"`
}

