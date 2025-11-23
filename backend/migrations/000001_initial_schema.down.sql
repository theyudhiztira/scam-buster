-- Drop initial database schema for Scam Buster application
-- This removes all tables, indexes, triggers, and functions created in the initial migration

-- Drop triggers
DROP TRIGGER IF EXISTS update_valid_institutions_updated_at ON valid_institutions;

-- Drop function
DROP FUNCTION IF EXISTS update_updated_at_column();

-- Drop tables in reverse order
DROP TABLE IF EXISTS rate_limits CASCADE;
DROP TABLE IF EXISTS external_api_cache CASCADE;
DROP TABLE IF EXISTS url_redirects CASCADE;
DROP TABLE IF EXISTS typosquatting_data CASCADE;
DROP TABLE IF EXISTS scan_results CASCADE;
DROP TABLE IF EXISTS valid_institutions CASCADE;

-- Note: We don't drop extensions as they might be used by other applications
-- DROP EXTENSION IF EXISTS "uuid-ossp";
