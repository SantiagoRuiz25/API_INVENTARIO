package routes

import (
	"API_INVENTARIO/controllers"

	"github.com/gorilla/mux"
)

func RegisterProductoRoutes(r *mux.Router) {
	r.HandleFunc("/productos", controllers.GetAllProductos).Methods("GET")
	r.HandleFunc("/productos/{id}", controllers.GetProductoByID).Methods("GET")
	r.HandleFunc("/productos/categoria/{id_categoria}", controllers.GetProductosByCategoria).Methods("GET")
	r.HandleFunc("/productos", controllers.CreateProducto).Methods("POST")
	r.HandleFunc("/productos/{id}", controllers.UpdateProducto).Methods("PUT")
	r.HandleFunc("/productos/{id}", controllers.DeleteProducto).Methods("DELETE")
}