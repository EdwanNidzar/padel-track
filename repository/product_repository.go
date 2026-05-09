package repository

import (
	"padel-track/models"

	"gorm.io/gorm"
)

type ProductRepository interface {
	FindAll() ([]models.Product, error)
	Create(product models.Product) (models.Product, error)
	FindByID(ID uint) (models.Product, error)
	Update(product models.Product) (models.Product, error)
	Delete(product models.Product) error
}

type productRepository struct {
	db *gorm.DB
}

func NewProductRepository(db *gorm.DB) *productRepository {
	return &productRepository{db}
}

func (r *productRepository) FindAll() ([]models.Product, error) {
	var products []models.Product
	err := r.db.Find(&products).Error
	return products, err
}

func (r *productRepository) Create(product models.Product) (models.Product, error) {
	err := r.db.Create(&product).Error
	return product, err
}

// Implementasi FindByID
func (r *productRepository) FindByID(ID uint) (models.Product, error) {
	var product models.Product
	err := r.db.First(&product, ID).Error
	return product, err
}

// Implementasi Update
func (r *productRepository) Update(product models.Product) (models.Product, error) {
	err := r.db.Save(&product).Error
	return product, err
}

// Implementasi Delete
func (r *productRepository) Delete(product models.Product) error {
	err := r.db.Delete(&product).Error
	return err
}