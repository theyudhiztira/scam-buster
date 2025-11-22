package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"strings"
)

func NormalizeURL(rawURL string) (string, error) {
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	parsedURL.Host = strings.ToLower(parsedURL.Host)
	parsedURL.Host = strings.TrimPrefix(parsedURL.Host, "www.")

	parsedURL.RawQuery = ""

	parsedURL.Fragment = ""

	normalized := parsedURL.String()
	normalized = strings.TrimSuffix(normalized, "/")

	return normalized, nil
}

func HashURL(normalizedURL string) string {
	hash := sha256.Sum256([]byte(normalizedURL))
	return hex.EncodeToString(hash[:])
}

func ExtractDomain(rawURL string) (string, error) {
	if !strings.HasPrefix(rawURL, "http://") && !strings.HasPrefix(rawURL, "https://") {
		rawURL = "https://" + rawURL
	}

	parsedURL, err := url.Parse(rawURL)
	if err != nil {
		return "", err
	}

	domain := strings.ToLower(parsedURL.Host)
	domain = strings.TrimPrefix(domain, "www.")

	return domain, nil
}
