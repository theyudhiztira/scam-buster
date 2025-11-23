-- Initial database schema for Scam Buster application
-- This creates the core tables and indexes

-- Create extensions if needed
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

-- Valid institutions table for storing legitimate financial institutions
CREATE TABLE valid_institutions (
    id VARCHAR(255) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    official_domains TEXT[] NOT NULL,
    logo_url TEXT,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Scan results table for caching scan results
CREATE TABLE scan_results (
    id VARCHAR(255) PRIMARY KEY,
    original_url TEXT NOT NULL,
    final_url TEXT,
    verdict VARCHAR(50) DEFAULT 'UNKNOWN',
    risk_score INTEGER DEFAULT 0 CHECK (risk_score >= 0 AND risk_score <= 100),
    typosquatting_check JSONB,
    vt_data JSONB,
    gsb_data JSONB,
    scan_count INTEGER DEFAULT 1,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Typosquatting data table
CREATE TABLE typosquatting_data (
    id VARCHAR(255) PRIMARY KEY,
    original_domain VARCHAR(255) NOT NULL,
    typo_domain VARCHAR(255) NOT NULL,
    similarity_score FLOAT NOT NULL CHECK (similarity_score >= 0 AND similarity_score <= 1),
    typo_type VARCHAR(50) NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- URL redirects table for tracking redirect chains
CREATE TABLE url_redirects (
    id VARCHAR(255) PRIMARY KEY,
    original_url TEXT NOT NULL,
    final_url TEXT NOT NULL,
    redirect_chain JSONB,
    redirect_count INTEGER NOT NULL DEFAULT 0,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- External API results cache
CREATE TABLE external_api_cache (
    id VARCHAR(255) PRIMARY KEY,
    cache_key VARCHAR(255) NOT NULL UNIQUE,
    cache_data JSONB NOT NULL,
    expires_at TIMESTAMP WITH TIME ZONE NOT NULL,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Rate limiting table
CREATE TABLE rate_limits (
    id VARCHAR(255) PRIMARY KEY,
    identifier VARCHAR(255) NOT NULL, -- IP address or user ID
    endpoint VARCHAR(255) NOT NULL,
    request_count INTEGER NOT NULL DEFAULT 1,
    window_start TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,
    created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Create indexes for performance
CREATE INDEX idx_valid_institutions_domains ON valid_institutions USING GIN(official_domains);
CREATE INDEX idx_valid_institutions_name ON valid_institutions(name);

CREATE INDEX idx_scan_results_original_url ON scan_results(original_url);
CREATE INDEX idx_scan_results_verdict ON scan_results(verdict);
CREATE INDEX idx_scan_results_created_at ON scan_results(created_at);
CREATE INDEX idx_scan_results_updated_at ON scan_results(updated_at);

CREATE INDEX idx_typosquatting_original ON typosquatting_data(original_domain);
CREATE INDEX idx_typosquatting_typo ON typosquatting_data(typo_domain);
CREATE INDEX idx_typosquatting_similarity ON typosquatting_data(similarity_score DESC);

CREATE INDEX idx_url_redirects_original ON url_redirects(md5(original_url));
CREATE INDEX idx_url_redirects_final ON url_redirects(md5(final_url));

CREATE INDEX idx_external_api_cache_key ON external_api_cache(cache_key);
CREATE INDEX idx_external_api_cache_expires ON external_api_cache(expires_at);

CREATE INDEX idx_rate_limits_identifier ON rate_limits(identifier);
CREATE INDEX idx_rate_limits_endpoint ON rate_limits(endpoint);
CREATE INDEX idx_rate_limits_window ON rate_limits(identifier, endpoint, window_start);

-- Create update timestamp trigger function
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ language 'plpgsql';

-- Create triggers for updated_at columns
CREATE TRIGGER update_valid_institutions_updated_at
    BEFORE UPDATE ON valid_institutions
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_scan_results_updated_at
    BEFORE UPDATE ON scan_results
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();
