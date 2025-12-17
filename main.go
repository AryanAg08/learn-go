package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/AryanAg08/Simplified-Splitwise/cache"
	controllers "github.com/AryanAg08/Simplified-Splitwise/controller"
	"github.com/AryanAg08/Simplified-Splitwise/db"
	"github.com/gin-gonic/gin"
)

func main() {

	db.ConnectMongo()
	cache.ConnectRedis()
	// Create a Gin router with default middleware (logger and recovery)
	r := gin.Default()

	// Define a simple GET endpoint
	r.GET("/ping", func(c *gin.Context) {
		// Return JSON response
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})

	})

	r.GET("/me/:id/:new_id", func(c *gin.Context) {
		var id = c.Param("id")
		var id2 = c.Param("new_id")
		c.JSON(http.StatusOK, gin.H{
			"user_id": id,
			"new_id":  id2,
		})

	})

	r.POST("/mee", func(c *gin.Context) {
		// email, pass --> body
		type meRequest struct {
			Email    string `json:"email" binding:"required"` // Name type  json = frontend_body_name , binding --> required
			Password string `json:"password"`
		}

		var body meRequest // giving a variable

		// error if binding failed!!
		if err := c.BindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

			return
		}

		c.JSON(http.StatusOK, gin.H{
			"email": body.Email,
			"pass":  body.Password,
		})
	})

	r.PUT("/mee", func(c *gin.Context) {
		// email, pass --> body
		type meRequest struct {
			Email    string `json:"email" binding:"required"` // Name type  json = frontend_body_name , binding --> required
			Password string `json:"password"`
		}

		var body meRequest // giving a variable

		// error if binding failed!!
		if err := c.BindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

			return
		}

		c.JSON(http.StatusOK, gin.H{
			"email": body.Email,
			"pass":  body.Password,
		})
	})

	// subset of PUT --> only change the main fields!!
	r.PATCH("/mee", func(c *gin.Context) {
		// email, pass --> body
		type meRequest struct {
			Email    string `json:"email" binding:"required"` // Name type  json = frontend_body_name , binding --> required
			Password string `json:"password"`
		}

		var body meRequest // giving a variable

		// error if binding failed!!
		if err := c.BindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})

			return
		}

		c.JSON(http.StatusOK, gin.H{
			"email": body.Email,
			"pass":  body.Password,
		})
	})

	r.DELETE("/me/:id", func(c *gin.Context) {
		id := c.Param("id")

		c.JSON(http.StatusOK, gin.H{
			"message": fmt.Sprintf("deleted the id %v", id),
		})
	})

	notesController := &controllers.NotesControllers{}
	notesController.InitNotesControllerRoutes(r)

	// Start server on port 8080 (default)
	// Server will listen on 0.0.0.0:8080 (localhost:8080 on Windows)
	if err := r.Run(":5000"); err != nil {
		log.Fatalf("failed to run server: %v", err)
	}
}
