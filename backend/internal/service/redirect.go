package service

import (
	"context"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"strings"
	"time"

	"github.com/chromedp/chromedp"
)

type RedirectService interface {
	UnfurlRedirects(ctx context.Context, url string, maxRedirects int) (string, error)
}

type Browser struct {
	Name      string
	Version   string
	UserAgent string
	Platform  string
}

type redirectService struct {
	client   *http.Client
	browsers []Browser
	rng      *rand.Rand
}

func NewRedirectService() RedirectService {
	browsers := []Browser{
		{
			Name:      "Chrome",
			Version:   "142.0.0.0",
			UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36",
			Platform:  "macOS",
		},
		{
			Name:      "Chrome",
			Version:   "141.0.0.0",
			UserAgent: "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/141.0.0.0 Safari/537.36",
			Platform:  "Windows",
		},
		{
			Name:      "Firefox",
			Version:   "133.0",
			UserAgent: "Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15) Gecko/20100101 Firefox/133.0",
			Platform:  "macOS",
		},
	}

	jar, _ := cookiejar.New(nil)
	source := rand.NewSource(time.Now().UnixNano())

	return &redirectService{
		client: &http.Client{
			Timeout: 30 * time.Second,
			Jar:     jar,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
		browsers: browsers,
		rng:      rand.New(source),
	}
}

func (s *redirectService) UnfurlRedirects(ctx context.Context, inputURL string, maxRedirects int) (string, error) {
	log.Printf("Starting redirect check: %s", inputURL)

	currentURL := inputURL
	redirectCount := 0

	for redirectCount < maxRedirects {
		finalURL, found, err := s.checkRedirect(ctx, currentURL)
		if err != nil {
			log.Printf("JavaScript challenge detected, using headless browser...")
			headlessURL, headlessErr := s.solveWithHeadlessBrowser(ctx, currentURL)
			if headlessErr != nil {
				log.Printf("Headless browser failed: %v", headlessErr)
				return currentURL, fmt.Errorf("failed to solve JavaScript challenge: %w", headlessErr)
			}
			log.Printf("Challenge solved: %s", headlessURL)
			return headlessURL, nil
		}

		if !found {
			log.Printf("No redirect found. Final URL: %s", currentURL)
			return currentURL, nil
		}

		resolvedURL, err := s.resolveURL(currentURL, finalURL)
		if err != nil {
			return currentURL, fmt.Errorf("failed to resolve URL: %w", err)
		}

		log.Printf("Redirect: %s -> %s", currentURL, resolvedURL)
		currentURL = resolvedURL
		redirectCount++
	}

	return currentURL, fmt.Errorf("max redirects (%d) exceeded", maxRedirects)
}

func (s *redirectService) checkRedirect(ctx context.Context, targetURL string) (string, bool, error) {
	// Try different browsers
	for i, browser := range s.browsers {
		log.Printf("Trying browser %d/%d: %s", i+1, len(s.browsers), browser.Name)

		location, found, err := s.makeRequest(ctx, targetURL, browser)
		if err == nil {
			return location, found, nil
		}

		// If it's a JS challenge, return immediately to trigger headless browser
		if s.isJavaScriptChallenge(err) {
			return "", false, err
		}

		log.Printf("Browser %d failed: %v", i+1, err)

		// Add small delay between attempts
		if i < len(s.browsers)-1 {
			time.Sleep(time.Second)
		}
	}

	return "", false, fmt.Errorf("all browsers failed")
}

func (s *redirectService) makeRequest(ctx context.Context, targetURL string, browser Browser) (string, bool, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, targetURL, nil)
	if err != nil {
		return "", false, fmt.Errorf("failed to create request: %w", err)
	}

	s.setHeaders(req, browser)

	resp, err := s.client.Do(req)
	if err != nil {
		return "", false, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// Check for JavaScript challenges by reading response body
	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", false, fmt.Errorf("failed to read response: %w", err)
	}

	if s.detectJavaScriptChallenge(bodyBytes) {
		return "", false, fmt.Errorf("JavaScript challenge detected")
	}

	// Handle redirects
	if resp.StatusCode >= 300 && resp.StatusCode < 400 {
		location := resp.Header.Get("Location")
		if location == "" {
			return "", false, nil
		}
		return location, true, nil
	}

	if resp.StatusCode >= 200 && resp.StatusCode < 300 {
		return "", false, nil
	}

	return "", false, fmt.Errorf("HTTP %d", resp.StatusCode)
}

