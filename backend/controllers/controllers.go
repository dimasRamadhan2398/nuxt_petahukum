package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"petahukum-backend/database"
	"petahukum-backend/models"
)

// --- Legal Regulations ---

func GetRegulations(c *gin.Context) {
	var regulations []models.LegalRegulation
	database.DB.Find(&regulations)
	c.JSON(http.StatusOK, gin.H{"data": regulations})
}

func CreateRegulation(c *gin.Context) {
	var input models.LegalRegulation
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&input)
	c.JSON(http.StatusOK, gin.H{"data": input})
}

// --- Legal Verdicts ---

func GetVerdicts(c *gin.Context) {
	var verdicts []models.LegalVerdict
	database.DB.Find(&verdicts)
	c.JSON(http.StatusOK, gin.H{"data": verdicts})
}

func CreateVerdict(c *gin.Context) {
	var input models.LegalVerdict
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&input)
	c.JSON(http.StatusOK, gin.H{"data": input})
}

// --- Legal Experts ---

func GetExperts(c *gin.Context) {
	var experts []models.LegalExpert
	database.DB.Find(&experts)
	c.JSON(http.StatusOK, gin.H{"data": experts})
}

func CreateExpert(c *gin.Context) {
	var input models.LegalExpert
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&input)
	c.JSON(http.StatusOK, gin.H{"data": input})
}
