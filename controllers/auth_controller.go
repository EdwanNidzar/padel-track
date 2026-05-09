package controllers

import (
	"net/http"
	"padel-track/models"
	"padel-track/services"
	"padel-track/utils"

	"github.com/gin-gonic/gin"
)

type AuthController interface {
	Register(c *gin.Context)
	Login(c *gin.Context)
}

type authController struct {
	userService services.UserService
	authService services.AuthService
}

func NewAuthController(us services.UserService, as services.AuthService) AuthController {
	return &authController{us, as}
}

func (h *authController) Register(c *gin.Context) {
	// Gunakan struct terpisah agar Password tidak diblokir oleh json:"-" di models.User
	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
		Name     string `json:"name" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.APIResponse("Register gagal", http.StatusBadRequest, "error", nil))
		return
	}

	newUser, err := h.userService.RegisterUser(models.User{
		Email:    input.Email,
		Password: input.Password,
		Name:     input.Name,
	})
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.APIResponse("Email sudah terdaftar", http.StatusBadRequest, "error", nil))
		return
	}

	c.JSON(http.StatusCreated, utils.APIResponse("User berhasil dibuat", http.StatusCreated, "success", newUser))
}

func (h *authController) Login(c *gin.Context) {
	var input struct {
		Email    string `json:"email" binding:"required,email"`
		Password string `json:"password" binding:"required"`
	}

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.APIResponse("Login gagal", http.StatusBadRequest, "error", nil))
		return
	}

	user, err := h.userService.Login(input.Email, input.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, utils.APIResponse("Email atau Password salah", http.StatusUnauthorized, "error", nil))
		return
	}

	// Generate JWT Token
	token, err := h.authService.GenerateToken(user.ID)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.APIResponse("Gagal generate token", http.StatusBadRequest, "error", nil))
		return
	}

	data := gin.H{
		"token": token,
		"user":  user,
	}

	c.JSON(http.StatusOK, utils.APIResponse("Login berhasil", http.StatusOK, "success", data))
}