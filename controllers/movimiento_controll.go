package controllers

import (
	"API_INVENTARIO/config"
	"API_INVENTARIO/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

// GetAllMovimientos retorna todos los movimientos registrados
func GetAllMovimientos(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id_movimiento, id_producto, id_usuario, id_ubicacion,
	          tipo_movimiento, cantidad, motivo, fecha_movimiento, fecha_creacion
	          FROM inventario.movimientos ORDER BY fecha_movimiento DESC`

	rows, err := config.DB.Query(query)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var movimientos []models.Movimiento
	for rows.Next() {
		var m models.Movimiento
		err := rows.Scan(&m.IDMovimiento, &m.IDProducto, &m.IDUsuario, &m.IDUbicacion,
			&m.TipoMovimiento, &m.Cantidad, &m.Motivo,
			&m.FechaMovimiento, &m.FechaCreacion)
		if err != nil {
			continue
		}
		movimientos = append(movimientos, m)
	}

	if movimientos == nil {
		movimientos = []models.Movimiento{}
	}

	respondJSON(w, 200, movimientos)
}

// GetMovimientoByID retorna un movimiento por su ID
func GetMovimientoByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var m models.Movimiento

	query := `SELECT id_movimiento, id_producto, id_usuario, id_ubicacion,
	          tipo_movimiento, cantidad, motivo, fecha_movimiento, fecha_creacion
	          FROM inventario.movimientos WHERE id_movimiento = $1`

	err := config.DB.QueryRow(query, id).Scan(&m.IDMovimiento, &m.IDProducto, &m.IDUsuario,
		&m.IDUbicacion, &m.TipoMovimiento, &m.Cantidad, &m.Motivo,
		&m.FechaMovimiento, &m.FechaCreacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Movimiento no encontrado"})
		return
	}

	respondJSON(w, 200, m)
}

// GetMovimientosByProducto retorna todos los movimientos de un producto
func GetMovimientosByProducto(w http.ResponseWriter, r *http.Request) {
	idProducto := mux.Vars(r)["id_producto"]

	query := `SELECT id_movimiento, id_producto, id_usuario, id_ubicacion,
	          tipo_movimiento, cantidad, motivo, fecha_movimiento, fecha_creacion
	          FROM inventario.movimientos WHERE id_producto = $1
	          ORDER BY fecha_movimiento DESC`

	rows, err := config.DB.Query(query, idProducto)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var movimientos []models.Movimiento
	for rows.Next() {
		var m models.Movimiento
		err := rows.Scan(&m.IDMovimiento, &m.IDProducto, &m.IDUsuario, &m.IDUbicacion,
			&m.TipoMovimiento, &m.Cantidad, &m.Motivo,
			&m.FechaMovimiento, &m.FechaCreacion)
		if err != nil {
			continue
		}
		movimientos = append(movimientos, m)
	}

	if movimientos == nil {
		movimientos = []models.Movimiento{}
	}

	respondJSON(w, 200, movimientos)
}

// CreateMovimiento registra un nuevo movimiento y actualiza el stock automáticamente
func CreateMovimiento(w http.ResponseWriter, r *http.Request) {
	var m models.Movimiento
	if err := json.NewDecoder(r.Body).Decode(&m); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	// Validar tipo de movimiento
	if m.TipoMovimiento != "entrada" && m.TipoMovimiento != "salida" && m.TipoMovimiento != "ajuste" {
		respondJSON(w, 400, map[string]string{"error": "tipo_movimiento debe ser: entrada, salida o ajuste"})
		return
	}

	// Iniciar transacción para registrar movimiento y actualizar stock juntos
	tx, err := config.DB.Begin()
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	// Insertar movimiento
	queryMov := `INSERT INTO inventario.movimientos
	             (id_producto, id_usuario, id_ubicacion, tipo_movimiento, cantidad, motivo)
	             VALUES ($1, $2, $3, $4, $5, $6)
	             RETURNING id_movimiento, fecha_movimiento, fecha_creacion`

	err = tx.QueryRow(queryMov,
		m.IDProducto, m.IDUsuario, m.IDUbicacion,
		m.TipoMovimiento, m.Cantidad, m.Motivo,
	).Scan(&m.IDMovimiento, &m.FechaMovimiento, &m.FechaCreacion)
	if err != nil {
		tx.Rollback()
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	// Actualizar stock según tipo de movimiento
	var queryStock string
	switch m.TipoMovimiento {
	case "entrada":
		queryStock = `UPDATE inventario.stock
		              SET cantidad_actual = cantidad_actual + $1,
		              fecha_modificacion = CURRENT_TIMESTAMP
		              WHERE id_producto = $2 AND id_ubicacion = $3`
	case "salida":
		queryStock = `UPDATE inventario.stock
		              SET cantidad_actual = cantidad_actual - $1,
		              fecha_modificacion = CURRENT_TIMESTAMP
		              WHERE id_producto = $2 AND id_ubicacion = $3`
	case "ajuste":
		queryStock = `UPDATE inventario.stock
		              SET cantidad_actual = $1,
		              fecha_modificacion = CURRENT_TIMESTAMP
		              WHERE id_producto = $2 AND id_ubicacion = $3`
	}

	_, err = tx.Exec(queryStock, m.Cantidad, m.IDProducto, m.IDUbicacion)
	if err != nil {
		tx.Rollback()
		respondJSON(w, 500, map[string]string{"error": "Error al actualizar stock: " + err.Error()})
		return
	}

	err = tx.Commit()
	if err != nil {
		tx.Rollback()
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 201, m)
}