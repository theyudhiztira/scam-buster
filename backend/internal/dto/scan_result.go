package dto

type VirusTotalResult struct {
	Status          string            `json:"status"`
	URL             string            `json:"url,omitempty"`
	ScanID          string            `json:"scan_id,omitempty"`
	Positives       int               `json:"positives,omitempty"`
	Total           int               `json:"total,omitempty"`
	Malicious       int               `json:"malicious,omitempty"`
	Suspicious      int               `json:"suspicious,omitempty"`
	Harmless        int               `json:"harmless,omitempty"`
	Undetected      int               `json:"undetected,omitempty"`
	Timeout         int               `json:"timeout,omitempty"`
	ScanDate        string            `json:"scan_date,omitempty"`
	FirstSubmission string            `json:"first_submission,omitempty"`
	TimesSubmitted  int               `json:"times_submitted,omitempty"`
	Reputation      int               `json:"reputation,omitempty"`
	PositiveEngines []string          `json:"positive_engines,omitempty"`
	Categories      map[string]string `json:"categories,omitempty"`
	Permalink       string            `json:"permalink,omitempty"`
	Reason          string            `json:"reason,omitempty"`
	Message         string            `json:"message,omitempty"`
	Error           string            `json:"error,omitempty"`
}

type GoogleSafeBrowsingResult struct {
	Status        string            `json:"status"`
	IsSafe        bool              `json:"is_safe,omitempty"`
	URL           string            `json:"url,omitempty"`
	Threats       []string          `json:"threats,omitempty"`
	ThreatCount   int               `json:"threat_count,omitempty"`
	ThreatDetails []GSBThreatDetail `json:"threat_details,omitempty"`
	CheckedAt     string            `json:"checked_at,omitempty"`
	Reason        string            `json:"reason,omitempty"`
	Error         string            `json:"error,omitempty"`
}

type GSBThreatDetail struct {
	ThreatType    string            `json:"threat_type"`
	Platform      string            `json:"platform"`
	EntryType     string            `json:"entry_type"`
	CacheDuration string            `json:"cache_duration"`
	Metadata      map[string]string `json:"metadata,omitempty"`
}
