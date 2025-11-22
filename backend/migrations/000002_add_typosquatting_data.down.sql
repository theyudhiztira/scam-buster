-- Remove typosquatting_data column from scan_results table
DROP INDEX IF EXISTS idx_scan_results_typosquatting_data;
ALTER TABLE scan_results DROP COLUMN IF EXISTS typosquatting_data;
