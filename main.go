package main

import (
	"API_INVENTARIO/config"
	"API_INVENTARIO/routes"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	config.ConnectDB()

	r := mux.NewRouter()

	// Registro de rutas por módulo
	routes.RegisterCategoriaRoutes(r)
	routes.RegisterProveedorRoutes(r)
	routes.RegisterUbicacionRoutes(r)
	routes.RegisterProductoRoutes(r)
	routes.RegisterStockRoutes(r)
	routes.RegisterMovimientoRoutes(r)
	routes.RegisterDetalleOrdenRoutes(r)
	routes.RegisterCompraRoutes(r)

	log.Println("Servidor iniciado en http://localhost:8083")
	http.ListenAndServe(":8083", r)
}

