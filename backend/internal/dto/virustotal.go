package dto

import "time"

type VirusTotalURLScanRequest struct {
	URL string `json:"url"`
}

type VirusTotalURLScanResponse struct {
	Data VirusTotalScanData `json:"data"`
}

type VirusTotalScanData struct {
	Type  string              `json:"type"`
	ID    string              `json:"id"`
	Links VirusTotalScanLinks `json:"links"`
}

type VirusTotalScanLinks struct {
	Self string `json:"self"`
}

type VirusTotalURLReportResponse struct {
	Data VirusTotalURLData `json:"data"`
}

type VirusTotalURLData struct {
	Type       string                  `json:"type"`
	ID         string                  `json:"id"`
	Attributes VirusTotalURLAttributes `json:"attributes"`
	Links      VirusTotalURLLinks      `json:"links"`
}

type VirusTotalURLAttributes struct {
	Categories           map[string]string                 `json:"categories"`
	FirstSubmissionDate  int64                             `json:"first_submission_date"`
	LastAnalysisDate     int64                             `json:"last_analysis_date"`
	LastAnalysisResults  map[string]VirusTotalEngineResult `json:"last_analysis_results"`
	LastAnalysisStats    VirusTotalAnalysisStats           `json:"last_analysis_stats"`
	LastFinalURL         string                            `json:"last_final_url"`
	LastHTTPResponseCode int                               `json:"last_http_response_code"`
	LastModificationDate int64                             `json:"last_modification_date"`
	LastSubmissionDate   int64                             `json:"last_submission_date"`
	Reputation           int                               `json:"reputation"`
	TimesSubmitted       int                               `json:"times_submitted"`
	Title                string                            `json:"title"`
	TotalVotes           VirusTotalVotes                   `json:"total_votes"`
	URL                  string                            `json:"url"`
}

type VirusTotalEngineResult struct {
	Category   string `json:"category"`
	EngineName string `json:"engine_name"`
	Method     string `json:"method"`
	Result     string `json:"result"`
}

type VirusTotalAnalysisStats struct {
	Harmless   int `json:"harmless"`
	Malicious  int `json:"malicious"`
	Suspicious int `json:"suspicious"`
	Timeout    int `json:"timeout"`
	Undetected int `json:"undetected"`
}

type VirusTotalVotes struct {
	Harmless  int `json:"harmless"`
	Malicious int `json:"malicious"`
}

type VirusTotalURLLinks struct {
	Self string `json:"self"`
}

type VirusTotalError struct {
	Error VirusTotalErrorDetail `json:"error"`
}

type VirusTotalErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

type VirusTotalRateLimit struct {
	LastRequestTime time.Time
	RequestCount    int
	DailyCount      int
	LastResetTime   time.Time
}

const (
	VirusTotalCategoryMalicious  = "malicious"
	VirusTotalCategorySuspicious = "suspicious"
	VirusTotalCategoryHarmless   = "harmless"
	VirusTotalCategoryUndetected = "undetected"
	VirusTotalCategoryTimeout    = "timeout"
)
