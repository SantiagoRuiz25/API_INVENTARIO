package routes

import (
	"API_INVENTARIO/controllers"
	"github.com/gorilla/mux"
)

func RegisterCompraRoutes(r *mux.Router) {
	s := r.PathPrefix("/compras").Subrouter()

	// Rutas para la cabecera de compra
	s.HandleFunc("", controllers.GetAllcompra).Methods("GET")
	s.HandleFunc("", controllers.Createcompra).Methods("POST")
}