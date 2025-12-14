package repository

import "example.com/go-backend-template/internal/model"

func GetUsers() []model.User {
	return []model.User{
		{ID: 1, Name: "Alice"},
		{ID: 2, Name: "Bob"},
	}
}
