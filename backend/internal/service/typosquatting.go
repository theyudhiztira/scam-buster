package service

import (
	"context"
	"regexp"
	"strings"

	"github.com/scam-buster/backend/internal/models"
	"github.com/scam-buster/backend/internal/repository"
	"github.com/scam-buster/backend/internal/utils"
)

const (
	SimilarityThresholdHigh   = 0.85
	SimilarityThresholdMedium = 0.70
)

var (
	suspiciousTLDs = map[string]int{
		".xyz":        40,
		".top":        40,
		".loan":       50,
		".win":        45,
		".review":     35,
		".click":      40,
		".country":    35,
		".stream":     40,
		".download":   45,
		".bid":        45,
		".gq":         50,
		".ml":         50,
		".ga":         50,
		".cf":         50,
		".tk":         50,
		".racing":     45,
		".science":    35,
		".work":       30,
		".party":      40,
		".accountant": 45,
		".date":       40,
		".faith":      40,
		".cricket":    40,
		".kim":        35,
		".men":        40,
		".trade":      40,
		".webcam":     45,
	}

	phishingKeywords = []string{
		"secure", "verify", "login", "account", "auth", "confirm", "update", "billing",
	}

	numberLetterMixPattern  = regexp.MustCompile(`[a-z]+\d+|(\d+[a-z]+)+`)
	excessiveHyphensPattern = regexp.MustCompile(`-{2,}`)
	homoglyphPattern        = regexp.MustCompile(`[0o1il]{3,}`)
)

type TyposquattingResult struct {
	IsSuspicious       bool                     `json:"is_suspicious"`
	MatchedInstitution *models.ValidInstitution `json:"matched_institution,omitempty"`
	SimilarityScore    float64                  `json:"similarity_score"`
	Domain             string                   `json:"domain"`
	Reason             string                   `json:"reason,omitempty"`
	RiskFactors        []string                 `json:"risk_factors,omitempty"`
	DomainRiskScore    int                      `json:"domain_risk_score"`
}

type TyposquattingService interface {
	CheckTyposquatting(ctx context.Context, domain string) (*TyposquattingResult, error)
}

type typosquattingService struct {
	repo repository.Repository
}

func NewTyposquattingService(repo repository.Repository) TyposquattingService {
	return &typosquattingService{repo: repo}
}

func (s *typosquattingService) CheckTyposquatting(ctx context.Context, domain string) (*TyposquattingResult, error) {
	institutions, err := s.repo.GetAllValidInstitutions(ctx)
	if err != nil {
		return nil, err
	}

	domain = strings.ToLower(domain)
	domain = strings.TrimPrefix(domain, "www.")

	result := &TyposquattingResult{
		Domain:          domain,
		IsSuspicious:    false,
		SimilarityScore: 0.0,
		RiskFactors:     []string{},
		DomainRiskScore: 0,
	}

	domainParts := strings.Split(domain, ".")
	if len(domainParts) < 2 {
		result.RiskFactors = append(result.RiskFactors, "Invalid domain format")
		result.DomainRiskScore += 20
		result.IsSuspicious = true
		result.Reason = "Invalid or malformed domain"
		return result, nil
	}

	baseDomain := extractBaseDomain(domain)
	domainName := strings.Join(domainParts[:len(domainParts)-1], ".")
	tld := "." + domainParts[len(domainParts)-1]

	var bestMatch *models.ValidInstitution
	var bestScore float64

	for i := range institutions {
		institution := &institutions[i]
		for _, officialDomain := range institution.OfficialDomains {
			officialDomain = strings.ToLower(officialDomain)
			officialDomain = strings.TrimPrefix(officialDomain, "www.")

			if domain == officialDomain {
				result.IsSuspicious = false
				result.MatchedInstitution = institution
				result.SimilarityScore = 1.0
				result.Reason = "Exact match with legitimate institution"
				result.DomainRiskScore = 0
				return result, nil
			}

			if baseDomain == officialDomain {
				result.IsSuspicious = false
				result.MatchedInstitution = institution
				result.SimilarityScore = 1.0
				result.Reason = "Subdomain of legitimate institution"
				result.DomainRiskScore = 0
				return result, nil
			}

			similarity := utils.CalculateSimilarity(domain, officialDomain)

			if similarity > bestScore {
				bestScore = similarity
				bestMatch = institution
			}
		}
	}

	result.SimilarityScore = bestScore
	result.MatchedInstitution = bestMatch

	if bestScore >= SimilarityThresholdHigh && bestScore < 1.0 {
		result.IsSuspicious = true
		result.DomainRiskScore += 50
		result.Reason = "High similarity to legitimate domain - potential typosquatting"
		result.RiskFactors = append(result.RiskFactors, "High similarity to known institution")
	} else if bestScore >= SimilarityThresholdMedium {
		result.IsSuspicious = true
		result.DomainRiskScore += 30
		result.Reason = "Medium similarity to legitimate domain - investigate further"
		result.RiskFactors = append(result.RiskFactors, "Medium similarity to known institution")
	}

	tldRisk := s.checkTLDReputation(tld)
	if tldRisk > 0 {
		result.IsSuspicious = true
		result.DomainRiskScore += tldRisk
		result.RiskFactors = append(result.RiskFactors, "Suspicious or free TLD: "+tld)
		if result.Reason == "" {
			result.Reason = "Domain uses suspicious TLD commonly associated with scams"
		}
	}

	patternRisk, patternReasons := s.checkSuspiciousPatterns(domainName)
	if patternRisk > 0 {
		result.IsSuspicious = true
		result.DomainRiskScore += patternRisk
		result.RiskFactors = append(result.RiskFactors, patternReasons...)
		if result.Reason == "" && len(patternReasons) > 0 {
			result.Reason = patternReasons[0]
		}
	}

	if result.DomainRiskScore > 100 {
		result.DomainRiskScore = 100
	}

	return result, nil
}

