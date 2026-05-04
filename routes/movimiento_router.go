package routes

import (
	"API_INVENTARIO/controllers"

	"github.com/gorilla/mux"
)

func RegisterMovimientoRoutes(r *mux.Router) {
	r.HandleFunc("/movimientos", controllers.GetAllMovimientos).Methods("GET")
	r.HandleFunc("/movimientos/{id}", controllers.GetMovimientoByID).Methods("GET")
	r.HandleFunc("/movimientos/producto/{id_producto}", controllers.GetMovimientosByProducto).Methods("GET")
	r.HandleFunc("/movimientos", controllers.CreateMovimiento).Methods("POST")
}