package service

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/scam-buster/backend/internal/dto"
	"github.com/scam-buster/backend/internal/models"
	"github.com/scam-buster/backend/internal/repository"
	"github.com/scam-buster/backend/internal/utils"
	"gorm.io/gorm"
)

type ScanRequest struct {
	URL string `json:"url" validate:"required,url"`
}

type ScanResponse struct {
	ID                 uuid.UUID                     `json:"id"`
	OriginalURL        string                        `json:"original_url"`
	FinalURL           string                        `json:"final_url"`
	Verdict            models.VerdictType            `json:"verdict"`
	RiskScore          int                           `json:"risk_score"`
	ScanCount          int                           `json:"scan_count"`
	TyposquattingCheck *TyposquattingResult          `json:"typosquatting_check,omitempty"`
	VTData             *dto.VirusTotalResult         `json:"vt_data,omitempty"`
	GSBData            *dto.GoogleSafeBrowsingResult `json:"gsb_data,omitempty"`
	FromCache          bool                          `json:"from_cache"`
	CreatedAt          time.Time                     `json:"created_at"`
	UpdatedAt          time.Time                     `json:"updated_at"`
}

type ScanService interface {
	ScanURL(ctx context.Context, req *ScanRequest) (*ScanResponse, error)
}

type scanService struct {
	repo          repository.Repository
	typosquatting TyposquattingService
	redirect      RedirectService
	virusTotal    VirusTotalService
	safeBrowsing  GoogleSafeBrowsingService
	cacheTTLHours int
	maxRedirects  int
}

type ScanServiceConfig struct {
	Repo                 repository.Repository
	TyposquattingService TyposquattingService
	RedirectService      RedirectService
	VirusTotalService    VirusTotalService
	SafeBrowsingService  GoogleSafeBrowsingService
	CacheTTLHours        int
	MaxRedirects         int
}

func NewScanService(config *ScanServiceConfig) ScanService {
	if config.CacheTTLHours == 0 {
		config.CacheTTLHours = 24
	}
	if config.MaxRedirects == 0 {
		config.MaxRedirects = 10
	}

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
	normalizedURL, err := utils.NormalizeURL(req.URL)
	if err != nil {
		return nil, fmt.Errorf("failed to normalize URL: %w", err)
	}

	urlHash := utils.HashURL(normalizedURL)

	cachedResult, err := s.checkCache(ctx, urlHash)
	if err != nil && err != gorm.ErrRecordNotFound {
		return nil, fmt.Errorf("cache lookup failed: %w", err)
	}

	if cachedResult != nil {
		go s.incrementScanCountAsync(urlHash)

		return s.buildResponse(cachedResult, true), nil
	}

	liveResult, err := s.performLiveScan(ctx, normalizedURL, urlHash)
	if err != nil {
		return nil, fmt.Errorf("live scan failed: %w", err)
	}

	return s.buildResponse(liveResult, false), nil
}

func (s *scanService) checkCache(ctx context.Context, urlHash string) (*models.ScanResult, error) {
	result, err := s.repo.GetScanResultByHash(ctx, urlHash)
	if err != nil {
		return nil, err
	}

	cutoffTime := time.Now().Add(-time.Duration(s.cacheTTLHours) * time.Hour)
	if result.UpdatedAt.Before(cutoffTime) {
		return nil, gorm.ErrRecordNotFound
	}

	return result, nil
}

func (s *scanService) performLiveScan(ctx context.Context, normalizedURL, urlHash string) (*models.ScanResult, error) {
	finalURL, err := s.redirect.UnfurlRedirects(ctx, normalizedURL, s.maxRedirects)
	if err != nil {
		finalURL = normalizedURL
	}

	domain, err := utils.ExtractDomain(finalURL)
	if err != nil {
		return nil, fmt.Errorf("failed to extract domain: %w", err)
	}

	typoCheck, err := s.typosquatting.CheckTyposquatting(ctx, domain)
	if err != nil {
		return nil, fmt.Errorf("typosquatting check failed: %w", err)
	}

	type apiResults struct {
		mu      sync.Mutex
		vtData  *dto.VirusTotalResult
		gsbData *dto.GoogleSafeBrowsingResult
	}

	results := &apiResults{}
	var wg sync.WaitGroup
	wg.Add(2)

	go func() {
		defer wg.Done()
		data, err := s.virusTotal.ScanURL(ctx, finalURL)
		results.mu.Lock()
		defer results.mu.Unlock()
		if err != nil {
			results.vtData = &dto.VirusTotalResult{
				Status: "error",
				Error:  err.Error(),
			}
		} else {
			results.vtData = data
		}
	}()

	go func() {
		defer wg.Done()
		data, err := s.safeBrowsing.CheckURL(ctx, finalURL)
		results.mu.Lock()
		defer results.mu.Unlock()
		if err != nil {
			results.gsbData = &dto.GoogleSafeBrowsingResult{
				Status: "error",
				Error:  err.Error(),
			}
		} else {
			results.gsbData = data
		}
	}()

	wg.Wait()

	wasRedirected := normalizedURL != finalURL
	verdict, riskScore := s.calculateVerdict(typoCheck, results.vtData, results.gsbData, wasRedirected)

	result := &models.ScanResult{
		ID:                uuid.New(),
		URLHash:           urlHash,
		OriginalURL:       normalizedURL,
		FinalURL:          finalURL,
		Verdict:           verdict,
		RiskScore:         riskScore,
		TyposquattingData: dtoToJSONB(typoCheck),
		VTData:            dtoToJSONB(results.vtData),
		GSBData:           dtoToJSONB(results.gsbData),
		ScanCount:         1,
	}

	if err := s.repo.CreateScanResult(ctx, result); err != nil {
		return nil, fmt.Errorf("failed to save scan result: %w", err)
	}

	return result, nil
}

