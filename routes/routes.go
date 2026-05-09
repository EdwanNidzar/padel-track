package routes

import (
	"padel-track/controllers"
	"padel-track/middleware"
	"padel-track/services"

	"github.com/gin-gonic/gin"
)

// SetupRouter merakit semua rute aplikasi
func SetupRouter(
	router *gin.Engine,
	productController controllers.ProductController,
	authController controllers.AuthController,
	authService services.AuthService,
) {
	api := router.Group("/api/v1")
	{
		// Auth Routes
		api.POST("/register", authController.Register)
		api.POST("/login", authController.Login)

		// Product Routes (Public)
		api.GET("/products", productController.GetProducts)

		// Product Routes (Protected)
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(authService))
		{
			protected.POST("/products", productController.CreateProduct)
			protected.PUT("/products/:id", productController.UpdateProduct)
			protected.DELETE("/products/:id", productController.DeleteProduct)
		}
	}
}