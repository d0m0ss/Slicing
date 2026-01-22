DROP TRIGGER IF EXISTS trg_materials_updated_at ON materials;
DROP TRIGGER IF EXISTS trg_jobs_updated_at ON jobs;
DROP FUNCTION IF EXISTS trigger_set_timestamp();


DROP TABLE IF EXISTS placements;
DROP TABLE IF EXISTS sheets;
DROP TABLE IF EXISTS details;
DROP TABLE IF EXISTS jobs;
DROP TABLE IF EXISTS pricing_config;
DROP TABLE IF EXISTS materials;