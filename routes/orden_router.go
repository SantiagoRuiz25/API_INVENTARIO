package routes

import (
	"API_INVENTARIO/controllers"

	"github.com/gorilla/mux"
)

func RegisterOrdenRoutes(r *mux.Router) {
	// Órdenes de compra
	r.HandleFunc("/ordenes", controllers.GetAllOrdenes).Methods("GET")
	r.HandleFunc("/ordenes/{id}", controllers.GetOrdenByID).Methods("GET")
	r.HandleFunc("/ordenes", controllers.CreateOrden).Methods("POST")
	r.HandleFunc("/ordenes/{id}/estado", controllers.UpdateEstadoOrden).Methods("PUT")
	r.HandleFunc("/ordenes/{id}", controllers.DeleteOrden).Methods("DELETE")

	// Detalles de orden
	r.HandleFunc("/ordenes/{id_orden}/detalles", controllers.GetDetallesByOrden).Methods("GET")
	r.HandleFunc("/ordenes/detalles", controllers.CreateDetalle).Methods("POST")
	r.HandleFunc("/ordenes/detalles/{id}", controllers.DeleteDetalle).Methods("DELETE")
}