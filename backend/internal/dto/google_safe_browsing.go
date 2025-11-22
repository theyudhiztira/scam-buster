package dto

type GoogleSafeBrowsingRequest struct {
	Client     GSBClient     `json:"client"`
	ThreatInfo GSBThreatInfo `json:"threatInfo"`
}

type GSBClient struct {
	ClientID      string `json:"clientId"`
	ClientVersion string `json:"clientVersion"`
}

type GSBThreatInfo struct {
	ThreatTypes      []string    `json:"threatTypes"`
	PlatformTypes    []string    `json:"platformTypes"`
	ThreatEntryTypes []string    `json:"threatEntryTypes"`
	ThreatEntries    []GSBThreat `json:"threatEntries"`
}

type GSBThreat struct {
	URL string `json:"url"`
}

type GoogleSafeBrowsingResponse struct {
	Matches []GSBMatch `json:"matches"`
}

type GSBMatch struct {
	ThreatType          string      `json:"threatType"`
	PlatformType        string      `json:"platformType"`
	ThreatEntryType     string      `json:"threatEntryType"`
	Threat              GSBThreat   `json:"threat"`
	ThreatEntryMetadata GSBMetadata `json:"threatEntryMetadata"`
	CacheDuration       string      `json:"cacheDuration"`
}

type GSBMetadata struct {
	Entries []GSBMetadataEntry `json:"entries"`
}

type GSBMetadataEntry struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

const (
	GSBThreatTypeMalware               = "MALWARE"
	GSBThreatTypeSocialEngineering     = "SOCIAL_ENGINEERING"
	GSBThreatTypeUnwantedSoftware      = "UNWANTED_SOFTWARE"
	GSBThreatTypePotentiallyHarmfulApp = "POTENTIALLY_HARMFUL_APPLICATION"
	GSBPlatformTypeAny                 = "ANY_PLATFORM"
	GSBPlatformTypeWindows             = "WINDOWS"
	GSBPlatformTypeLinux               = "LINUX"
	GSBPlatformTypeMac                 = "OSX"
	GSBPlatformTypeAndroid             = "ANDROID"
	GSBPlatformTypeIOS                 = "IOS"
	GSBThreatEntryTypeURL              = "URL"
)
