package controllers

import (
	"API_INVENTARIO/config"
	"API_INVENTARIO/models"
	"encoding/json"
	"net/http"

	"github.com/gorilla/mux"
)

// GetAllProductos retorna todos los productos activos
func GetAllProductos(w http.ResponseWriter, r *http.Request) {
	query := `SELECT id_producto, id_categoria, id_proveedor, codigo, nombre, descripcion,
	          precio_compra, precio_venta, unidad_medida, activo, fecha_creacion, fecha_modificacion
	          FROM inventario.productos WHERE activo = true`

	rows, err := config.DB.Query(query)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var productos []models.Producto
	for rows.Next() {
		var p models.Producto
		err := rows.Scan(&p.IDProducto, &p.IDCategoria, &p.IDProveedor, &p.Codigo,
			&p.Nombre, &p.Descripcion, &p.PrecioCompra, &p.PrecioVenta,
			&p.UnidadMedida, &p.Activo, &p.FechaCreacion, &p.FechaModificacion)
		if err != nil {
			continue
		}
		productos = append(productos, p)
	}

	if productos == nil {
		productos = []models.Producto{}
	}

	respondJSON(w, 200, productos)
}

// GetProductoByID retorna un producto por su ID
func GetProductoByID(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var p models.Producto

	query := `SELECT id_producto, id_categoria, id_proveedor, codigo, nombre, descripcion,
	          precio_compra, precio_venta, unidad_medida, activo, fecha_creacion, fecha_modificacion
	          FROM inventario.productos WHERE id_producto = $1 AND activo = true`

	err := config.DB.QueryRow(query, id).Scan(&p.IDProducto, &p.IDCategoria, &p.IDProveedor,
		&p.Codigo, &p.Nombre, &p.Descripcion, &p.PrecioCompra, &p.PrecioVenta,
		&p.UnidadMedida, &p.Activo, &p.FechaCreacion, &p.FechaModificacion)
	if err != nil {
		respondJSON(w, 404, map[string]string{"error": "Producto no encontrado"})
		return
	}

	respondJSON(w, 200, p)
}

// GetProductosByCategoria filtra productos por categoría
func GetProductosByCategoria(w http.ResponseWriter, r *http.Request) {
	idCategoria := mux.Vars(r)["id_categoria"]

	query := `SELECT id_producto, id_categoria, id_proveedor, codigo, nombre, descripcion,
	          precio_compra, precio_venta, unidad_medida, activo, fecha_creacion, fecha_modificacion
	          FROM inventario.productos WHERE id_categoria = $1 AND activo = true`

	rows, err := config.DB.Query(query, idCategoria)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}
	defer rows.Close()

	var productos []models.Producto
	for rows.Next() {
		var p models.Producto
		err := rows.Scan(&p.IDProducto, &p.IDCategoria, &p.IDProveedor, &p.Codigo,
			&p.Nombre, &p.Descripcion, &p.PrecioCompra, &p.PrecioVenta,
			&p.UnidadMedida, &p.Activo, &p.FechaCreacion, &p.FechaModificacion)
		if err != nil {
			continue
		}
		productos = append(productos, p)
	}

	if productos == nil {
		productos = []models.Producto{}
	}

	respondJSON(w, 200, productos)
}

// CreateProducto inserta un nuevo producto
func CreateProducto(w http.ResponseWriter, r *http.Request) {
	var p models.Producto
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	query := `INSERT INTO inventario.productos
	          (id_categoria, id_proveedor, codigo, nombre, descripcion,
	           precio_compra, precio_venta, unidad_medida)
	          VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	          RETURNING id_producto, activo, fecha_creacion, fecha_modificacion`

	err := config.DB.QueryRow(query,
		p.IDCategoria, p.IDProveedor, p.Codigo, p.Nombre, p.Descripcion,
		p.PrecioCompra, p.PrecioVenta, p.UnidadMedida,
	).Scan(&p.IDProducto, &p.Activo, &p.FechaCreacion, &p.FechaModificacion)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 201, p)
}

// UpdateProducto actualiza los datos de un producto
func UpdateProducto(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]
	var p models.Producto
	if err := json.NewDecoder(r.Body).Decode(&p); err != nil {
		respondJSON(w, 400, map[string]string{"error": "Datos inválidos"})
		return
	}

	query := `UPDATE inventario.productos
	          SET id_categoria=$1, id_proveedor=$2, codigo=$3, nombre=$4, descripcion=$5,
	          precio_compra=$6, precio_venta=$7, unidad_medida=$8,
	          fecha_modificacion=CURRENT_TIMESTAMP
	          WHERE id_producto=$9`

	_, err := config.DB.Exec(query,
		p.IDCategoria, p.IDProveedor, p.Codigo, p.Nombre, p.Descripcion,
		p.PrecioCompra, p.PrecioVenta, p.UnidadMedida, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 200, map[string]string{"message": "Producto actualizado correctamente"})
}

// DeleteProducto realiza borrado lógico de un producto
func DeleteProducto(w http.ResponseWriter, r *http.Request) {
	id := mux.Vars(r)["id"]

	query := `UPDATE inventario.productos SET activo=false,
	          fecha_modificacion=CURRENT_TIMESTAMP WHERE id_producto=$1`

	_, err := config.DB.Exec(query, id)
	if err != nil {
		respondJSON(w, 500, map[string]string{"error": err.Error()})
		return
	}

	respondJSON(w, 200, map[string]string{"message": "Producto desactivado correctamente"})
}