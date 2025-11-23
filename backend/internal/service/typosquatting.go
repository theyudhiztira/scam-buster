package service

import (
	"log"
	"regexp"
	"strings"

	"github.com/scam-buster/backend/internal/dto"
	"github.com/scam-buster/backend/internal/models"
	"github.com/scam-buster/backend/internal/repository"
	"github.com/scam-buster/backend/internal/utils"
)

const (
	SimilarityThresholdHigh   = 0.85
	SimilarityThresholdMedium = 0.70
)

var (
	urlShorteners = map[string]bool{
		"bit.ly":      true,
		"tinyurl.com": true,
		"t.co":        true,
		"goo.gl":      true,
		"short.link":  true,
		"tiny.cc":     true,
		"cutt.ly":     true,
		"short.io":    true,
	}

	suspiciousTLDs = map[string]int{
		".xyz":    40,
		".top":    40,
		".loan":   50,
		".win":    45,
		".click":  40,
		".stream": 40,
		".bid":    45,
		".gq":     50,
		".ml":     50,
		".ga":     50,
		".cf":     50,
		".tk":     50,
		".work":   30,
		".party":  40,
		".date":   40,
		".men":    40,
		".trade":  40,
		".webcam": 45,
	}

	phishingKeywords = []string{
		"secure", "verify", "login", "account", "auth", "confirm", "update", "billing",
	}

	numberLetterMixPattern  = regexp.MustCompile(`[a-z]+\d+|(\d+[a-z]+)+`)
	excessiveHyphensPattern = regexp.MustCompile(`-{2,}`)
	homoglyphPattern        = regexp.MustCompile(`[0o1il]{3,}`)
)

type TyposquattingService interface {
	CheckTyposquatting(url string) (*dto.TyposquattingResult, error)
}

type typosquattingService struct {
	repo repository.Repository
}

func NewTyposquattingService(repo repository.Repository) TyposquattingService {
	return &typosquattingService{repo: repo}
}

func (s *typosquattingService) CheckTyposquatting(url string) (*dto.TyposquattingResult, error) {
	domain := s.extractDomain(url)
	log.Printf("Checking typosquatting for: %s", domain)

	institutions, err := s.repo.GetAllValidInstitutions()
	if err != nil {
		return nil, err
	}

	result := &dto.TyposquattingResult{
		Domain:          domain,
		IsSuspicious:    false,
		SimilarityScore: 0.0,
		RiskFactors:     []string{},
		DomainRiskScore: 0,
	}

	// Check for exact matches first
	bestMatch, bestScore := s.findBestMatch(domain, institutions)
	result.SimilarityScore = bestScore

	if bestScore == 1.0 {
		result.MatchedInstitution = bestMatch
		result.Reason = "Legitimate institution domain"
		return result, nil
	}

	if bestScore >= 0.8 {
		result.MatchedInstitution = bestMatch
	}

	// Check for URL shorteners
	if urlShorteners[domain] {
		result.IsSuspicious = true
		result.DomainRiskScore += 20
		result.RiskFactors = append(result.RiskFactors, "URL shortener")
		result.Reason = "URL shortener requires destination verification"
	}

	// Check similarity for typosquatting
	if bestScore >= SimilarityThresholdHigh && bestScore < 1.0 {
		result.IsSuspicious = true
		result.DomainRiskScore += 50
		result.Reason = "High similarity to legitimate domain"
		result.RiskFactors = append(result.RiskFactors, "potential typosquatting")
	} else if bestScore >= SimilarityThresholdMedium {
		result.IsSuspicious = true
		result.DomainRiskScore += 30
		result.Reason = "Medium similarity to legitimate domain"
		result.RiskFactors = append(result.RiskFactors, "suspicious similarity")
	}

	// Check TLD reputation
	tld := s.extractTLD(domain)
	if tldRisk := s.getTLDRisk(tld); tldRisk > 0 {
		result.IsSuspicious = true
		result.DomainRiskScore += tldRisk
		result.RiskFactors = append(result.RiskFactors, "suspicious TLD: "+tld)
		if result.Reason == "" {
			result.Reason = "Uses suspicious TLD"
		}
	}

	// Check suspicious patterns
	if patternRisk, patterns := s.checkPatterns(domain); patternRisk > 0 {
		result.IsSuspicious = true
		result.DomainRiskScore += patternRisk
		result.RiskFactors = append(result.RiskFactors, patterns...)
		if result.Reason == "" && len(patterns) > 0 {
			result.Reason = patterns[0]
		}
	}

	// Cap risk score
	if result.DomainRiskScore > 100 {
		result.DomainRiskScore = 100
	}

	log.Printf("Typosquatting result: suspicious=%t, risk=%d, similarity=%.2f",
		result.IsSuspicious, result.DomainRiskScore, result.SimilarityScore)

	return result, nil
}

