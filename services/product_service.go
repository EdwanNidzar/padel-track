package services

import (
	"padel-track/models"
	"padel-track/repository"
)

type ProductService interface {
	FindAll() ([]models.Product, error)
	Create(product models.Product) (models.Product, error)
	UpdateProduct(ID uint, input models.Product) (models.Product, error)
	DeleteProduct(ID uint) error
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) *productService {
	return &productService{repo}
}

func (s *productService) FindAll() ([]models.Product, error) {
	return s.repo.FindAll()
}

func (s *productService) Create(input models.Product) (models.Product, error) {
	// Di sini tempat validasi atau logic tambahan jika ada
	return s.repo.Create(input)
}

func (s *productService) UpdateProduct(ID uint, input models.Product) (models.Product, error) {
	// 1. Cari data yang mau diupdate
	product, err := s.repo.FindByID(ID)
	if err != nil {
		return product, err
	}

	// 2. Timpa data lama dengan data baru dari input
	product.Name = input.Name
	product.Price = input.Price
	product.Description = input.Description
	product.Location = input.Location

	// 3. Simpan
	return s.repo.Update(product)
}

func (s *productService) DeleteProduct(ID uint) error {
	// 1. Cari data
	product, err := s.repo.FindByID(ID)
	if err != nil {
		return err
	}

	// 2. Hapus
	return s.repo.Delete(product)
}