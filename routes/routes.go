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
	productController controllers.ProductController, // Pastikan interface ini diekspor
	authService services.AuthService,
) {
	api := router.Group("/api/v1")
	{
		// Public Routes
		api.GET("/products", productController.GetProducts)

		// Protected Routes (Butuh Login)
		protected := api.Group("/")
		protected.Use(middleware.AuthMiddleware(authService))
		{
			protected.POST("/products", productController.CreateProduct)
			protected.PUT("/products/:id", productController.UpdateProduct)
			protected.DELETE("/products/:id", productController.DeleteProduct)
		}
	}
}