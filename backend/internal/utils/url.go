package utils

import (
	"net/url"
	"strings"
)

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
