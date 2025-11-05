package routes

import (
	"github.com/gin-gonic/gin"
	"contact-book-API-Golang/handlers"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()
	r.GET("/contacts", handlers.GetContacts)
	r.POST("/contacts", handlers.CreateContact)
	r.GET("/contacts/:id", handlers.GetContact)
	r.GET("/contacts/:id", handlers.UpdateContact)
	r.DELETE("/contacts/:id", handlers.GetContact)
	return r
}
