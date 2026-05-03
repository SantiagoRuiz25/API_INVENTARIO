package controllers

import (
	"API_INVENTARIO/config"
	"API_INVENTARIO/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

// GetAllOrdenes retorna todas las órdenes de compra activas
func GetAllOrdenes(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id_orden, id_proveedor, id_usuario, numero_orden, estado, total,
	          fecha_orden, fecha_entrega_estimada, activo, fecha_creacion, fecha_modificacion
	          FROM inventario.ordenes_compra WHERE activo = true ORDER BY fecha_orden DESC`

	rows, err := config.DB.Query(query)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var ordenes []models.OrdenCompra
	for rows.Next() {
		var o models.OrdenCompra
		err := rows.Scan(&o.IDOrden, &o.IDProveedor, &o.IDUsuario, &o.NumeroOrden,
			&o.Estado, &o.Total, &o.FechaOrden, &o.FechaEntregaEst,
			&o.Activo, &o.FechaCreacion, &o.FechaModificacion)
		if err != nil {
			continue
		}
		ordenes = append(ordenes, o)
	}

	if ordenes == nil {
		ordenes = []models.OrdenCompra{}
	}

	respondJSON(w, 200, ordenes)
}

// GetOrdenByID retorna una orden de compra por su ID
func GetOrdenByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var o models.OrdenCompra

	query := `SELECT id_orden, id_proveedor, id_usuario, numero_orden, estado, total,
	          fecha_orden, fecha_entrega_estimada, activo, fecha_creacion, fecha_modificacion
	          FROM inventario.ordenes_compra WHERE id_orden = $1 AND activo = true`

	err := config.DB.QueryRow(query, id).Scan(&o.IDOrden, &o.IDProveedor, &o.IDUsuario,
		&o.NumeroOrden, &o.Estado, &o.Total, &o.FechaOrden, &o.FechaEntregaEst,
		&o.Activo, &o.FechaCreacion, &o.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Orden no encontrada"})
		return
	}

	respondJSON(w, 200, o)
}

// CreateOrden crea una nueva orden de compra
func CreateOrden(w http.ResponseWriter, r *http.Request) {
	var o models.OrdenCompra
	if err := json.NewDecoder(r.Body).Decode(&o); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	query := `INSERT INTO inventario.ordenes_compra
	          (id_proveedor, id_usuario, numero_orden, estado, total, fecha_orden, fecha_entrega_estimada)
	          VALUES ($1, $2, $3, $4, $5, $6, $7)
	          RETURNING id_orden, activo, fecha_creacion, fecha_modificacion`

	err := config.DB.QueryRow(query,
		o.IDProveedor, o.IDUsuario, o.NumeroOrden, o.Estado,
		o.Total, o.FechaOrden, o.FechaEntregaEst,
	).Scan(&o.IDOrden, &o.Activo, &o.FechaCreacion, &o.FechaModificacion)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 201, o)
}

// UpdateEstadoOrden actualiza únicamente el estado de una orden
func UpdateEstadoOrden(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	var body struct {
		Estado string `json:"estado"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	estados := map[string]bool{"borrador": true, "enviada": true, "recibida": true, "cancelada": true}
	if !estados[body.Estado] {
		respondJSON(w, 400, map[string]string{"error": "Estado inválido. Use: borrador, enviada, recibida o cancelada"})
		return
	}

	query := `UPDATE inventario.ordenes_compra SET estado=$1,
	          fecha_modificacion=CURRENT_TIMESTAMP WHERE id_orden=$2`

	_, err := config.DB.Exec(query, body.Estado, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 200, map[string]string{"message": "Estado de orden actualizado a: " + body.Estado})
}

// DeleteOrden realiza borrado lógico de una orden
func DeleteOrden(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	query := `UPDATE inventario.ordenes_compra SET activo=false,
	          fecha_modificacion=CURRENT_TIMESTAMP WHERE id_orden=$1`

	_, err := config.DB.Exec(query, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 200, map[string]string{"message": "Orden desactivada correctamente"})
}

// ---- Detalle de orden ----

// GetDetallesByOrden retorna todos los detalles de una orden
func GetDetallesByOrden(w http.ResponseWriter, r *http.Request) {
	idOrden := mux.Vars(r)["id_orden"]

	query := `SELECT id_detalle, id_orden, id_producto, cantidad, precio_unitario, subtotal, fecha_creacion
	          FROM inventario.detalle_ordenes WHERE id_orden = $1`

	rows, err := config.DB.Query(query, idOrden)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var detalles []models.DetalleOrden
	for rows.Next() {
		var d models.DetalleOrden
		err := rows.Scan(&d.IDDetalle, &d.IDOrden, &d.IDProducto, &d.Cantidad,
			&d.PrecioUnitario, &d.Subtotal, &d.FechaCreacion)
		if err != nil {
			continue
		}
		detalles = append(detalles, d)
	}

	if detalles == nil {
		detalles = []models.DetalleOrden{}
	}

	respondJSON(w, 200, detalles)
}

// CreateDetalle agrega un producto a una orden de compra
func CreateDetalle(w http.ResponseWriter, r *http.Request) {
	var d models.DetalleOrden
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	// Calcular subtotal automáticamente
	d.Subtotal = float64(d.Cantidad) * d.PrecioUnitario

	query := `INSERT INTO inventario.detalle_ordenes
	          (id_orden, id_producto, cantidad, precio_unitario, subtotal)
	          VALUES ($1, $2, $3, $4, $5)
	          RETURNING id_detalle, fecha_creacion`

	err := config.DB.QueryRow(query,
		d.IDOrden, d.IDProducto, d.Cantidad, d.PrecioUnitario, d.Subtotal,
	).Scan(&d.IDDetalle, &d.FechaCreacion)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	// Actualizar total de la orden sumando el subtotal agregado
	queryTotal := `UPDATE inventario.ordenes_compra
	               SET total = total + $1, fecha_modificacion = CURRENT_TIMESTAMP
	               WHERE id_orden = $2`
	config.DB.Exec(queryTotal, d.Subtotal, d.IDOrden)

	respondJSON(w, 201, d)
}

// DeleteDetalle elimina un detalle de orden y descuenta el total
func DeleteDetalle(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	// Primero recuperar subtotal para restar del total de la orden
	var idOrden int
	var subtotal float64
	queryGet := `SELECT id_orden, subtotal FROM inventario.detalle_ordenes WHERE id_detalle = $1`
	err := config.DB.QueryRow(queryGet, id).Scan(&idOrden, &subtotal)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Detalle no encontrado"})
		return
	}

	_, err = config.DB.Exec(`DELETE FROM inventario.detalle_ordenes WHERE id_detalle = $1`, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	// Descontar del total de la orden
	queryTotal := `UPDATE inventario.ordenes_compra
	               SET total = total - $1, fecha_modificacion = CURRENT_TIMESTAMP
	               WHERE id_orden = $2`
	config.DB.Exec(queryTotal, subtotal, idOrden)

	respondJSON(w, 200, map[string]string{"message": "Detalle eliminado correctamente"})
}