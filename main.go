package main

import (
	"log"
	"net/http"

	"go-product-api/routes"

	"github.com/gorilla/mux"
)

func main() {

	router := mux.NewRouter()
	routes.RegisterProductRoutes(router)
	log.Println("Server running on port 8080")
	http.ListenAndServe(":8080", router)
}
