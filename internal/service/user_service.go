package service

import (
	"example.com/go-backend-template/internal/model"
	"example.com/go-backend-template/internal/repository"
)

func GetAllUsers() []model.User {
	return repository.GetUsers()
}
