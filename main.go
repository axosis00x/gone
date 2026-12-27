package main

import (
	"strconv"

	"github.com/gin-gonic/gin"
)

type Book struct {
	ID        int    `json:"id"`
	Title     string `json:"title" binding:"required"`
	Author    string `json:"author" binding:"required"`
	Available bool   `json:"available"`
}

var books = []Book{}
var nextID = 1

// findBook returns the book's position in the slice, or -1 if not found
func findBook(idParam string) int {
	id, err := strconv.Atoi(idParam)
	if err != nil {
		return -1
	}
	for i, b := range books {
		if b.ID == id {
			return i
		}
	}
	return -1
}

func main() {
	router := gin.Default()

	router.GET("/", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "welcome to book api"})
	})

	router.GET("/books", func(c *gin.Context) {
		c.JSON(200, books)
	})

	router.GET("/books/:id", func(c *gin.Context) {
		i := findBook(c.Param("id"))
		if i == -1 {
			c.JSON(404, gin.H{"error": "book not found"})
			return
		}
		c.JSON(200, books[i])
	})

	router.POST("/books", func(c *gin.Context) {
		var book Book
		if err := c.ShouldBindJSON(&book); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		book.ID = nextID
		nextID++
		books = append(books, book)
		c.JSON(201, book)
	})

	router.PUT("/books/:id", func(c *gin.Context) {
		i := findBook(c.Param("id"))
		if i == -1 {
			c.JSON(404, gin.H{"error": "book not found"})
			return
		}
		var updated Book
		if err := c.ShouldBindJSON(&updated); err != nil {
			c.JSON(400, gin.H{"error": err.Error()})
			return
		}
		updated.ID = books[i].ID
		books[i] = updated
		c.JSON(200, updated)
	})

	router.DELETE("/books/:id", func(c *gin.Context) {
		i := findBook(c.Param("id"))
		if i == -1 {
			c.JSON(404, gin.H{"error": "book not found"})
			return
		}
		books = append(books[:i], books[i+1:]...)
		c.JSON(200, gin.H{"message": "book deleted"})
	})

	if err := router.Run(":8080"); err != nil {
		println("the router encountered an error while running:", err.Error())
	}
}
