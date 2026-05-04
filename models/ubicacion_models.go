package models

import "time"

// Ubicacion representa la tabla inventario.ubicaciones
type Ubicacion struct {
	IDUbicacion       int       `json:"id_ubicacion"`
	Nombre            string    `json:"nombre"`
	Descripcion       string    `json:"descripcion"`
	Capacidad         int       `json:"capacidad"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}