package routes

import (
	"API_INVENTARIO/controllers"

	"github.com/gorilla/mux"
)

func RegisterStockRoutes(r *mux.Router) {
	r.HandleFunc("/stock", controllers.GetAllStock).Methods("GET")
	r.HandleFunc("/stock/bajo-minimo", controllers.GetStockBajoMinimo).Methods("GET")
	r.HandleFunc("/stock/{id}", controllers.GetStockByID).Methods("GET")
	r.HandleFunc("/stock/producto/{id_producto}", controllers.GetStockByProducto).Methods("GET")
	r.HandleFunc("/stock", controllers.CreateStock).Methods("POST")
	r.HandleFunc("/stock/{id}", controllers.UpdateStock).Methods("PUT")
	r.HandleFunc("/stock/{id}", controllers.DeleteStock).Methods("DELETE")
}