func (s *typosquattingService) extractDomain(url string) string {
	domain := strings.ToLower(url)

	// Remove protocol
	if strings.HasPrefix(domain, "http://") {
		domain = domain[7:]
	} else if strings.HasPrefix(domain, "https://") {
		domain = domain[8:]
	}

	// Remove www prefix
	domain = strings.TrimPrefix(domain, "www.")

	// Remove path and query parameters
	if idx := strings.Index(domain, "/"); idx != -1 {
		domain = domain[:idx]
	}
	if idx := strings.Index(domain, "?"); idx != -1 {
		domain = domain[:idx]
	}

	return domain
}

func (s *typosquattingService) findBestMatch(domain string, institutions []models.ValidInstitution) (*models.ValidInstitution, float64) {
	var bestMatch *models.ValidInstitution
	var bestScore float64

	for i := range institutions {
		institution := &institutions[i]

		for _, officialDomain := range institution.OfficialDomains {
			officialDomain = strings.ToLower(officialDomain)
			officialDomain = strings.TrimPrefix(officialDomain, "www.")

			// Exact match
			if domain == officialDomain {
				return institution, 1.0
			}

			// Subdomain match
			if s.isSubdomain(domain, officialDomain) {
				return institution, 1.0
			}

			// Similarity check
			similarity := utils.CalculateSimilarity(domain, officialDomain)
			if similarity > bestScore {
				bestScore = similarity
				bestMatch = institution
			}
		}
	}

	return bestMatch, bestScore
}

func (s *typosquattingService) isSubdomain(domain, baseDomain string) bool {
	return strings.HasSuffix(domain, "."+baseDomain)
}

func (s *typosquattingService) extractTLD(domain string) string {
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return ""
	}
	return "." + parts[len(parts)-1]
}

func (s *typosquattingService) getTLDRisk(tld string) int {
	if score, exists := suspiciousTLDs[tld]; exists {
		return score
	}
	return 0
}

func (s *typosquattingService) checkPatterns(domain string) (int, []string) {
	riskScore := 0
	reasons := []string{}

	// Extract domain name without TLD
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return 0, reasons
	}
	domainName := strings.Join(parts[:len(parts)-1], ".")

	if numberLetterMixPattern.MatchString(domainName) {
		riskScore += 15
		reasons = append(reasons, "unusual letter-number mix")
	}

	if excessiveHyphensPattern.MatchString(domainName) {
		riskScore += 20
		reasons = append(reasons, "excessive hyphens")
	}

	if homoglyphPattern.MatchString(domainName) {
		riskScore += 25
		reasons = append(reasons, "potential character substitution")
	}

	for _, word := range phishingKeywords {
		if strings.Contains(domainName, word) {
			riskScore += 20
			reasons = append(reasons, "contains phishing keyword: "+word)
			break
		}
	}

	if len(domainName) > 30 {
		riskScore += 10
		reasons = append(reasons, "unusually long domain")
	}

	if strings.Count(domainName, "-") >= 3 {
		riskScore += 15
		reasons = append(reasons, "multiple hyphens")
	}

	return riskScore, reasons
}
