package service

import (
	"context"
	"fmt"
	"net/http"
	"time"
)

type RedirectService interface {
	UnfurlRedirects(ctx context.Context, url string, maxRedirects int) (string, error)
}

type redirectService struct {
	client *http.Client
}

func NewRedirectService() RedirectService {
	return &redirectService{
		client: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (s *redirectService) UnfurlRedirects(ctx context.Context, url string, maxRedirects int) (string, error) {
	currentURL := url
	redirectCount := 0

	for redirectCount < maxRedirects {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, currentURL, nil)
		if err != nil {
			return currentURL, fmt.Errorf("failed to create request: %w", err)
		}

		req.Header.Set("User-Agent", "ScamBuster/1.0 (Threat Intelligence Platform)")

		resp, err := s.client.Do(req)
		if err != nil {
			return currentURL, fmt.Errorf("request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode >= 300 && resp.StatusCode < 400 {
			location := resp.Header.Get("Location")
			if location == "" {
				return currentURL, nil
			}

			currentURL = location
			redirectCount++
		} else {
			return currentURL, nil
		}
	}

	if redirectCount >= maxRedirects {
		return currentURL, fmt.Errorf("max redirects (%d) exceeded", maxRedirects)
	}

	return currentURL, nil
}
