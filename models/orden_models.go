package models

import "time"

// OrdenCompra representa la tabla inventario.ordenes_compra
type OrdenCompra struct {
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