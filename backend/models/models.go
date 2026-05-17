package models

import "gorm.io/gorm"

type LegalRegulation struct {
	gorm.Model
	Title            string `json:"title"`
	Description      string `json:"description"`
	RegulationNumber string `json:"regulation_number"`
	Year             int    `json:"year"`
	DocumentLink     string `json:"document_link"`
}

type LegalVerdict struct {
	gorm.Model
	Title          string `json:"title"`
	Summary        string `json:"summary"`
	CaseNumber     string `json:"case_number"`
	Date           string `json:"date"`
	Judge          string `json:"judge"`
	VerdictDetails string `json:"verdict_details"`
}

type LegalExpert struct {
	gorm.Model
	Name           string `json:"name"`
	Specialization string `json:"specialization"`
	Location       string `json:"location"`
	ContactInfo    string `json:"contact_info"`
	Bio            string `json:"bio"`
}
