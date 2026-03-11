package handlers

import (
	"encoding/json"
	"net/http"

	"go-product-api/model"

	"github.com/gorilla/mux"
)

var Products = []model.Product{
	{Id: "1", Name: "Laptop"},
	{Id: "2", Name: "Mobile"},
}

func GetProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Products)
}

func GetProductByID(w http.ResponseWriter, r *http.Request) {

	params := mux.Vars(r)
	id := params["id"]

	for _, product := range Products {
		if product.Id == id {
			json.NewEncoder(w).Encode(product)
			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)

	json.NewEncoder(w).Encode(map[string]string{
		"error": "Product not found",
	})
}

func CreateProduct(w http.ResponseWriter, r *http.Request) {

	var newProduct model.Product

	json.NewDecoder(r.Body).Decode(&newProduct)

	Products = append(Products, newProduct)

	w.Header().Set("Content-Type", "application/json")

	json.NewEncoder(w).Encode(map[string]string{
		"message": "Product created",
	})
}

func DeleteProduct(w http.ResponseWriter, r *http.Request) {

	parameters := mux.Vars(r)
	valId := parameters["id"]

	for i, value := range Products {

		if value.Id == valId {

			Products = append(Products[:i], Products[i+1:]...)

			w.Header().Set("Content-Type", "application/json")

			json.NewEncoder(w).Encode(map[string]string{
				"message": "Product deleted",
			})

			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)

	json.NewEncoder(w).Encode(map[string]string{
		"error": "Product not found",
	})
}

func UpdateProduct(w http.ResponseWriter, r *http.Request) {

	varId := mux.Vars(r)
	valId := varId["id"]

	var productUpdate model.Product

	json.NewDecoder(r.Body).Decode(&productUpdate)

	for i, product := range Products {

		if product.Id == valId {

			Products[i].Name = productUpdate.Name

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)

			json.NewEncoder(w).Encode(map[string]string{
				"message": "Product Updated",
			})

			return
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNotFound)

	json.NewEncoder(w).Encode(map[string]string{
		"error": "Product not found",
	})
}
