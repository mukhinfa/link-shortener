package user

import (
	"fmt"

	"github.com/muhinfa/link-shortener/pkg/db"
)

type userRepository struct {
	database *db.Db
}

func NewUserRepository(database *db.Db) *userRepository {
	return &userRepository{
		database: database,
	}
}

func (repo *userRepository) Create(user *User) (*User, error) {
	result := repo.database.Create(user)
	if result.Error != nil {
		return nil, fmt.Errorf("user.Repository.Create failed to create user: %w", result.Error)
	}
	return user, nil
}

func (repo *userRepository) FindByEmail(email string) (*User, error) {
	var user User
	result := repo.database.First(&user, "email = ?", email)
	if result.Error != nil {
		return nil, fmt.Errorf("user.Repository.GetByHash failed to find user by email: %w", result.Error)
	}
	return &user, nil
}
