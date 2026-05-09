package controllers

import (
	"net/http"
	"padel-track/models"
	"padel-track/services"
	"padel-track/utils"
	"strconv"

	"github.com/gin-gonic/gin"
)

type ProductController interface {
	GetProducts(c *gin.Context)
	CreateProduct(c *gin.Context)
	UpdateProduct(c *gin.Context)
	DeleteProduct(c *gin.Context)
}

type productController struct {
	service services.ProductService
}

func NewProductController(s services.ProductService) *productController {
	return &productController{s}
}

func (h *productController) GetProducts(c *gin.Context) {
	products, err := h.service.FindAll()
	if err != nil {
		res := utils.APIResponse("Gagal mengambil data", http.StatusBadRequest, "error", nil)
		c.JSON(http.StatusBadRequest, res)
		return
	}

	res := utils.APIResponse("Berhasil mengambil data", http.StatusOK, "success", products)
	c.JSON(http.StatusOK, res)
}

func (h *productController) CreateProduct(c *gin.Context) {
	var input models.Product
	if err := c.ShouldBindJSON(&input); err != nil {
		res := utils.APIResponse("Input tidak valid", http.StatusBadRequest, "error", nil)
		c.JSON(http.StatusBadRequest, res)
		return
	}

	newProduct, err := h.service.Create(input)
	if err != nil {
		res := utils.APIResponse("Gagal membuat produk", http.StatusBadRequest, "error", nil)
		c.JSON(http.StatusBadRequest, res)
		return
	}

	res := utils.APIResponse("Produk berhasil dibuat", http.StatusCreated, "success", newProduct)
	c.JSON(http.StatusCreated, res)
}

func (h *productController) UpdateProduct(c *gin.Context) {
	// Ambil ID dari URL /products/:id
	idString := c.Param("id")
	id, _ := strconv.Atoi(idString)

	var input models.Product
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, utils.APIResponse("Update gagal", http.StatusBadRequest, "error", nil))
		return
	}

	updatedProduct, err := h.service.UpdateProduct(uint(id), input)
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.APIResponse("Produk tidak ditemukan", http.StatusBadRequest, "error", nil))
		return
	}

	c.JSON(http.StatusOK, utils.APIResponse("Update berhasil", http.StatusOK, "success", updatedProduct))
}

func (h *productController) DeleteProduct(c *gin.Context) {
	idString := c.Param("id")
	id, _ := strconv.Atoi(idString)

	err := h.service.DeleteProduct(uint(id))
	if err != nil {
		c.JSON(http.StatusBadRequest, utils.APIResponse("Gagal hapus data", http.StatusBadRequest, "error", nil))
		return
	}

	c.JSON(http.StatusOK, utils.APIResponse("Berhasil hapus data", http.StatusOK, "success", nil))
}