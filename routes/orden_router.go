package routes

import (
	"API_INVENTARIO/controllers"

	"github.com/gorilla/mux"
)

// RegisterOrdenCompraRoutes maneja las rutas de la cabecera de la orden

func RegisterDetalleOrden(r *mux.Router) {
    // Ruta para ver qué productos tiene una orden (GET /ordenes/1/detalles)
    r.HandleFunc("/ordenes/{id_orden}/detalles", controllers.GetDetallesByOrden).Methods("GET")
    
    // Ruta para agregar un producto (POST /detalles)
    r.HandleFunc("/detalles", controllers.CreateDetalle).Methods("POST")
}

// RegisterDetalleOrdenRoutes maneja las rutas de los productos dentro de las órdenes
func RegisterDetalleOrdenRoutes(r *mux.Router) {
	// Obtener detalles de una orden específica
	r.HandleFunc("/ordenes/{id_orden}/detalles", controllers.GetDetallesByOrden).Methods("GET")
	
	// Acciones directas sobre los detalles
	r.HandleFunc("/detalles", controllers.CreateDetalle).Methods("POST")
	r.HandleFunc("/detalles/{id}", controllers.DeleteDetalle).Methods("DELETE")
}