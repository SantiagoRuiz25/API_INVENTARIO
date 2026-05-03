package models

import "time"

// Movimiento representa la tabla inventario.movimientos
type Movimiento struct {
	IDMovimiento    int       `json:"id_movimiento"`
	IDProducto      int       `json:"id_producto"`
	IDUsuario       int       `json:"id_usuario"`
	IDUbicacion     int       `json:"id_ubicacion"`
	TipoMovimiento  string    `json:"tipo_movimiento"` // entrada | salida | ajuste
	Cantidad        int       `json:"cantidad"`
	Motivo          string    `json:"motivo"`
	FechaMovimiento time.Time `json:"fecha_movimiento"`
	FechaCreacion   time.Time `json:"fecha_creacion"`
}