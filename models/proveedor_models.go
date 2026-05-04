package models

import "time"

// Proveedor representa la tabla inventario.proveedores
type Proveedor struct {
	IDProveedor       int       `json:"id_proveedor"`
	Nombre            string    `json:"nombre"`
	Nit               string    `json:"nit"`
	Correo            string    `json:"correo"`
	Telefono          string    `json:"telefono"`
	Direccion         string    `json:"direccion"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}