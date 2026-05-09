package services

import (
	"padel-track/models"
	"padel-track/repository"

	"golang.org/x/crypto/bcrypt"

	"fmt"
)

type UserService interface {
	RegisterUser(input models.User) (models.User, error)
	Login(email string, password string) (models.User, error)
}

type userService struct {
	repo repository.UserRepository
}

func NewUserService(repo repository.UserRepository) UserService {
	return &userService{repo}
}

func (s *userService) RegisterUser(input models.User) (models.User, error) {
	// 1. Hash Password menggunakan bcrypt
	plainPassword := input.Password
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(plainPassword), bcrypt.MinCost)
	if err != nil {
		return input, err
	}
	input.Password = string(passwordHash)

	fmt.Println("🔐 [REGISTER] Plain password :", plainPassword)
	fmt.Println("🔐 [REGISTER] Hash yang disimpan:", input.Password)
	fmt.Println("🔐 [REGISTER] Panjang hash:", len(input.Password))

	// 2. Simpan ke database via Repo
	return s.repo.Create(input)
}

func (s *userService) Login(email string, password string) (models.User, error) {
	// 1. Cari user berdasarkan email
	user, err := s.repo.FindByEmail(email)
	if err != nil {
		fmt.Println("❌ [LOGIN] User tidak ditemukan:", err)
		return user, err
	}

	fmt.Println("🔍 [LOGIN] Password input       :", password)
	fmt.Println("🔍 [LOGIN] Hash dari DB         :", user.Password)
	fmt.Println("🔍 [LOGIN] Panjang hash dari DB :", len(user.Password))

	// 2. Bandingkan password input dengan hash di database
	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		fmt.Println("❌ [LOGIN] bcrypt compare gagal:", err)
		return user, err
	}

	return user, nil
}
