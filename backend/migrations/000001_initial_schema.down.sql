-- Migration Rollback: 000001_initial_schema
-- Description: Drop all tables, indexes, triggers, and types created in the up migration

-- Drop triggers first
DROP TRIGGER IF EXISTS update_scan_results_updated_at ON scan_results;
DROP TRIGGER IF EXISTS update_valid_institutions_updated_at ON valid_institutions;

-- Drop trigger function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop tables (CASCADE to remove dependent objects)
DROP TABLE IF EXISTS scan_results CASCADE;
DROP TABLE IF EXISTS valid_institutions CASCADE;

-- Drop ENUM type
DROP TYPE IF EXISTS verdict_type;

-- Drop UUID extension (only if not used by other schemas)
-- DROP EXTENSION IF EXISTS "uuid-ossp";
