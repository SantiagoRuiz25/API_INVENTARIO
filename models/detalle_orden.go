package models

import "time"

// DetalleOrden representa la tabla inventario.detalle_ordenes
type DetalleOrden struct {
	IDDetalle      int       `json:"id_detalle"`
	IDOrden        int       `json:"id_orden"`
	IDProducto     int       `json:"id_producto"`
	Cantidad       int       `json:"cantidad"`
	PrecioUnitario float64   `json:"precio_unitario"`
	Subtotal       float64   `json:"subtotal"`
	FechaCreacion  time.Time `json:"fecha_creacion"`
}