package controllers

import (
	"API_INVENTARIO/config"
	"API_INVENTARIO/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

// GetAllCategorias retorna todas las categorías activas
func GetAllCategorias(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id_categoria, nombre, descripcion, activo, fecha_creacion, fecha_modificacion
	          FROM inventario.categorias WHERE activo = true`

	rows, err := config.DB.Query(query)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var categorias []models.Categoria
	for rows.Next() {
		var c models.Categoria
		err := rows.Scan(&c.IDCategoria, &c.Nombre, &c.Descripcion, &c.Activo,
			&c.FechaCreacion, &c.FechaModificacion)
		if err != nil {
			continue
		}
		categorias = append(categorias, c)
	}

	if categorias == nil {
		categorias = []models.Categoria{}
	}

	respondJSON(w, 200, categorias)
}

// GetCategoriaByID retorna una categoría por su ID
func GetCategoriaByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var c models.Categoria

	query := `SELECT id_categoria, nombre, descripcion, activo, fecha_creacion, fecha_modificacion
	          FROM inventario.categorias WHERE id_categoria = $1 AND activo = true`

	err := config.DB.QueryRow(query, id).Scan(&c.IDCategoria, &c.Nombre, &c.Descripcion,
		&c.Activo, &c.FechaCreacion, &c.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Categoría no encontrada"})
		return
	}

	respondJSON(w, 200, c)
}

// CreateCategoria inserta una nueva categoría
func CreateCategoria(w http.ResponseWriter, r *http.Request) {
	var c models.Categoria
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	query := `INSERT INTO inventario.categorias (nombre, descripcion)
	          VALUES ($1, $2) RETURNING id_categoria, activo, fecha_creacion, fecha_modificacion`

	err := config.DB.QueryRow(query, c.Nombre, c.Descripcion).Scan(
		&c.IDCategoria, &c.Activo, &c.FechaCreacion, &c.FechaModificacion)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 201, c)
}

// UpdateCategoria actualiza los datos de una categoría
func UpdateCategoria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var c models.Categoria
	if err := json.NewDecoder(r.Body).Decode(&c); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	query := `UPDATE inventario.categorias SET nombre=$1, descripcion=$2,
	          fecha_modificacion=CURRENT_TIMESTAMP WHERE id_categoria=$3`

	_, err := config.DB.Exec(query, c.Nombre, c.Descripcion, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 200, map[string]string{"message": "Categoría actualizada correctamente"})
}

// DeleteCategoria realiza borrado lógico de una categoría
func DeleteCategoria(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	query := `UPDATE inventario.categorias SET activo=false,
	          fecha_modificacion=CURRENT_TIMESTAMP WHERE id_categoria=$1`

	_, err := config.DB.Exec(query, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 200, map[string]string{"message": "Categoría desactivada correctamente"})
}