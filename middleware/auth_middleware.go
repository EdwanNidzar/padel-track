package middleware

import (
	"net/http"
	"padel-track/services"
	"padel-track/utils"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func AuthMiddleware(authService services.AuthService) gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Ambil header Authorization (format: Bearer <token>)
		authHeader := c.GetHeader("Authorization")
		if !strings.Contains(authHeader, "Bearer") {
			res := utils.APIResponse("Unauthorized", http.StatusUnauthorized, "error", nil)
			c.AbortWithStatusJSON(http.StatusUnauthorized, res)
			return
		}

		tokenString := strings.Replace(authHeader, "Bearer ", "", 1)

		// 2. Validasi token
		token, err := authService.ValidateToken(tokenString)
		if err != nil || !token.Valid {
			res := utils.APIResponse("Unauthorized", http.StatusUnauthorized, "error", nil)
			c.AbortWithStatusJSON(http.StatusUnauthorized, res)
			return
		}

		// 3. Simpan data user ke context agar bisa dipakai di controller lain
		claims := token.Claims.(jwt.MapClaims)
		userID := uint(claims["user_id"].(float64))
		c.Set("currentUser", userID)

		c.Next()
	}
}