package main

import (
	"github.com/emrebaskin/gocommerce/app/handlers"
	"github.com/emrebaskin/gocommerce/app/middleware"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	api := r.Group("/api")
	{
		api.POST("/register", handlers.Register)
		api.POST("/login", handlers.Login)

		// auth required routes
		auth := api.Group("/")
		auth.Use(middleware.AuthRequired())
		{
			auth.GET("/profile", handlers.Profile)
		}
	}

	return r
}
