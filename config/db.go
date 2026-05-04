package config

import (
	"database/sql"
	"fmt"
	"log"

	_ "github.com/lib/pq"
)

var DB *sql.DB

func ConnectDB() {
	host     := "localhost"
	port     := 5432
	user     := "postgres"
	password := "postgres"
	dbname   := "API_GESTOCK"
	schema   := "inventario"

	psqlInfo := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s search_path=%s sslmode=disable",
		host, port, user, password, dbname, schema,
	)

	db, err := sql.Open("postgres", psqlInfo)
	if err != nil {
		log.Fatal("error al abrir conexión: ", err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("no se pudo conectar a la base de datos: ", err)
	}

	fmt.Println("Conexión establecida — base de datos:", dbname, "| esquema:", schema)
	DB = db
}