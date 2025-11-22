package models

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type VerdictType string

const (
	VerdictSafe       VerdictType = "SAFE"
	VerdictSuspicious VerdictType = "SUSPICIOUS"
	VerdictMalicious  VerdictType = "MALICIOUS"
	VerdictUnknown    VerdictType = "UNKNOWN"
)

func (v *VerdictType) Scan(value interface{}) error {
	*v = VerdictType(value.(string))
	return nil
}

func (v VerdictType) Value() (driver.Value, error) {
	return string(v), nil
}

type ValidInstitution struct {
	ID              uuid.UUID      `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	Name            string         `gorm:"type:varchar(255);not null" json:"name"`
	OfficialDomains pq.StringArray `gorm:"type:text[]" json:"official_domains"`
	LogoURL         string         `gorm:"type:text" json:"logo_url,omitempty"`
	CreatedAt       time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
}

func (ValidInstitution) TableName() string {
	return "valid_institutions"
}

type ScanResult struct {
	ID                uuid.UUID   `gorm:"type:uuid;primaryKey;default:uuid_generate_v4()" json:"id"`
	URLHash           string      `gorm:"type:varchar(64);uniqueIndex;not null" json:"url_hash"`
	OriginalURL       string      `gorm:"type:text;not null" json:"original_url"`
	FinalURL          string      `gorm:"type:text" json:"final_url,omitempty"`
	Verdict           VerdictType `gorm:"type:verdict_type;default:'UNKNOWN'" json:"verdict"`
	RiskScore         int         `gorm:"type:integer;default:0;check:risk_score >= 0 AND risk_score <= 100" json:"risk_score"`
	TyposquattingData JSONB       `gorm:"type:jsonb" json:"typosquatting_data,omitempty"`
	VTData            JSONB       `gorm:"type:jsonb" json:"vt_data,omitempty"`
	GSBData           JSONB       `gorm:"type:jsonb" json:"gsb_data,omitempty"`
	ScanCount         int         `gorm:"type:integer;default:1" json:"scan_count"`
	CreatedAt         time.Time   `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt         time.Time   `gorm:"autoUpdateTime" json:"updated_at"`
}

func (ScanResult) TableName() string {
	return "scan_results"
}

type JSONB map[string]interface{}

func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = make(JSONB)
		return nil
	}

	bytes, ok := value.([]byte)
	if !ok {
		*j = make(JSONB)
		return nil
	}

	if len(bytes) == 0 {
		*j = make(JSONB)
		return nil
	}

	result := make(JSONB)
	if err := json.Unmarshal(bytes, &result); err != nil {
		return err
	}

	*j = result
	return nil
}
