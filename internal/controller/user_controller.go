package controller

import (
	"encoding/json"
	"net/http"

	"example.com/go-backend-template/internal/service"
)

func GetUsers(w http.ResponseWriter, r *http.Request) {
	users := service.GetAllUsers()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}
