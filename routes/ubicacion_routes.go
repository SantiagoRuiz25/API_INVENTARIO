package routes

import (
	"API_INVENTARIO/controllers"

	"github.com/gorilla/mux"
)

func RegisterUbicacionRoutes(r *mux.Router) {
	r.HandleFunc("/ubicaciones", controllers.GetAllUbicaciones).Methods("GET")
	r.HandleFunc("/ubicaciones/{id}", controllers.GetUbicacionByID).Methods("GET")
	r.HandleFunc("/ubicaciones", controllers.CreateUbicacion).Methods("POST")
	r.HandleFunc("/ubicaciones/{id}", controllers.UpdateUbicacion).Methods("PUT")
	r.HandleFunc("/ubicaciones/{id}", controllers.DeleteUbicacion).Methods("DELETE")
}