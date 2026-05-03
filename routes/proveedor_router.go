package routes

import (
	"API_INVENTARIO/controllers"

	"github.com/gorilla/mux"
)

func RegisterProveedorRoutes(r *mux.Router) {
	r.HandleFunc("/proveedores", controllers.GetAllProveedores).Methods("GET")
	r.HandleFunc("/proveedores/{id}", controllers.GetProveedorByID).Methods("GET")
	r.HandleFunc("/proveedores", controllers.CreateProveedor).Methods("POST")
	r.HandleFunc("/proveedores/{id}", controllers.UpdateProveedor).Methods("PUT")
	r.HandleFunc("/proveedores/{id}", controllers.DeleteProveedor).Methods("DELETE")
}