package main

import (
	"contact-book-API-Golang/db"
	"contact-book-API-Golang/routes"
	"log"
)

func main() {
	db.InitDB()
	r := routes.SetupRouter()
	log.Println("Server running on http://localhost:8080")
	r.Run(":8080")
}
