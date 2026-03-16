package main

import (
	"fmt"
	"log"
	"net/http"

	"godb/database"
	"godb/handlers"
)

func main() {
	database.Connect()
	r := http.NewServeMux()

	r.HandleFunc("/user", handlers.CreateUserHandler)

	fmt.Println("Server starting on :8080")
	err := http.ListenAndServe(":8080", r)
	if err != nil {
		log.Fatal(err)
	}
}
