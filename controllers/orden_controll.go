package controllers

import (
	"API_INVENTARIO/config"
	"API_INVENTARIO/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

// GetDetallesByOrden retorna todos los detalles de una orden específica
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

	var detalles []models.DetalleOrden = []models.DetalleOrden{}
	for rows.Next() {
		var d models.DetalleOrden
		err := rows.Scan(&d.IDDetalle, &d.IDOrden, &d.IDProducto, &d.Cantidad,
			&d.PrecioUnitario, &d.Subtotal, &d.FechaCreacion)
		if err != nil {
			continue
		}
		detalles = append(detalles, d)
	}

	respondJSON(w, 200, detalles)
}

// CreateDetalle agrega un producto a una orden de compra y actualiza el total de la cabecera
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

// DeleteDetalle elimina un detalle de orden y descuenta el subtotal del total de la orden
func DeleteDetalle(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	// Primero recuperar subtotal e id_orden para restar del total de la orden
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