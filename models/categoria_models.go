package models

import "time"

// Categoria representa la tabla inventario.categorias
type Categoria struct {
	IDCategoria       int       `json:"id_categoria"`
	Nombre            string    `json:"nombre"`
	Descripcion       string    `json:"descripcion"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}