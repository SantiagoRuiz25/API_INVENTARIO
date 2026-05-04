package models

import "time"

// Compra representa la tabla inventario.compras
type Compra struct {
	IDOrden          int       `json:"id_orden"`
	IDProveedor      int       `json:"id_proveedor"`
	IDUsuario        int       `json:"id_usuario"`
	NumeroOrden      string    `json:"numero_orden"`
	Estado           string    `json:"estado"` // borrador | enviada | recibida | cancelada
	Total            float64   `json:"total"`
	FechaOrden       time.Time `json:"fecha_orden"`
	FechaEntregaEst  time.Time `json:"fecha_entrega_estimada"`
	Activo           bool      `json:"activo"`
	FechaCreacion    time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}