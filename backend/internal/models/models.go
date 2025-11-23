package models

import (
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
	"gorm.io/datatypes"
	"gorm.io/gorm"
)

type ValidInstitution struct {
	ID              string         `gorm:"primaryKey" json:"id"`
	Name            string         `gorm:"not null" json:"name"`
	OfficialDomains pq.StringArray `gorm:"type:text[]" json:"official_domains"`
	CreatedAt       time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt       time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
}

func (ValidInstitution) TableName() string {
	return "valid_institutions"
}

func (vi *ValidInstitution) BeforeCreate(tx *gorm.DB) error {
	if vi.ID == "" {
		vi.ID = uuid.New().String()
	}
	return nil
}

type ScanResult struct {
	ID                 string         `gorm:"primaryKey" json:"id"`
	OriginalURL        string         `gorm:"not null" json:"original_url"`
	FinalURL           string         `json:"final_url"`
	Verdict            string         `gorm:"default:'UNKNOWN'" json:"verdict"`
	RiskScore          int            `gorm:"default:0" json:"risk_score"`
	TyposquattingCheck datatypes.JSON `gorm:"type:jsonb" json:"typosquatting_check,omitempty"`
	VTData             datatypes.JSON `gorm:"type:jsonb" json:"vt_data,omitempty"`
	GSBData            datatypes.JSON `gorm:"type:jsonb" json:"gsb_data,omitempty"`
	ScanCount          int            `gorm:"default:1" json:"scan_count"`
	CreatedAt          time.Time      `gorm:"autoCreateTime" json:"created_at"`
	UpdatedAt          time.Time      `gorm:"autoUpdateTime" json:"updated_at"`
}

func (sr *ScanResult) BeforeCreate(tx *gorm.DB) error {
	log.Printf("DEBUG BeforeCreate: ID before generation: '%s'", sr.ID)
	if sr.ID == "" {
		sr.ID = uuid.New().String()
		log.Printf("DEBUG BeforeCreate: Generated new UUID: '%s'", sr.ID)
	} else {
		log.Printf("DEBUG BeforeCreate: Using existing ID: '%s'", sr.ID)
	}
	log.Printf("DEBUG BeforeCreate: Final ID: '%s'", sr.ID)
	return nil
}
