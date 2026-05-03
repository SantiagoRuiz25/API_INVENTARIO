package controllers

import (
	"API_INVENTARIO/config"
	"API_INVENTARIO/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

// GetAllStock retorna todo el stock activo
func GetAllStock(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id_stock, id_producto, id_ubicacion, cantidad_actual,
	          cantidad_minima, cantidad_maxima, activo, fecha_creacion, fecha_modificacion
	          FROM inventario.stock WHERE activo = true`

	rows, err := config.DB.Query(query)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var stocks []models.Stock
	for rows.Next() {
		var s models.Stock
		err := rows.Scan(&s.IDStock, &s.IDProducto, &s.IDUbicacion, &s.CantidadActual,
			&s.CantidadMinima, &s.CantidadMaxima, &s.Activo,
			&s.FechaCreacion, &s.FechaModificacion)
		if err != nil {
			continue
		}
		stocks = append(stocks, s)
	}

	if stocks == nil {
		stocks = []models.Stock{}
	}

	respondJSON(w, 200, stocks)
}

// GetStockByID retorna un registro de stock por ID
func GetStockByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var s models.Stock

	query := `SELECT id_stock, id_producto, id_ubicacion, cantidad_actual,
	          cantidad_minima, cantidad_maxima, activo, fecha_creacion, fecha_modificacion
	          FROM inventario.stock WHERE id_stock = $1 AND activo = true`

	err := config.DB.QueryRow(query, id).Scan(&s.IDStock, &s.IDProducto, &s.IDUbicacion,
		&s.CantidadActual, &s.CantidadMinima, &s.CantidadMaxima, &s.Activo,
		&s.FechaCreacion, &s.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Registro de stock no encontrado"})
		return
	}

	respondJSON(w, 200, s)
}

// GetStockByProducto retorna el stock de un producto específico
func GetStockByProducto(w http.ResponseWriter, r *http.Request) {
	idProducto := mux.Vars(r)["id_producto"]

	query := `SELECT id_stock, id_producto, id_ubicacion, cantidad_actual,
	          cantidad_minima, cantidad_maxima, activo, fecha_creacion, fecha_modificacion
	          FROM inventario.stock WHERE id_producto = $1 AND activo = true`

	rows, err := config.DB.Query(query, idProducto)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var stocks []models.Stock
	for rows.Next() {
		var s models.Stock
		err := rows.Scan(&s.IDStock, &s.IDProducto, &s.IDUbicacion, &s.CantidadActual,
			&s.CantidadMinima, &s.CantidadMaxima, &s.Activo,
			&s.FechaCreacion, &s.FechaModificacion)
		if err != nil {
			continue
		}
		stocks = append(stocks, s)
	}

	if stocks == nil {
		stocks = []models.Stock{}
	}

	respondJSON(w, 200, stocks)
}

// GetStockBajoMinimo retorna productos cuyo stock está por debajo del mínimo
func GetStockBajoMinimo(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id_stock, id_producto, id_ubicacion, cantidad_actual,
	          cantidad_minima, cantidad_maxima, activo, fecha_creacion, fecha_modificacion
	          FROM inventario.stock
	          WHERE cantidad_actual < cantidad_minima AND activo = true`

	rows, err := config.DB.Query(query)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var stocks []models.Stock
	for rows.Next() {
		var s models.Stock
		err := rows.Scan(&s.IDStock, &s.IDProducto, &s.IDUbicacion, &s.CantidadActual,
			&s.CantidadMinima, &s.CantidadMaxima, &s.Activo,
			&s.FechaCreacion, &s.FechaModificacion)
		if err != nil {
			continue
		}
		stocks = append(stocks, s)
	}

	if stocks == nil {
		stocks = []models.Stock{}
	}

	respondJSON(w, 200, stocks)
}

// CreateStock crea un registro de stock para un producto en una ubicación
func CreateStock(w http.ResponseWriter, r *http.Request) {
	var s models.Stock
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	query := `INSERT INTO inventario.stock
	          (id_producto, id_ubicacion, cantidad_actual, cantidad_minima, cantidad_maxima)
	          VALUES ($1, $2, $3, $4, $5)
	          RETURNING id_stock, activo, fecha_creacion, fecha_modificacion`

	err := config.DB.QueryRow(query,
		s.IDProducto, s.IDUbicacion, s.CantidadActual, s.CantidadMinima, s.CantidadMaxima,
	).Scan(&s.IDStock, &s.Activo, &s.FechaCreacion, &s.FechaModificacion)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 201, s)
}

// UpdateStock actualiza cantidades de stock
func UpdateStock(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var s models.Stock
	if err := json.NewDecoder(r.Body).Decode(&s); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	query := `UPDATE inventario.stock
	          SET cantidad_actual=$1, cantidad_minima=$2, cantidad_maxima=$3,
	          fecha_modificacion=CURRENT_TIMESTAMP
	          WHERE id_stock=$4`

	_, err := config.DB.Exec(query, s.CantidadActual, s.CantidadMinima, s.CantidadMaxima, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 200, map[string]string{"message": "Stock actualizado correctamente"})
}

// DeleteStock realiza borrado lógico del stock
func DeleteStock(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	query := `UPDATE inventario.stock SET activo=false,
	          fecha_modificacion=CURRENT_TIMESTAMP WHERE id_stock=$1`

	_, err := config.DB.Exec(query, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 200, map[string]string{"message": "Stock desactivado correctamente"})
}