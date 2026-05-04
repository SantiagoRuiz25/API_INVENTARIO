package controllers

import (
	"API_INVENTARIO/config"
	"API_INVENTARIO/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

// GetAllcompra retorna todas las órdenes de compra activas
func GetAllcompra(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id_orden, id_proveedor, id_usuario, numero_orden, estado, total,
              fecha_orden, fecha_entrega_estimada, activo, fecha_creacion, fecha_modificacion
              FROM inventario.ordenes_compra WHERE activo = true ORDER BY fecha_orden DESC`

	rows, err := config.DB.Query(query)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var ordenes []models.Compra = []models.Compra{}
	for rows.Next() {
		var o models.Compra
		err := rows.Scan(&o.IDOrden, &o.IDProveedor, &o.IDUsuario, &o.NumeroOrden,
			&o.Estado, &o.Total, &o.FechaOrden, &o.FechaEntregaEst,
			&o.Activo, &o.FechaCreacion, &o.FechaModificacion)
		if err != nil {
			continue
		}
		ordenes = append(ordenes, o)
	}

	respondJSON(w, 200, ordenes)
}

// GetCompraByID retorna una orden de compra por su ID
func GetcompraByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var o models.Compra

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
func Createcompra(w http.ResponseWriter, r *http.Request) {
	var o models.Compra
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
func UpdateEstadocompra(w http.ResponseWriter, r *http.Request) {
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
func Deletecompra(w http.ResponseWriter, r *http.Request) {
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