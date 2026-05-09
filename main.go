package main

import (
	"padel-track/config"
	"padel-track/controllers"
	"padel-track/models"
	"padel-track/repository"
	"padel-track/services"

	"github.com/gin-gonic/gin"
)

func main() {
	db := config.ConnectDatabase()
	db.AutoMigrate(&models.Product{})

	// Setup Layer
	productRepo := repository.NewProductRepository(db)
	productService := services.NewProductService(productRepo)
	productController := controllers.NewProductController(productService)

	// Router
	router := gin.Default()

	// API Versioning (Standard Industri)
	api := router.Group("/api/v1")
	{
		api.GET("/products", productController.GetProducts)
		api.POST("/products", productController.CreateProduct)
		api.PUT("/products/:id", productController.UpdateProduct)   
    	api.DELETE("/products/:id", productController.DeleteProduct)
	}

	router.Run(":8080") // Jalankan di port 8080
}