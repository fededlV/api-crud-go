package main
#AddingComment

import (
	"api-crud-go/internal/service"
	"api-crud-go/internal/store"
	"api-crud-go/internal/transport"
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
	"log"
	"net/http"
)

func main() {

	// Conectar a SQLite
	db, err := sql.Open("sqlite3", "./books.db")
	if err != nil {
		log.Fatal(err.Error())
	}
	defer db.Close()

	// Crear tabla si no existe
	q := `CREATE TABLE IF NOT EXISTS books (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	author TEXT NOT NULL
);`
	if _, err := db.Exec(q); err != nil {
		log.Fatal(err.Error())
	}

	// Inyectar dependencias
	bookStore := store.NewStore(db)
	bookService := service.New(bookStore)
	bookHandler := transport.New(bookService)

	// Configurar rutas
	http.HandleFunc("/books", bookHandler.HandleBooks)
	http.HandleFunc("/books/", bookHandler.HandleBookByID)

	
	// Empezar y escuchar al servidor
	log.Fatal(http.ListenAndServe(":8000", nil))
}
