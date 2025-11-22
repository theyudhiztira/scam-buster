package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/scam-buster/backend/internal/dto"
)

type VirusTotalService interface {
	ScanURL(ctx context.Context, url string) (*dto.VirusTotalResult, error)
}

type GoogleSafeBrowsingService interface {
	CheckURL(ctx context.Context, url string) (*dto.GoogleSafeBrowsingResult, error)
}

type virusTotalService struct {
	apiKey      string
	httpClient  *http.Client
	rateLimiter *vtRateLimiter
}

type googleSafeBrowsingService struct {
	apiKey     string
	httpClient *http.Client
}

type vtRateLimiter struct {
	mu                sync.Mutex
	requestsPerMinute int
	requestsPerDay    int
	minuteRequests    []time.Time
	dailyRequests     []time.Time
}

func newVTRateLimiter() *vtRateLimiter {
	return &vtRateLimiter{
		requestsPerMinute: 4,
		requestsPerDay:    500,
		minuteRequests:    make([]time.Time, 0),
		dailyRequests:     make([]time.Time, 0),
	}
}

func (r *vtRateLimiter) canMakeRequest() bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	oneMinuteAgo := now.Add(-1 * time.Minute)
	oneDayAgo := now.Add(-24 * time.Hour)

	r.minuteRequests = r.filterRequests(r.minuteRequests, oneMinuteAgo)
	r.dailyRequests = r.filterRequests(r.dailyRequests, oneDayAgo)

	if len(r.minuteRequests) >= r.requestsPerMinute {
		return false
	}
	if len(r.dailyRequests) >= r.requestsPerDay {
		return false
	}

	return true
}

func (r *vtRateLimiter) recordRequest() {
	r.mu.Lock()
	defer r.mu.Unlock()

	now := time.Now()
	r.minuteRequests = append(r.minuteRequests, now)
	r.dailyRequests = append(r.dailyRequests, now)
}

func (r *vtRateLimiter) filterRequests(requests []time.Time, cutoff time.Time) []time.Time {
	filtered := make([]time.Time, 0)
	for _, t := range requests {
		if t.After(cutoff) {
			filtered = append(filtered, t)
		}
	}
	return filtered
}

func NewVirusTotalService(apiKey string) VirusTotalService {
	return &virusTotalService{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
		rateLimiter: newVTRateLimiter(),
	}
}

