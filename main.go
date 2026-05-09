package main

import (
	"padel-track/config"
	"padel-track/controllers"
	"padel-track/models"
	"padel-track/repository"
	"padel-track/routes"
	"padel-track/services"

	"github.com/gin-gonic/gin"
)

func main() {
	// 1. Database & Migration
	db := config.ConnectDatabase()
	db.AutoMigrate(&models.Product{}, &models.User{})

	// 2. Setup Repository
	productRepo := repository.NewProductRepository(db)
	// userRepo := repository.NewUserRepository(db) // Siapkan untuk User nanti

	// 3. Setup Service
	productService := services.NewProductService(productRepo)
	authService := services.NewAuthService()

	// 4. Setup Controller
	productController := controllers.NewProductController(productService)

	// 5. Inisialisasi Gin & Routes
	router := gin.Default()
	
	// Panggil fungsi setup router dari package routes
	routes.SetupRouter(router, productController, authService)

	router.Run(":8080")
}