package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

type Product struct {
	ID    int     "json:'id'"
	Name  string  "json:'name'"
	Price float64 "json:'price'"
}

var Products = map[int]Product{}

func allProducts(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")

	fmt.Println("Endpoint Hit: allProducts")

	if len(Products) == 0 {
		w.WriteHeader(http.StatusNoContent)
		json.NewEncoder(w).Encode(map[string]string{"message": "No products found"})
	} else {
		values := make([]Product, 0, len(Products))
		for _, val := range Products {
			values = append(values, val)
		}
		fmt.Println("Products : ", values)
		json.NewEncoder(w).Encode(values)
	}
}

func getProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	existingProduct, exists := Products[key]
	if !exists {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}
	json.NewEncoder(w).Encode(existingProduct)
}

func updateProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	_, exists := Products[key]
	if !exists {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}
	var newProduct Product
	err1 := json.NewDecoder(r.Body).Decode(&newProduct)
	if err1 != nil {
		http.Error(w, "Error decoding JSON", http.StatusBadRequest)
		return
	}
	Products[key] = newProduct
	json.NewEncoder(w).Encode(newProduct)
}

func deleteProduct(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	key, err := strconv.Atoi(vars["id"])
	if err != nil {
		http.Error(w, "Invalid product ID", http.StatusBadRequest)
		return
	}
	_, exists := Products[key]
	if !exists {
		http.Error(w, "Product not found", http.StatusNotFound)
		return
	}
	delete(Products, key)
	w.WriteHeader(http.StatusNoContent)
}

func addProduct(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid request method", http.StatusMethodNotAllowed)
		return
	}
	var newProduct Product
	err := json.NewDecoder(r.Body).Decode(&newProduct)
	if err != nil {
		http.Error(w, "Error decoding JSON", http.StatusBadRequest)
		return
	}
	Products[newProduct.ID] = newProduct
	w.Header().Set("Content-Type", "application/json")
	fmt.Println("Endpoint Hit: addProduct")
	json.NewEncoder(w).Encode(newProduct)
}

func homePage(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Welcome to the HomePage!")
}
func handlerRequests() {
	router := mux.NewRouter().StrictSlash(true)
	router.HandleFunc("/", homePage)
	router.HandleFunc("/products", allProducts).Methods("GET")
	router.HandleFunc("/products/{id}", getProduct).Methods("GET")
	router.HandleFunc("/products/{id}", updateProduct).Methods("PUT")
	router.HandleFunc("/products/{id}", deleteProduct).Methods("DELETE")
	router.HandleFunc("/products", addProduct).Methods("POST")
	http.Handle("/", router)
	log.Fatal(http.ListenAndServe(":8080", router))
}
func main() {
	handlerRequests()
}
