-- Add typosquatting_data column to scan_results table
ALTER TABLE scan_results ADD COLUMN IF NOT EXISTS typosquatting_data JSONB;

-- Add index for better query performance on typosquatting data
CREATE INDEX IF NOT EXISTS idx_scan_results_typosquatting_data ON scan_results USING gin(typosquatting_data);
