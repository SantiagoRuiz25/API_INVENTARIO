package controllers

import (
	"API_INVENTARIO/config"
	"API_INVENTARIO/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

// GetAllProveedores retorna todos los proveedores activos
func GetAllProveedores(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id_proveedor, nombre, nit, correo, telefono, direccion, activo,
	          fecha_creacion, fecha_modificacion
	          FROM inventario.proveedores WHERE activo = true`

	rows, err := config.DB.Query(query)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var proveedores []models.Proveedor
	for rows.Next() {
		var p models.Proveedor
		err := rows.Scan(&p.IDProveedor, &p.Nombre, &p.Nit, &p.Correo, &p.Telefono,
			&p.Direccion, &p.Activo, &p.FechaCreacion, &p.FechaModificacion)
		if err != nil {
			continue
		}
		proveedores = append(proveedores, p)
	}

	if proveedores == nil {
		proveedores = []models.Proveedor{}
	}

	respondJSON(w, 200, proveedores)
}

// GetProveedorByID retorna un proveedor por su ID
func GetProveedorByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var p models.Proveedor

	query := `SELECT id_proveedor, nombre, nit, correo, telefono, direccion, activo,
	          fecha_creacion, fecha_modificacion
	          FROM inventario.proveedores WHERE id_proveedor = $1 AND activo = true`

	err := config.DB.QueryRow(query, id).Scan(&p.IDProveedor, &p.Nombre, &p.Nit, &p.Correo,
		&p.Telefono, &p.Direccion, &p.Activo, &p.FechaCreacion, &p.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Proveedor no encontrado"})
		return
	}

	respondJSON(w, 200, p)
}

// CreateProveedor inserta un nuevo proveedor
func CreateProveedor(w http.ResponseWriter, r *http.Request) {
	var p models.Proveedor
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	query := `INSERT INTO inventario.proveedores (nombre, nit, correo, telefono, direccion)
	          VALUES ($1, $2, $3, $4, $5)
	          RETURNING id_proveedor, activo, fecha_creacion, fecha_modificacion`

	err := config.DB.QueryRow(query, p.Nombre, p.Nit, p.Correo, p.Telefono, p.Direccion).Scan(
		&p.IDProveedor, &p.Activo, &p.FechaCreacion, &p.FechaModificacion)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 201, p)
}

// UpdateProveedor actualiza los datos de un proveedor
func UpdateProveedor(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var p models.Proveedor
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	query := `UPDATE inventario.proveedores
	          SET nombre=$1, nit=$2, correo=$3, telefono=$4, direccion=$5,
	          fecha_modificacion=CURRENT_TIMESTAMP
	          WHERE id_proveedor=$6`

	_, err := config.DB.Exec(query, p.Nombre, p.Nit, p.Correo, p.Telefono, p.Direccion, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 200, map[string]string{"message": "Proveedor actualizado correctamente"})
}

// DeleteProveedor realiza borrado lógico de un proveedor
func DeleteProveedor(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	query := `UPDATE inventario.proveedores SET activo=false,
	          fecha_modificacion=CURRENT_TIMESTAMP WHERE id_proveedor=$1`

	_, err := config.DB.Exec(query, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 200, map[string]string{"message": "Proveedor desactivado correctamente"})
}