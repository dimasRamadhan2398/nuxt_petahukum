package scraper

import (
	"encoding/base64"
	"log"

	"gorm.io/gorm"
	"petahukum-backend/database"
	"petahukum-backend/models"
)

func ScrapeRegulations() error {
	// BPK has cloudflare so we will implement the mock logic exactly as described in the Odoo codebase

	mockData := models.LegalRegulation{
		Title:            "Peraturan Walikota (PERWALI) Kota Pekalongan Nomor 33 Tahun 2021",
		RegulationNumber: "33",
		Year:             2021,
		Bentuk:           "Peraturan Walikota",
		TempatPenetapan:  "Pekalongan",
		TanggalPenetapan: "2021-06-15",
		Status:           "berlaku",
	}

	var existing models.LegalRegulation
	if err := database.DB.Where("regulation_number = ? AND year = ? AND bentuk = ?", mockData.RegulationNumber, mockData.Year, mockData.Bentuk).First(&existing).Error; err == gorm.ErrRecordNotFound {

		// Mock PDF generation and base64 encoding
		pdfContent := "MOCK BPK PDF DOCUMENT\nPasal 1\nIni adalah dokumen mock."
		mockData.FilePdf = base64.StdEncoding.EncodeToString([]byte(pdfContent))

		// Mock TXT extraction from PDF
		mockData.FileTxt = base64.StdEncoding.EncodeToString([]byte(pdfContent))

		database.DB.Create(&mockData)
		log.Printf("Created Mock Regulation Record: %s", mockData.Title)
	} else {
		log.Printf("Skipped (already exists): %s", mockData.Title)
	}

	return nil
}
