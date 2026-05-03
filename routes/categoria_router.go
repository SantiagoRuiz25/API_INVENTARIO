package routes

import (
	"API_INVENTARIO/controllers"

	"github.com/gorilla/mux"
)

func RegisterCategoriaRoutes(r *mux.Router) {
	r.HandleFunc("/categorias", controllers.GetAllCategorias).Methods("GET")
	r.HandleFunc("/categorias/{id}", controllers.GetCategoriaByID).Methods("GET")
	r.HandleFunc("/categorias", controllers.CreateCategoria).Methods("POST")
	r.HandleFunc("/categorias/{id}", controllers.UpdateCategoria).Methods("PUT")
	r.HandleFunc("/categorias/{id}", controllers.DeleteCategoria).Methods("DELETE")
}