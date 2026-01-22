CREATE TABLE IF NOT EXISTS materials (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    name TEXT NOT NULL UNIQUE,
    sheet_length INTEGER NOT NULL, -- mm
    sheet_width INTEGER NOT NULL,  -- mm
    thickness INTEGER NOT NULL,    -- mm
    step_height INTEGER NOT NULL,  -- mm,
    price_per_sheet NUMERIC(12,2) NOT NULL,
    cutting_cost_per_min NUMERIC(12,2) NOT NULL DEFAULT 5.00,
    labor_cost_per_job NUMERIC(12,2) NOT NULL DEFAULT 20.00,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Table: pricing_config (optional global overrides)
CREATE TABLE IF NOT EXISTS pricing_config (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    cutting_cost_per_min NUMERIC(12,2) NOT NULL,
    labor_cost_per_job NUMERIC(12,2) NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);


-- Table: jobs
CREATE TABLE IF NOT EXISTS jobs (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NULL,
    material_id UUID NOT NULL REFERENCES materials(id) ON DELETE RESTRICT,
    settings_json JSONB NOT NULL,
    status TEXT NOT NULL DEFAULT 'created', -- created|running|done|failed
    result_id UUID NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );


-- Table: details
CREATE TABLE IF NOT EXISTS details (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    length INTEGER NOT NULL, -- mm
    width INTEGER NOT NULL, -- mm
    qty INTEGER NOT NULL CHECK (qty > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
    );


-- Table: sheets
CREATE TABLE IF NOT EXISTS sheets (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    sheet_index INTEGER NOT NULL, -- 0-based
    sheet_length INTEGER NOT NULL,
    sheet_width INTEGER NOT NULL,
    used_area BIGINT NOT NULL DEFAULT 0,
    waste_area BIGINT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (job_id, sheet_index)
    );


-- Table: placements
CREATE TABLE IF NOT EXISTS placements (
                                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    job_id UUID NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    sheet_id UUID NOT NULL REFERENCES sheets(id) ON DELETE CASCADE,
    placement_index INTEGER NOT NULL,
    detail_id UUID NULL REFERENCES details(id) ON DELETE SET NULL,
    qty_placed INTEGER NOT NULL DEFAULT 1 CHECK (qty_placed > 0),
    x INTEGER NOT NULL,
    y INTEGER NOT NULL,
    w INTEGER NOT NULL,
    h INTEGER NOT NULL,
    rotation BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    UNIQUE (sheet_id, placement_index)
    );

-- Indexes
CREATE INDEX IF NOT EXISTS idx_jobs_user ON jobs(user_id);
CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);
CREATE INDEX IF NOT EXISTS idx_jobs_material ON jobs(material_id);
CREATE INDEX IF NOT EXISTS idx_placements_job ON placements(job_id);
CREATE INDEX IF NOT EXISTS idx_sheets_job ON sheets(job_id);

-- Attach triggers
CREATE OR REPLACE FUNCTION trigger_set_timestamp()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_jobs_updated_at ON jobs;
CREATE TRIGGER trg_jobs_updated_at BEFORE UPDATE ON jobs
    FOR EACH ROW EXECUTE PROCEDURE trigger_set_timestamp();


DROP TRIGGER IF EXISTS trg_materials_updated_at ON materials;
CREATE TRIGGER trg_materials_updated_at BEFORE UPDATE ON materials
    FOR EACH ROW EXECUTE PROCEDURE trigger_set_timestamp();