func NewGoogleSafeBrowsingService(apiKey string) GoogleSafeBrowsingService {
	return &googleSafeBrowsingService{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *virusTotalService) ScanURL(ctx context.Context, targetURL string) (*dto.VirusTotalResult, error) {
	if s.apiKey == "" {
		return &dto.VirusTotalResult{
			Status: "skipped",
			Reason: "VirusTotal API key not configured",
		}, nil
	}

	if !s.rateLimiter.canMakeRequest() {
		return &dto.VirusTotalResult{
			Status: "rate_limited",
			Reason: "VirusTotal rate limit reached (4 req/min, 500 req/day)",
		}, nil
	}

	urlID := base64.RawURLEncoding.EncodeToString([]byte(targetURL))

	report, err := s.getURLReport(ctx, urlID)
	if err != nil {
		s.rateLimiter.recordRequest()
		return nil, fmt.Errorf("virustotal: failed to get URL report: %w", err)
	}

	s.rateLimiter.recordRequest()

	result := s.buildResult(report)
	return result, nil
}

func (s *virusTotalService) getURLReport(ctx context.Context, urlID string) (*dto.VirusTotalURLReportResponse, error) {
	endpoint := fmt.Sprintf("https://www.virustotal.com/api/v3/urls/%s", urlID)

	req, err := http.NewRequestWithContext(ctx, "GET", endpoint, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("x-apikey", s.apiKey)
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode == http.StatusNotFound {
		decodedURLBytes, err := base64.RawURLEncoding.DecodeString(urlID)
		if err != nil {
			return nil, fmt.Errorf("failed to decode URL ID: %w", err)
		}
		return s.submitURLForScanning(ctx, string(decodedURLBytes))
	}

	if resp.StatusCode != http.StatusOK {
		var vtErr dto.VirusTotalError
		if json.Unmarshal(body, &vtErr) == nil && vtErr.Error.Message != "" {
			return nil, fmt.Errorf("API error [%d]: %s", resp.StatusCode, vtErr.Error.Message)
		}
		return nil, fmt.Errorf("API returned status %d: %s", resp.StatusCode, string(body))
	}

	var report dto.VirusTotalURLReportResponse
	if err := json.Unmarshal(body, &report); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return &report, nil
}

func (s *virusTotalService) submitURLForScanning(ctx context.Context, targetURL string) (*dto.VirusTotalURLReportResponse, error) {
	endpoint := "https://www.virustotal.com/api/v3/urls"

	formData := url.Values{}
	formData.Set("url", targetURL)

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBufferString(formData.Encode()))
	if err != nil {
		return nil, fmt.Errorf("failed to create scan request: %w", err)
	}

	req.Header.Set("x-apikey", s.apiKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("Accept", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("scan request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read scan response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("scan API returned status %d: %s", resp.StatusCode, string(body))
	}

	return nil, nil
}

func (s *virusTotalService) buildResult(report *dto.VirusTotalURLReportResponse) *dto.VirusTotalResult {
	if report == nil {
		return &dto.VirusTotalResult{
			Status:  "pending",
			Message: "URL submitted for analysis, report not yet available",
		}
	}

	stats := report.Data.Attributes.LastAnalysisStats
	total := stats.Harmless + stats.Malicious + stats.Suspicious + stats.Undetected + stats.Timeout

	positiveEngines := make([]string, 0)

	for name, result := range report.Data.Attributes.LastAnalysisResults {
		if result.Category == dto.VirusTotalCategoryMalicious || result.Category == dto.VirusTotalCategorySuspicious {
			positiveEngines = append(positiveEngines, name)
		}
	}

	return &dto.VirusTotalResult{
		Status:          "completed",
		URL:             report.Data.Attributes.URL,
		ScanID:          report.Data.ID,
		Positives:       stats.Malicious + stats.Suspicious,
		Total:           total,
		Malicious:       stats.Malicious,
		Suspicious:      stats.Suspicious,
		Harmless:        stats.Harmless,
		Undetected:      stats.Undetected,
		Timeout:         stats.Timeout,
		ScanDate:        time.Unix(report.Data.Attributes.LastAnalysisDate, 0).UTC().Format(time.RFC3339),
		FirstSubmission: time.Unix(report.Data.Attributes.FirstSubmissionDate, 0).UTC().Format(time.RFC3339),
		TimesSubmitted:  report.Data.Attributes.TimesSubmitted,
		Reputation:      report.Data.Attributes.Reputation,
		PositiveEngines: positiveEngines,
		Categories:      report.Data.Attributes.Categories,
		Permalink:       report.Data.Links.Self,
	}
}

func (s *googleSafeBrowsingService) CheckURL(ctx context.Context, targetURL string) (*dto.GoogleSafeBrowsingResult, error) {
	if s.apiKey == "" {
		return &dto.GoogleSafeBrowsingResult{
			Status: "skipped",
			Reason: "Google Safe Browsing API key not configured",
		}, nil
	}

	endpoint := fmt.Sprintf("https://safebrowsing.googleapis.com/v4/threatMatches:find?key=%s", s.apiKey)

	requestBody := dto.GoogleSafeBrowsingRequest{
		Client: dto.GSBClient{
			ClientID:      "scam-buster",
			ClientVersion: "1.0.0",
		},
		ThreatInfo: dto.GSBThreatInfo{
			ThreatTypes: []string{
				dto.GSBThreatTypeMalware,
				dto.GSBThreatTypeSocialEngineering,
				dto.GSBThreatTypeUnwantedSoftware,
				dto.GSBThreatTypePotentiallyHarmfulApp,
			},
			PlatformTypes:    []string{dto.GSBPlatformTypeAny},
			ThreatEntryTypes: []string{dto.GSBThreatEntryTypeURL},
			ThreatEntries: []dto.GSBThreat{
				{URL: targetURL},
			},
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("google safe browsing: failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("google safe browsing: failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("google safe browsing: request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("google safe browsing: failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("google safe browsing: API returned status %d: %s", resp.StatusCode, string(body))
	}

	var apiResponse dto.GoogleSafeBrowsingResponse
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return nil, fmt.Errorf("google safe browsing: failed to parse response: %w", err)
	}

	return s.buildGSBResult(targetURL, &apiResponse), nil
}

func (s *googleSafeBrowsingService) buildGSBResult(targetURL string, response *dto.GoogleSafeBrowsingResponse) *dto.GoogleSafeBrowsingResult {
	isSafe := len(response.Matches) == 0
	threats := make([]string, 0, len(response.Matches))
	threatDetails := make([]dto.GSBThreatDetail, 0, len(response.Matches))

	for _, match := range response.Matches {
		threats = append(threats, match.ThreatType)

		detail := dto.GSBThreatDetail{
			ThreatType:    match.ThreatType,
			Platform:      match.PlatformType,
			EntryType:     match.ThreatEntryType,
			CacheDuration: match.CacheDuration,
		}

		if len(match.ThreatEntryMetadata.Entries) > 0 {
			metadata := make(map[string]string)
			for _, entry := range match.ThreatEntryMetadata.Entries {
				metadata[entry.Key] = entry.Value
			}
			detail.Metadata = metadata
		}

		threatDetails = append(threatDetails, detail)
	}

	return &dto.GoogleSafeBrowsingResult{
		Status:        "completed",
		IsSafe:        isSafe,
		URL:           targetURL,
		Threats:       threats,
		ThreatCount:   len(threats),
		ThreatDetails: threatDetails,
		CheckedAt:     time.Now().UTC().Format(time.RFC3339),
	}
}
