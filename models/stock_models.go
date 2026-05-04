package models

import "time"

// Stock representa la tabla inventario.stock
type Stock struct {
	IDStock           int       `json:"id_stock"`
	IDProducto        int       `json:"id_producto"`
	IDUbicacion       int       `json:"id_ubicacion"`
	CantidadActual    int       `json:"cantidad_actual"`
	CantidadMinima    int       `json:"cantidad_minima"`
	CantidadMaxima    int       `json:"cantidad_maxima"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}