func (s *redirectService) setHeaders(req *http.Request, browser Browser) {
	req.Header.Set("User-Agent", browser.UserAgent)
	req.Header.Set("Accept", "text/html,application/xhtml+xml,application/xml;q=0.9,image/webp,*/*;q=0.8")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")
	req.Header.Set("Accept-Encoding", "gzip, deflate")
	req.Header.Set("DNT", "1")
	req.Header.Set("Connection", "keep-alive")
	req.Header.Set("Upgrade-Insecure-Requests", "1")
	req.Header.Set("Sec-Fetch-Dest", "document")
	req.Header.Set("Sec-Fetch-Mode", "navigate")
	req.Header.Set("Sec-Fetch-Site", "none")
	req.Header.Set("Sec-Fetch-User", "?1")

	// Add Chrome-specific headers
	if browser.Name == "Chrome" {
		majorVersion := strings.Split(browser.Version, ".")[0]
		req.Header.Set("Sec-Ch-Ua", fmt.Sprintf(`"Chromium";v="%s", "Google Chrome";v="%s", "Not_A Brand";v="99"`, majorVersion, majorVersion))
		req.Header.Set("Sec-Ch-Ua-Mobile", "?0")
		req.Header.Set("Sec-Ch-Ua-Platform", fmt.Sprintf(`"%s"`, browser.Platform))
	}
}

func (s *redirectService) detectJavaScriptChallenge(body []byte) bool {
	bodyStr := strings.ToLower(string(body))
	patterns := []string{
		"enable javascript and cookies to continue",
		"checking your browser before accessing",
		"ddos protection by cloudflare",
		"please enable javascript",
		"javascript is required",
		"cf-browser-verification",
		"challenge-platform",
	}

	for _, pattern := range patterns {
		if strings.Contains(bodyStr, pattern) {
			return true
		}
	}
	return false
}

func (s *redirectService) isJavaScriptChallenge(err error) bool {
	return strings.Contains(err.Error(), "JavaScript challenge detected")
}

func (s *redirectService) solveWithHeadlessBrowser(ctx context.Context, targetURL string) (string, error) {
	log.Printf("Launching headless browser for: %s", targetURL)

	timeoutCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()

	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.Flag("headless", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-extensions", true),
		chromedp.Flag("disable-web-security", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("no-sandbox", true),
		chromedp.UserAgent("Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/142.0.0.0 Safari/537.36"),
		chromedp.WindowSize(1920, 1080),
	)

	allocCtx, allocCancel := chromedp.NewExecAllocator(timeoutCtx, opts...)
	defer allocCancel()

	browserCtx, browserCancel := chromedp.NewContext(allocCtx)
	defer browserCancel()

	var finalURL string
	var pageTitle string

	err := chromedp.Run(browserCtx,
		chromedp.Navigate(targetURL),
		chromedp.Sleep(5*time.Second), // Wait for initial page load
		chromedp.ActionFunc(func(ctx context.Context) error {
			// Wait for challenge to resolve
			maxWait := 30 // 30 iterations * 2 seconds = 60 seconds max
			for i := 0; i < maxWait; i++ {
				var currentURL, title string

				err := chromedp.Run(ctx,
					chromedp.Evaluate("window.location.href", &currentURL),
					chromedp.Title(&title),
				)
				if err != nil {
					return err
				}

				titleLower := strings.ToLower(title)

				// Check if still on challenge page
				challengeKeywords := []string{"checking", "challenge", "cloudflare", "please wait", "loading"}
				isChallenge := false
				for _, keyword := range challengeKeywords {
					if strings.Contains(titleLower, keyword) {
						isChallenge = true
						break
					}
				}

				if !isChallenge && len(title) > 5 {
					finalURL = currentURL
					pageTitle = title
					log.Printf("Challenge resolved: %s", title)
					return nil
				}

				if i%5 == 0 { // Log every 10 seconds
					log.Printf("Waiting for challenge resolution... (%s)", title)
				}

				time.Sleep(2 * time.Second)
			}

			// Timeout reached, capture current state
			chromedp.Run(ctx,
				chromedp.Evaluate("window.location.href", &finalURL),
				chromedp.Title(&pageTitle),
			)

			return nil
		}),
	)

	if err != nil {
		return "", fmt.Errorf("headless browser error: %w", err)
	}

	if finalURL == "" {
		finalURL = targetURL
	}

	log.Printf("Headless browser completed: %s", finalURL)
	return finalURL, nil
}

func (s *redirectService) resolveURL(base, target string) (string, error) {
	baseURL, err := url.Parse(base)
	if err != nil {
		return target, err
	}

	targetURL, err := url.Parse(target)
	if err != nil {
		return target, err
	}

	return baseURL.ResolveReference(targetURL).String(), nil
}