func (s *typosquattingService) checkTLDReputation(tld string) int {
	if score, exists := suspiciousTLDs[tld]; exists {
		return score
	}

	freeTLDs := []string{".tk", ".ml", ".ga", ".cf", ".gq"}
	for _, freeTLD := range freeTLDs {
		if tld == freeTLD {
			return 50
		}
	}

	return 0
}

func (s *typosquattingService) checkSuspiciousPatterns(domainName string) (int, []string) {
	riskScore := 0
	reasons := []string{}

	if numberLetterMixPattern.MatchString(domainName) {
		riskScore += 15
		reasons = append(reasons, "Contains unusual letter-number combinations")
	}

	if excessiveHyphensPattern.MatchString(domainName) {
		riskScore += 20
		reasons = append(reasons, "Contains excessive hyphens (common in phishing)")
	}

	if homoglyphPattern.MatchString(domainName) {
		riskScore += 25
		reasons = append(reasons, "Contains potential homoglyph characters (lookalike substitution)")
	}

	for _, word := range phishingKeywords {
		if strings.Contains(domainName, word) {
			riskScore += 20
			reasons = append(reasons, "Contains suspicious keyword often used in phishing: "+word)
			break
		}
	}

	if len(domainName) > 30 {
		riskScore += 10
		reasons = append(reasons, "Unusually long domain name")
	}

	hyphenCount := strings.Count(domainName, "-")
	if hyphenCount >= 3 {
		riskScore += 15
		reasons = append(reasons, "Multiple hyphens in domain (common phishing tactic)")
	}

	return riskScore, reasons
}

func containsAnyKeyword(text string, keywords []string) bool {
	for _, keyword := range keywords {
		if strings.Contains(text, keyword) {
			return true
		}
	}
	return false
}

func extractBaseDomain(domain string) string {
	parts := strings.Split(domain, ".")
	if len(parts) < 2 {
		return domain
	}

	if len(parts) == 2 {
		return domain
	}

	twoPartTLDs := map[string]bool{
		"co.id": true, "ac.id": true, "or.id": true, "go.id": true,
		"co.uk": true, "ac.uk": true, "org.uk": true,
		"com.au": true, "net.au": true, "org.au": true,
		"co.jp": true, "ne.jp": true, "or.jp": true,
		"com.sg": true, "edu.sg": true, "gov.sg": true,
		"com.my": true, "net.my": true, "org.my": true,
	}

	if len(parts) >= 3 {
		possibleTLD := strings.Join(parts[len(parts)-2:], ".")
		if twoPartTLDs[possibleTLD] {
			if len(parts) == 3 {
				return domain
			}
			return strings.Join(parts[len(parts)-3:], ".")
		}
	}

	return strings.Join(parts[len(parts)-2:], ".")
}
