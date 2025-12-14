package route

import (
	"net/http"

	"example.com/go-backend-template/internal/controller"
)

func SetupRoutes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("/users", controller.GetUsers)
	return mux
}
