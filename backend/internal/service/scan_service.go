package service

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/scam-buster/backend/internal/dto"
	"github.com/scam-buster/backend/internal/models"
	"github.com/scam-buster/backend/internal/repository"
	"gorm.io/datatypes"
)

type ScanRequest struct {
	URL string `json:"url" binding:"required"`
}

type ScanResponse struct {
	ID                 string                   `json:"id"`
	OriginalURL        string                   `json:"original_url"`
	FinalURL           string                   `json:"final_url"`
	Verdict            string                   `json:"verdict"`
	RiskScore          int                      `json:"risk_score"`
	ScanCount          int                      `json:"scan_count"`
	TyposquattingCheck *dto.TyposquattingResult `json:"typosquatting_check,omitempty"`
	VTData             *dto.VirusTotalResult    `json:"virustotal_data,omitempty"`
	GSBData            *dto.SafeBrowsingResult  `json:"safe_browsing_data,omitempty"`
	FromCache          bool                     `json:"from_cache"`
	CreatedAt          time.Time                `json:"created_at"`
	UpdatedAt          time.Time                `json:"updated_at"`
}

type ScanService interface {
	ScanURL(ctx context.Context, req *ScanRequest) (*ScanResponse, error)
}

type scanService struct {
	repo          repository.Repository
	typosquatting TyposquattingService
	redirect      RedirectService
	virusTotal    VirusTotalService
	safeBrowsing  SafeBrowsingService
	cacheTTLHours int
	maxRedirects  int
}

type ScanServiceConfig struct {
	Repo                 repository.Repository
	TyposquattingService TyposquattingService
	RedirectService      RedirectService
	VirusTotalService    VirusTotalService
	SafeBrowsingService  SafeBrowsingService
	CacheTTLHours        int
	MaxRedirects         int
}

func NewScanService(config *ScanServiceConfig) ScanService {
	return &scanService{
		repo:          config.Repo,
		typosquatting: config.TyposquattingService,
		redirect:      config.RedirectService,
		virusTotal:    config.VirusTotalService,
		safeBrowsing:  config.SafeBrowsingService,
		cacheTTLHours: config.CacheTTLHours,
		maxRedirects:  config.MaxRedirects,
	}
}

func (s *scanService) ScanURL(ctx context.Context, req *ScanRequest) (*ScanResponse, error) {
	log.Printf("Scanning URL: %s", req.URL)

	// Check cache first
	if cached, err := s.checkCache(req.URL); err == nil && cached != nil {
		log.Printf("Cache hit for: %s", req.URL)
		s.incrementScanCountAsync(cached.ID)
		return s.buildResponse(cached, true), nil
	}

	// Perform live scan
	result, err := s.performLiveScan(ctx, req.URL)
	if err != nil {
		return nil, fmt.Errorf("scan failed: %w", err)
	}

	log.Printf("Scan completed: %s -> %s (verdict: %s)", req.URL, result.FinalURL, result.Verdict)
	return s.buildResponse(result, false), nil
}

func (s *scanService) checkCache(url string) (*models.ScanResult, error) {
	cutoff := time.Now().Add(-time.Duration(s.cacheTTLHours) * time.Hour)
	return s.repo.GetRecentScan(url, cutoff)
}

func (s *scanService) performLiveScan(ctx context.Context, originalURL string) (*models.ScanResult, error) {
	// Get final URL through redirect chain
	finalURL, err := s.redirect.UnfurlRedirects(ctx, originalURL, s.maxRedirects)
	if err != nil {
		log.Printf("Redirect check failed: %v", err)
		finalURL = originalURL // Use original if redirect fails
	}

	// Run all checks in parallel
	type apiResults struct {
		mu      sync.Mutex
		vtData  *dto.VirusTotalResult
		gsbData *dto.SafeBrowsingResult
	}

	results := &apiResults{}
	var wg sync.WaitGroup

	// VirusTotal check
	wg.Add(1)
	go func() {
		defer wg.Done()
		if vtResult, err := s.virusTotal.CheckURL(ctx, finalURL); err == nil {
			results.mu.Lock()
			results.vtData = vtResult
			results.mu.Unlock()
		}
	}()

	// Google Safe Browsing check
	wg.Add(1)
	go func() {
		defer wg.Done()
		if gsbResult, err := s.safeBrowsing.CheckURL(ctx, finalURL); err == nil {
			results.mu.Lock()
			results.gsbData = gsbResult
			results.mu.Unlock()
		}
	}()

	// Typosquatting check (synchronous)
	typoResult, _ := s.typosquatting.CheckTyposquatting(finalURL)

	wg.Wait()

	// Calculate verdict and risk score
	verdict, riskScore := s.calculateVerdict(results.vtData, results.gsbData, typoResult)

	// Generate UUID for the scan result
	generatedID := uuid.New().String()
	log.Printf("DEBUG: Generated UUID for scan result: %s", generatedID)

	// Save to database
	scanResult := &models.ScanResult{
		ID:                 generatedID,
		OriginalURL:        originalURL,
		FinalURL:           finalURL,
		Verdict:            verdict,
		RiskScore:          riskScore,
		ScanCount:          1,
		TyposquattingCheck: dtoToJSONB(typoResult),
		VTData:             dtoToJSONB(results.vtData),
		GSBData:            dtoToJSONB(results.gsbData),
		CreatedAt:          time.Now(),
		UpdatedAt:          time.Now(),
	}

	log.Printf("DEBUG: ScanResult before saving - ID: '%s', OriginalURL: '%s'", scanResult.ID, scanResult.OriginalURL)

	if err := s.repo.CreateScanResult(scanResult); err != nil {
		log.Printf("DEBUG: Error saving scan result: %v", err)
		return nil, fmt.Errorf("failed to save scan result: %w", err)
	}

	log.Printf("DEBUG: ScanResult after saving - ID: '%s', OriginalURL: '%s'", scanResult.ID, scanResult.OriginalURL)

	return scanResult, nil
}

