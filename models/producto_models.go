package models

import "time"

// Producto representa la tabla inventario.productos
type Producto struct {
	IDProducto        int       `json:"id_producto"`
	IDCategoria       int       `json:"id_categoria"`
	IDProveedor       int       `json:"id_proveedor"`
	Codigo            string    `json:"codigo"`
	Nombre            string    `json:"nombre"`
	Descripcion       string    `json:"descripcion"`
	PrecioCompra      float64   `json:"precio_compra"`
	PrecioVenta       float64   `json:"precio_venta"`
	UnidadMedida      string    `json:"unidad_medida"`
	Activo            bool      `json:"activo"`
	FechaCreacion     time.Time `json:"fecha_creacion"`
	FechaModificacion time.Time `json:"fecha_modificacion"`
}