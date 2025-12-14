package main

import (
	"fmt"
	"log"
	"net/http"

	"example.com/go-backend-template/internal/route"
)

func main() {
	r := route.SetupRoutes()
	fmt.Println("Server running on port 8080")
	log.Fatal(http.ListenAndServe(":8080", r))
}
