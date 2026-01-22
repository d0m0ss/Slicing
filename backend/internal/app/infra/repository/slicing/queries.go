package slicing

const (
	GetMaterialByID = `
		SELECT id, name, sheet_length, sheet_width, thickness, step_height,
		       price_per_sheet, cutting_cost_per_min, labor_cost_per_job
		FROM materials
		WHERE id = $1
`
	ListMaterials = `
		SELECT id, name, sheet_length, sheet_width, thickness, step_height,
		       price_per_sheet, cutting_cost_per_min, labor_cost_per_job
		FROM materials
		ORDER BY name`

	CreateJob = `
		INSERT INTO jobs (material_id, settings_json, status)
		VALUES ($1, $2, 'created')
		RETURNING id
	`

	CreateDetails = `
			INSERT INTO details (job_id, length, width, qty)
			VALUES ($1, $2, $3, $4)
		`

	GetJob = `
		SELECT id, user_id, material_id, settings_json, status, result_id, created_at, updated_at
		FROM jobs
		WHERE id = $1
	`

	GetDetails = `
		SELECT id, job_id, length, width, qty, created_at
		FROM details
		WHERE job_id = $1
		ORDER BY created_at
	`

	ClearPlacements = `DELETE FROM placements WHERE job_id = $1`

	ClearSheets = `DELETE FROM sheets WHERE job_id = $1`

	InsertSheet = `
		INSERT INTO sheets (id, job_id, sheet_index, sheet_length, sheet_width, used_area, waste_area)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
	`

	InsertPlacement = `
		INSERT INTO placements (id, job_id, sheet_id, placement_index, detail_id, qty_placed, x, y, w, h, rotation)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11)
	`

	LoadSheets = `
		SELECT id, job_id, sheet_index, sheet_length, sheet_width, used_area, waste_area
		FROM sheets
		WHERE job_id = $1
		ORDER BY sheet_index
	`

	LoadPlacements = `
		SELECT id, job_id, sheet_id, placement_index, detail_id, qty_placed, x, y, w, h, rotation
		FROM placements
		WHERE job_id = $1
		ORDER BY sheet_id, placement_index
	`

	LoadMaterialForJob = `
		SELECT m.id, m.name, m.sheet_length, m.sheet_width, m.thickness, m.step_height,
		       m.price_per_sheet, m.cutting_cost_per_min, m.labor_cost_per_job
		FROM jobs j
		JOIN materials m ON j.material_id = m.id
		WHERE j.id = $1
	`

	UpdateJobStatusQuery = `
		UPDATE jobs SET status = $1 WHERE id = $2
	`
)
