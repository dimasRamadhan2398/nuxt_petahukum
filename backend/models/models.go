package models

import "gorm.io/gorm"

type User struct {
	gorm.Model
	Name     string `json:"name"`
	Email    string `json:"email" gorm:"unique"`
	Password string `json:"-"` // Not exposed in JSON
}

type LegalRegulation struct {
	gorm.Model
	Title            string `json:"title"`
	Description      string `json:"description"`
	RegulationNumber string `json:"regulation_number"`
	Year             int    `json:"year"`
	DocumentLink     string `json:"document_link"`
	Bentuk           string `json:"bentuk"`
	TempatPenetapan  string `json:"tempat_penetapan"`
	TanggalPenetapan string `json:"tanggal_penetapan"`
	Status           string `json:"status"`
	FilePdf          string `json:"file_pdf"`
	FileTxt          string `json:"file_txt"`
}

type LegalCategory struct {
	gorm.Model
	Name        string `json:"name"`
	Description string `json:"description"`
}

type LegalTag struct {
	gorm.Model
	Name string `json:"name"`
}

type LegalArticle struct {
	gorm.Model
	Title           string         `json:"title"`
	Content         string         `json:"content"`
	Summary         string         `json:"summary"`
	CategoryID      uint           `json:"category_id"`
	Category        LegalCategory  `json:"category" gorm:"foreignKey:CategoryID"`
	SourceURL       string         `json:"source_url"`
	SourceSite      string         `json:"source_site"`
	IsScraped       bool           `json:"is_scraped"`
}

type SubscriptionPlan struct {
	gorm.Model
	Name        string  `json:"name"`
	Description string  `json:"description"`
	Price       float64 `json:"price"`
	SearchLimit int     `json:"search_limit"`
	Features    string  `json:"features"`
	IsActive    bool    `json:"is_active"`
}

type UserSubscription struct {
	gorm.Model
	UserID    uint             `json:"user_id"`
	User      User             `json:"user" gorm:"foreignKey:UserID"`
	PlanID    uint             `json:"plan_id"`
	Plan      SubscriptionPlan `json:"plan" gorm:"foreignKey:PlanID"`
	StartDate string           `json:"start_date"`
	EndDate   string           `json:"end_date"`
	IsActive  bool             `json:"is_active"`
}

type LegalVerdict struct {
	gorm.Model
	Title          string `json:"title"`
	Summary        string `json:"summary"`
	CaseNumber     string `json:"case_number"`
	Date           string `json:"date"`
	Judge          string `json:"judge"`
	VerdictDetails string `json:"verdict_details"`
	Court          string `json:"court"`
	Status         string `json:"status"`
	DocumentLink   string `json:"document_link"`
}

type LegalExpert struct {
	gorm.Model
	Name           string `json:"name"`
	Specialization string `json:"specialization"`
	Location       string `json:"location"`
	ContactInfo    string `json:"contact_info"`
	Bio            string `json:"bio"`
	Experience     int    `json:"experience"`
	Rating         float64`json:"rating"`
	PhotoUrl       string `json:"photo_url"`
}
