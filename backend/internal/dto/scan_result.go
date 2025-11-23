package dto

import (
	"github.com/scam-buster/backend/internal/models"
)

// VirusTotal DTOs
type VirusTotalResult struct {
	Status          string   `json:"status"`
	URL             string   `json:"url,omitempty"`
	ScanID          string   `json:"scan_id,omitempty"`
	Positives       int      `json:"positives"`
	Total           int      `json:"total"`
	Malicious       int      `json:"malicious"`
	Suspicious      int      `json:"suspicious"`
	Harmless        int      `json:"harmless"`
	Undetected      int      `json:"undetected"`
	ScanDate        string   `json:"scan_date,omitempty"`
	PositiveEngines []string `json:"positive_engines,omitempty"`
	Reputation      int      `json:"reputation,omitempty"`
	Message         string   `json:"message,omitempty"`
	Reason          string   `json:"reason,omitempty"`
}

type VirusTotalURLReportResponse struct {
	Data struct {
		ID         string `json:"id"`
		Type       string `json:"type"`
		Attributes struct {
			URL                 string                      `json:"url"`
			LastAnalysisDate    int64                       `json:"last_analysis_date"`
			FirstSubmissionDate int64                       `json:"first_submission_date"`
			TimesSubmitted      int                         `json:"times_submitted"`
			Reputation          int                         `json:"reputation"`
			Categories          map[string]string           `json:"categories"`
			LastAnalysisStats   VirusTotalAnalysisStats     `json:"last_analysis_stats"`
			LastAnalysisResults map[string]VirusTotalEngine `json:"last_analysis_results"`
		} `json:"attributes"`
		Links struct {
			Self string `json:"self"`
		} `json:"links"`
	} `json:"data"`
}

type VirusTotalAnalysisStats struct {
	Harmless   int `json:"harmless"`
	Malicious  int `json:"malicious"`
	Suspicious int `json:"suspicious"`
	Undetected int `json:"undetected"`
	Timeout    int `json:"timeout"`
}

type VirusTotalEngine struct {
	Category   string `json:"category"`
	Result     string `json:"result"`
	Method     string `json:"method"`
	EngineName string `json:"engine_name"`
}

// Google Safe Browsing DTOs
type SafeBrowsingResult struct {
	Status    string              `json:"status"`
	IsSafe    bool                `json:"is_safe"`
	URL       string              `json:"url"`
	Matches   []SafeBrowsingMatch `json:"matches,omitempty"`
	CheckedAt string              `json:"checked_at"`
	Reason    string              `json:"reason,omitempty"`
}

type SafeBrowsingMatch struct {
	ThreatType      string `json:"threat_type"`
	PlatformType    string `json:"platform_type"`
	ThreatEntryType string `json:"threat_entry_type"`
	CacheDuration   string `json:"cache_duration,omitempty"`
}

type SafeBrowsingRequest struct {
	Client     SafeBrowsingClient     `json:"client"`
	ThreatInfo SafeBrowsingThreatInfo `json:"threatInfo"`
}

type SafeBrowsingClient struct {
	ClientID      string `json:"clientId"`
	ClientVersion string `json:"clientVersion"`
}

type SafeBrowsingThreatInfo struct {
	ThreatTypes      []string                  `json:"threatTypes"`
	PlatformTypes    []string                  `json:"platformTypes"`
	ThreatEntryTypes []string                  `json:"threatEntryTypes"`
	ThreatEntries    []SafeBrowsingThreatEntry `json:"threatEntries"`
}

type SafeBrowsingThreatEntry struct {
	URL string `json:"url"`
}

type SafeBrowsingResponse struct {
	Matches []SafeBrowsingResponseMatch `json:"matches"`
}

type SafeBrowsingResponseMatch struct {
	ThreatType          string `json:"threatType"`
	PlatformType        string `json:"platformType"`
	ThreatEntryType     string `json:"threatEntryType"`
	CacheDuration       string `json:"cacheDuration"`
	ThreatEntryMetadata struct {
		Entries []struct {
			Key   string `json:"key"`
			Value string `json:"value"`
		} `json:"entries"`
	} `json:"threatEntryMetadata"`
}

// Typosquatting DTOs
type TyposquattingResult struct {
	IsSuspicious       bool                     `json:"is_suspicious"`
	MatchedInstitution *models.ValidInstitution `json:"matched_institution,omitempty"`
	SimilarityScore    float64                  `json:"similarity_score"`
	Domain             string                   `json:"domain"`
	Reason             string                   `json:"reason,omitempty"`
	RiskFactors        []string                 `json:"risk_factors,omitempty"`
	DomainRiskScore    int                      `json:"domain_risk_score"`
}
