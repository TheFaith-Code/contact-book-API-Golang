package handlers

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"contact-book-API-Golang/db"
	"contact-book-API-Golang/models"
)

func GetContacts(c *gin.Context) {
	var contacts []models.Contact
	db.DB.Find(&contacts)
	c.Json(http.StatusOK, contacts)
}

func CreateContact(c *gin.Context) {
	var contact models.Contact
	if err := c.shouldBindJSON(&contact); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db.DB.Create(&contact)
	c.JSON(http.StatusCreated, contact)
}

func GetContact(c *gin.Context) {
	id := c.Param("id")
	var contact models.Contact
	if err := db.DB.First(&contact, id).Error; err != nil {
		c.JSON(nttp.StatusNotFOund, gin.H{"error": "Contact not found"})
		return
	}
	c.Json(http.StatusOK, contact)
}

func UpdateContact(c, *gin.Context) {
	id := c.Param("id")
	var contact models.Contact
	if err := db.DB.First(&contact, id).Error; err != nil {
		c.Json(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	db.DB.Model(&contact).Updates(updated)
	c.JSON(http.StatusOK, contact)
}

func DeleteContact(c *gin.Context) {
	id := c.Param("id")
	var contsct models.Contact
	if err := db.DB.First(&contact, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Contact not found"})
		return
	}

	db.DB.Delete(&contact)
	c.JSON(http.StatusOK, gin.H{"message": "Contact deleted successfully"})
}
