package service

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/scam-buster/backend/internal/dto"
)

type VirusTotalService interface {
	CheckURL(ctx context.Context, url string) (*dto.VirusTotalResult, error)
}

type SafeBrowsingService interface {
	CheckURL(ctx context.Context, url string) (*dto.SafeBrowsingResult, error)
}

type virusTotalService struct {
	apiKey     string
	httpClient *http.Client
}

type safeBrowsingService struct {
	apiKey     string
	httpClient *http.Client
}

func NewVirusTotalService(apiKey string) VirusTotalService {
	return &virusTotalService{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 15 * time.Second,
		},
	}
}

func NewSafeBrowsingService(apiKey string) SafeBrowsingService {
	return &safeBrowsingService{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (s *virusTotalService) CheckURL(ctx context.Context, targetURL string) (*dto.VirusTotalResult, error) {
	if s.apiKey == "" {
		return &dto.VirusTotalResult{
			Status: "skipped",
			Reason: "VirusTotal API key not configured",
		}, nil
	}

	urlID := base64.RawURLEncoding.EncodeToString([]byte(targetURL))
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
		// URL not yet scanned, submit it
		if err := s.submitURL(ctx, targetURL); err != nil {
			log.Printf("Failed to submit URL to VirusTotal: %v", err)
		}
		return &dto.VirusTotalResult{
			Status:  "pending",
			Message: "URL submitted for analysis",
		}, nil
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var report dto.VirusTotalURLReportResponse
	if err := json.Unmarshal(body, &report); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return s.buildVTResult(&report), nil
}

func (s *virusTotalService) submitURL(ctx context.Context, targetURL string) error {
	endpoint := "https://www.virustotal.com/api/v3/urls"

	formData := url.Values{}
	formData.Set("url", targetURL)

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, strings.NewReader(formData.Encode()))
	if err != nil {
		return err
	}

	req.Header.Set("x-apikey", s.apiKey)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

func (s *virusTotalService) buildVTResult(report *dto.VirusTotalURLReportResponse) *dto.VirusTotalResult {
	stats := report.Data.Attributes.LastAnalysisStats
	total := stats.Harmless + stats.Malicious + stats.Suspicious + stats.Undetected + stats.Timeout

	positiveEngines := make([]string, 0)
	for name, result := range report.Data.Attributes.LastAnalysisResults {
		if result.Category == "malicious" || result.Category == "suspicious" {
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
		ScanDate:        time.Unix(report.Data.Attributes.LastAnalysisDate, 0).Format(time.RFC3339),
		PositiveEngines: positiveEngines,
		Reputation:      report.Data.Attributes.Reputation,
	}
}

func (s *safeBrowsingService) CheckURL(ctx context.Context, targetURL string) (*dto.SafeBrowsingResult, error) {
	if s.apiKey == "" {
		return &dto.SafeBrowsingResult{
			Status: "skipped",
			Reason: "Safe Browsing API key not configured",
		}, nil
	}

	endpoint := fmt.Sprintf("https://safebrowsing.googleapis.com/v4/threatMatches:find?key=%s", s.apiKey)

	requestBody := dto.SafeBrowsingRequest{
		Client: dto.SafeBrowsingClient{
			ClientID:      "scam-buster",
			ClientVersion: "1.0.0",
		},
		ThreatInfo: dto.SafeBrowsingThreatInfo{
			ThreatTypes: []string{
				"MALWARE",
				"SOCIAL_ENGINEERING",
				"UNWANTED_SOFTWARE",
				"POTENTIALLY_HARMFUL_APPLICATION",
			},
			PlatformTypes:    []string{"ANY_PLATFORM"},
			ThreatEntryTypes: []string{"URL"},
			ThreatEntries: []dto.SafeBrowsingThreatEntry{
				{URL: targetURL},
			},
		},
	}

	jsonData, err := json.Marshal(requestBody)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal request: %w", err)
	}

	req, err := http.NewRequestWithContext(ctx, "POST", endpoint, bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("API error %d: %s", resp.StatusCode, string(body))
	}

	var apiResponse dto.SafeBrowsingResponse
	if err := json.Unmarshal(body, &apiResponse); err != nil {
		return nil, fmt.Errorf("failed to parse response: %w", err)
	}

	return s.buildSBResult(targetURL, &apiResponse), nil
}

func (s *safeBrowsingService) buildSBResult(targetURL string, response *dto.SafeBrowsingResponse) *dto.SafeBrowsingResult {
	isSafe := len(response.Matches) == 0

	matches := make([]dto.SafeBrowsingMatch, 0, len(response.Matches))
	for _, match := range response.Matches {
		matches = append(matches, dto.SafeBrowsingMatch{
			ThreatType:      match.ThreatType,
			PlatformType:    match.PlatformType,
			ThreatEntryType: match.ThreatEntryType,
			CacheDuration:   match.CacheDuration,
		})
	}

	return &dto.SafeBrowsingResult{
		Status:    "completed",
		IsSafe:    isSafe,
		URL:       targetURL,
		Matches:   matches,
		CheckedAt: time.Now().Format(time.RFC3339),
	}
}
