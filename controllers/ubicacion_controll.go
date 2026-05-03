package controllers

import (
	"API_INVENTARIO/config"
	"API_INVENTARIO/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

// GetAllUbicaciones retorna todas las ubicaciones activas
func GetAllUbicaciones(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id_ubicacion, nombre, descripcion, capacidad, activo,
	          fecha_creacion, fecha_modificacion
	          FROM inventario.ubicaciones WHERE activo = true`

	rows, err := config.DB.Query(query)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var ubicaciones []models.Ubicacion
	for rows.Next() {
		var u models.Ubicacion
		err := rows.Scan(&u.IDUbicacion, &u.Nombre, &u.Descripcion, &u.Capacidad,
			&u.Activo, &u.FechaCreacion, &u.FechaModificacion)
		if err != nil {
			continue
		}
		ubicaciones = append(ubicaciones, u)
	}

	if ubicaciones == nil {
		ubicaciones = []models.Ubicacion{}
	}

	respondJSON(w, 200, ubicaciones)
}

// GetUbicacionByID retorna una ubicación por su ID
func GetUbicacionByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var u models.Ubicacion

	query := `SELECT id_ubicacion, nombre, descripcion, capacidad, activo,
	          fecha_creacion, fecha_modificacion
	          FROM inventario.ubicaciones WHERE id_ubicacion = $1 AND activo = true`

	err := config.DB.QueryRow(query, id).Scan(&u.IDUbicacion, &u.Nombre, &u.Descripcion,
		&u.Capacidad, &u.Activo, &u.FechaCreacion, &u.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Ubicación no encontrada"})
		return
	}

	respondJSON(w, 200, u)
}

// CreateUbicacion inserta una nueva ubicación
func CreateUbicacion(w http.ResponseWriter, r *http.Request) {
	var u models.Ubicacion
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	query := `INSERT INTO inventario.ubicaciones (nombre, descripcion, capacidad)
	          VALUES ($1, $2, $3)
	          RETURNING id_ubicacion, activo, fecha_creacion, fecha_modificacion`

	err := config.DB.QueryRow(query, u.Nombre, u.Descripcion, u.Capacidad).Scan(
		&u.IDUbicacion, &u.Activo, &u.FechaCreacion, &u.FechaModificacion)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 201, u)
}

// UpdateUbicacion actualiza los datos de una ubicación
func UpdateUbicacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var u models.Ubicacion
	if err := json.NewDecoder(r.Body).Decode(&u); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	query := `UPDATE inventario.ubicaciones
	          SET nombre=$1, descripcion=$2, capacidad=$3,
	          fecha_modificacion=CURRENT_TIMESTAMP
	          WHERE id_ubicacion=$4`

	_, err := config.DB.Exec(query, u.Nombre, u.Descripcion, u.Capacidad, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 200, map[string]string{"message": "Ubicación actualizada correctamente"})
}

// DeleteUbicacion realiza borrado lógico de una ubicación
func DeleteUbicacion(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	query := `UPDATE inventario.ubicaciones SET activo=false,
	          fecha_modificacion=CURRENT_TIMESTAMP WHERE id_ubicacion=$1`

	_, err := config.DB.Exec(query, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 200, map[string]string{"message": "Ubicación desactivada correctamente"})
}