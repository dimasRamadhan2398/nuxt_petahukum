package routes

import (
	"github.com/gin-gonic/gin"
	"petahukum-backend/controllers"
)

func SetupRoutes(r *gin.Engine) {
	api := r.Group("/api")

	api.GET("/regulations", controllers.GetRegulations)
	api.POST("/regulations", controllers.CreateRegulation)

	api.GET("/verdicts", controllers.GetVerdicts)
	api.POST("/verdicts", controllers.CreateVerdict)

	api.GET("/experts", controllers.GetExperts)
	api.POST("/experts", controllers.CreateExpert)
}
