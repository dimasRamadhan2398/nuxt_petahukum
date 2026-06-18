package routes

import (
	"github.com/gin-gonic/gin"
	"petahukum-backend/controllers"
	"petahukum-backend/middleware"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")

	api.GET("/regulations", controllers.GetRegulations)
	api.POST("/regulations", controllers.CreateRegulation)

	api.GET("/verdicts", controllers.GetVerdicts)
	api.POST("/verdicts", controllers.CreateVerdict)

	api.GET("/experts", controllers.GetExperts)
	api.POST("/experts", controllers.CreateExpert)

	api.GET("/articles", controllers.GetArticles)
	api.POST("/articles", controllers.CreateArticle)

	api.GET("/plans", controllers.GetSubscriptionPlans)
	api.POST("/plans", controllers.CreateSubscriptionPlan)

	api.POST("/register", controllers.Register)
	api.POST("/login", controllers.Login)

	protected := api.Group("/")
	protected.Use(middleware.AuthMiddleware())

	protected.GET("/subscriptions", controllers.GetUserSubscriptions)
	protected.POST("/subscriptions", controllers.CreateUserSubscription)

	protected.POST("/scrape/articles", controllers.TriggerArticleScraper)
	protected.POST("/scrape/regulations", controllers.TriggerRegulationScraper)
}