func (s *scanService) calculateVerdict(typoCheck *TyposquattingResult, vtData *dto.VirusTotalResult, gsbData *dto.GoogleSafeBrowsingResult, wasRedirected bool) (models.VerdictType, int) {
	riskScore := 0
	verdict := models.VerdictUnknown

	if typoCheck != nil {
		riskScore += typoCheck.DomainRiskScore

		if typoCheck.IsSuspicious {
			if typoCheck.SimilarityScore >= SimilarityThresholdHigh {
				riskScore += 50
			} else if typoCheck.SimilarityScore >= SimilarityThresholdMedium {
				riskScore += 30
			} else if typoCheck.SimilarityScore > 0 {
				riskScore += 15
			}
		}
	}

	if wasRedirected {
		riskScore += 10
	}

	if vtData != nil && vtData.Status == "completed" {
		if vtData.Positives > 0 {
			riskScore += vtData.Malicious * 5
			riskScore += vtData.Suspicious * 3

			if vtData.Malicious >= 10 {
				riskScore += 40
			} else if vtData.Malicious >= 5 {
				riskScore += 30
			} else if vtData.Malicious >= 1 {
				riskScore += 20
			}

			if len(vtData.PositiveEngines) > 0 {
				riskScore += 15
			}
		}
	}

	if gsbData != nil && gsbData.Status == "completed" {
		if !gsbData.IsSafe {
			if len(gsbData.Threats) > 0 {
				for _, threat := range gsbData.Threats {
					switch threat {
					case "MALWARE":
						riskScore += 40
					case "SOCIAL_ENGINEERING":
						riskScore += 70
					case "UNWANTED_SOFTWARE":
						riskScore += 30
					case "POTENTIALLY_HARMFUL_APPLICATION":
						riskScore += 25
					default:
						riskScore += 20
					}
				}
			} else {
				riskScore += 35
			}
		}
	}

	if typoCheck != nil && typoCheck.SimilarityScore == 1.0 && typoCheck.DomainRiskScore == 0 {
		verdict = models.VerdictSafe
		if wasRedirected {
			riskScore = 0
		}
	} else if riskScore >= 70 {
		verdict = models.VerdictMalicious
	} else if riskScore >= 40 {
		verdict = models.VerdictSuspicious
	} else if riskScore >= 20 {
		verdict = models.VerdictUnknown
	} else if riskScore > 0 && riskScore < 20 {
		verdict = models.VerdictUnknown
	}

	if riskScore > 100 {
		riskScore = 100
	}

	return verdict, riskScore
}

func (s *scanService) buildResponse(result *models.ScanResult, fromCache bool) *ScanResponse {
	var vtData *dto.VirusTotalResult
	var gsbData *dto.GoogleSafeBrowsingResult
	var typoData *TyposquattingResult

	if result.VTData != nil {
		vtData = jsonbToVTResult(result.VTData)
	}

	if result.GSBData != nil {
		gsbData = jsonbToGSBResult(result.GSBData)
	}

	if result.TyposquattingData != nil {
		typoData = jsonbToTypoResult(result.TyposquattingData)
	}

	return &ScanResponse{
		ID:                 result.ID,
		OriginalURL:        result.OriginalURL,
		FinalURL:           result.FinalURL,
		Verdict:            result.Verdict,
		RiskScore:          result.RiskScore,
		ScanCount:          result.ScanCount,
		TyposquattingCheck: typoData,
		VTData:             vtData,
		GSBData:            gsbData,
		FromCache:          fromCache,
		CreatedAt:          result.CreatedAt,
		UpdatedAt:          result.UpdatedAt,
	}
}

func dtoToJSONB(v interface{}) models.JSONB {
	if v == nil {
		return nil
	}
	data, _ := json.Marshal(v)
	var result models.JSONB
	json.Unmarshal(data, &result)
	return result
}

func jsonbToVTResult(j models.JSONB) *dto.VirusTotalResult {
	if j == nil {
		return nil
	}
	data, _ := json.Marshal(j)
	var result dto.VirusTotalResult
	json.Unmarshal(data, &result)
	return &result
}

func jsonbToGSBResult(jsonb models.JSONB) *dto.GoogleSafeBrowsingResult {
	if jsonb == nil {
		return nil
	}
	data, _ := json.Marshal(jsonb)
	var result dto.GoogleSafeBrowsingResult
	json.Unmarshal(data, &result)
	return &result
}

func jsonbToTypoResult(jsonb models.JSONB) *TyposquattingResult {
	if jsonb == nil {
		return nil
	}
	data, _ := json.Marshal(jsonb)
	var result TyposquattingResult
	json.Unmarshal(data, &result)
	return &result
}

func (s *scanService) incrementScanCountAsync(urlHash string) {
	ctx := context.Background()
	_ = s.repo.IncrementScanCount(ctx, urlHash)
}
