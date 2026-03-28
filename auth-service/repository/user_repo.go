package repository

import (
	"auth-service/models"

	"gorm.io/gorm"
)

type UserRepository struct {
	DB *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{DB: db}
}

// CreateUser inserts a new user — GORM handles the SQL automatically
func (r *UserRepository) CreateUser(email, passwordHash string) (*models.User, error) {
	user := &models.User{
		Email:        email,
		PasswordHash: passwordHash,
	}
	// GORM equivalent of: INSERT INTO users (...) VALUES (...)
	result := r.DB.Create(user)
	if result.Error != nil {
		return nil, result.Error
	}
	return user, nil
}

// FindByEmail looks up a user by email
func (r *UserRepository) FindByEmail(email string) (*models.User, error) {
	var user models.User
	// GORM equivalent of: SELECT * FROM users WHERE email = ? LIMIT 1
	result := r.DB.Where("email = ?", email).First(&user)
	if result.Error != nil {
		return nil, result.Error // returns gorm.ErrRecordNotFound if not found
	}
	return &user, nil
}
