package controllers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"petahukum-backend/database"
	"petahukum-backend/models"
)

import "petahukum-backend/scraper"

// --- Legal Articles ---

func GetArticles(c *gin.Context) {
	var articles []models.LegalArticle
	database.DB.Preload("Category").Find(&articles)
	c.JSON(http.StatusOK, gin.H{"data": articles})
}

func CreateArticle(c *gin.Context) {
	var input models.LegalArticle
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&input)
	c.JSON(http.StatusOK, gin.H{"data": input})
}

// --- Scrapers ---

func TriggerArticleScraper(c *gin.Context) {
	go func() {
		if err := scraper.ScrapeArticles(); err != nil {
			// In a real app, you might log this or notify an admin
		}
	}()
	c.JSON(http.StatusOK, gin.H{"message": "Article scraping job started"})
}

func TriggerRegulationScraper(c *gin.Context) {
	go func() {
		if err := scraper.ScrapeRegulations(); err != nil {
			// In a real app, you might log this or notify an admin
		}
	}()
	c.JSON(http.StatusOK, gin.H{"message": "Regulation scraping job started"})
}

// --- Subscription Plans ---

func GetSubscriptionPlans(c *gin.Context) {
	var plans []models.SubscriptionPlan
	database.DB.Find(&plans)
	c.JSON(http.StatusOK, gin.H{"data": plans})
}

func CreateSubscriptionPlan(c *gin.Context) {
	var input models.SubscriptionPlan
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	database.DB.Create(&input)
	c.JSON(http.StatusOK, gin.H{"data": input})
}

// --- User Subscriptions ---

func GetUserSubscriptions(c *gin.Context) {
	var subscriptions []models.UserSubscription
	database.DB.Preload("Plan").Preload("User").Find(&subscriptions)
	c.JSON(http.StatusOK, gin.H{"data": subscriptions})
}

func CreateUserSubscription(c *gin.Context) {
	var input models.UserSubscription
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Ensure the user ID from the token is used if they are subscribing themselves
	userID, exists := c.Get("userID")
	if exists {
		// Convert interface{} to float64 (JWT standard for numbers) and then to uint
		if idFloat, ok := userID.(float64); ok {
			input.UserID = uint(idFloat)
		}
	}

	database.DB.Create(&input)
	c.JSON(http.StatusOK, gin.H{"data": input})
}
