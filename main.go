package main

import (
	"api-rest/internal/service"
	"api-rest/internal/store"
	"api-rest/internal/transport"
	"database/sql"
	"fmt"
	"log"
	"net/http"

	_ "github.com/mattn/go-sqlite3"
)

func main() {
	// Connect DB

	// Create table IF dont exists
	db, err := sql.Open("sqlite3", "./db/books.db")
	if err != nil {
		log.Fatalln(err.Error())
	}

	defer db.Close()

	q := `CREATE TABLE IF NOT EXISTS books (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    title TEXT NOT NULL,
    autor TEXT NOT NULL
    )`

	if _, err := db.Exec(q); err != nil {
		log.Fatal(err.Error())
	}

	// Inyectar nuestra dependencias
	bookStore := store.New(db)
	bookService := service.New(bookStore)
	bookHandler := transport.New(bookService)

	// Configurar las rutas
	http.HandleFunc("/books", bookHandler.HandleBooks)
	http.HandleFunc("/books/", bookHandler.HandleBookById)
	//Empezar y escuchar servidor
	fmt.Println("Server running...")
	log.Fatal(http.ListenAndServe(":8001", nil))

}