func (s *scanService) calculateVerdict(vtData *dto.VirusTotalResult, gsbData *dto.SafeBrowsingResult, typoData *dto.TyposquattingResult) (string, int) {
	riskScore := 0
	reasons := []string{}

	// VirusTotal analysis
	if vtData != nil && vtData.Positives > 0 {
		vtRisk := (vtData.Positives * 100) / vtData.Total
		riskScore += vtRisk
		if vtRisk > 10 {
			reasons = append(reasons, "detected by security engines")
		}
	}

	// Google Safe Browsing analysis
	if gsbData != nil && len(gsbData.Matches) > 0 {
		for _, match := range gsbData.Matches {
			switch match.ThreatType {
			case "MALWARE":
				riskScore += 80
				reasons = append(reasons, "contains malware")
			case "SOCIAL_ENGINEERING":
				riskScore += 70
				reasons = append(reasons, "social engineering")
			case "UNWANTED_SOFTWARE":
				riskScore += 60
				reasons = append(reasons, "unwanted software")
			case "POTENTIALLY_HARMFUL_APPLICATION":
				riskScore += 50
				reasons = append(reasons, "potentially harmful")
			}
		}
	}

	// Typosquatting analysis
	if typoData != nil {
		if typoData.IsSuspicious {
			riskScore += 30
			reasons = append(reasons, "potential typosquatting")
		}
		if typoData.SimilarityScore > 80 {
			riskScore += 20
		}
	}

	// Cap risk score at 100
	if riskScore > 100 {
		riskScore = 100
	}

	// Determine verdict
	verdict := "SAFE"
	if riskScore >= 70 {
		verdict = "MALICIOUS"
	} else if riskScore >= 40 {
		verdict = "SUSPICIOUS"
	}

	return verdict, riskScore
}

func (s *scanService) buildResponse(result *models.ScanResult, fromCache bool) *ScanResponse {
	response := &ScanResponse{
		ID:          result.ID,
		OriginalURL: result.OriginalURL,
		FinalURL:    result.FinalURL,
		Verdict:     result.Verdict,
		RiskScore:   result.RiskScore,
		ScanCount:   result.ScanCount,
		FromCache:   fromCache,
		CreatedAt:   result.CreatedAt,
		UpdatedAt:   result.UpdatedAt,
	}

	// Convert JSONB to DTOs
	if result.VTData != nil {
		response.VTData = jsonbToVTResult(result.VTData)
	}
	if result.GSBData != nil {
		response.GSBData = jsonbToGSBResult(result.GSBData)
	}
	if result.TyposquattingCheck != nil {
		response.TyposquattingCheck = jsonbToTypoResult(result.TyposquattingCheck)
	}

	return response
}

func dtoToJSONB(data interface{}) datatypes.JSON {
	if data == nil {
		return nil
	}
	jsonData, _ := json.Marshal(data)
	return datatypes.JSON(jsonData)
}

func jsonbToVTResult(data datatypes.JSON) *dto.VirusTotalResult {
	if data == nil {
		return nil
	}
	var result dto.VirusTotalResult
	json.Unmarshal([]byte(data), &result)
	return &result
}

func jsonbToGSBResult(data datatypes.JSON) *dto.SafeBrowsingResult {
	if data == nil {
		return nil
	}
	var result dto.SafeBrowsingResult
	json.Unmarshal([]byte(data), &result)
	return &result
}

func jsonbToTypoResult(data datatypes.JSON) *dto.TyposquattingResult {
	if data == nil {
		return nil
	}
	var result dto.TyposquattingResult
	json.Unmarshal([]byte(data), &result)
	return &result
}

func (s *scanService) incrementScanCountAsync(scanID string) {
	go s.repo.IncrementScanCount(scanID)
}
