package controllers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"github.com/AryanAg08/Simplified-Splitwise/cache"
	"github.com/AryanAg08/Simplified-Splitwise/models"
	"github.com/AryanAg08/Simplified-Splitwise/services"
	"github.com/gin-gonic/gin"
)

type NotesControllers struct {
	notesService services.NotesService
}

func (n *NotesControllers) InitNotesControllerRoutes(router *gin.Engine) {
	notes := router.Group("/notes")

	notes.GET("/me", n.GetNotes())
	notes.POST("/me", n.CreateNotes())
	notes.GET("/me/:id", n.GetNotesById())
	notes.GET("/recent", n.GetRecentNote())
}

func (n *NotesControllers) GetRecentNote() gin.HandlerFunc {
	return func(c *gin.Context) {

		cached, err := cache.RedisClient.
			Get(cache.Ctx, "note:recent").
			Result()

		if err == nil {
			var notes models.Note
			fmt.Println(cached)

			json.Unmarshal([]byte(cached), &notes)

			c.JSON(http.StatusOK, gin.H{
				"source": "redis",
				"data":   notes,
			})
			return
		}

		//  handle cache miss
		c.JSON(http.StatusOK, gin.H{
			"message": "no cached data found",
		})
	}
}

func (n *NotesControllers) GetNotesById() gin.HandlerFunc {
	return func(c *gin.Context) {

		id := c.Param("id")

		Id, er := strconv.Atoi(id)

		if er != nil {
			return
		}

		note, err := n.notesService.GetNotesServiceAsId(Id)

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})
			return
		}

		c.JSON(http.StatusOK, gin.H{
			"data": note,
		})
	}
}

func (n *NotesControllers) CreateNotes() gin.HandlerFunc {
	return func(c *gin.Context) {

		type Body struct {
			Id   int    `json:"id" binding:"required"`
			Name string `json:"name" binding:"required"`
		}

		var body Body

		if err := c.ShouldBindJSON(&body); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{
				"error": err.Error(),
			})
			return
		}

		n.notesService.CreateNotesService(body.Id, body.Name)

		notes, err := n.notesService.GetNotesService()

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})
		}

		c.JSON(http.StatusOK, gin.H{
			"data": notes,
		})
	}
}

func (n *NotesControllers) GetNotes() gin.HandlerFunc {
	return func(c *gin.Context) {
		notes, err := n.notesService.GetNotesService()

		if err != nil {
			c.JSON(http.StatusNotFound, gin.H{
				"error": err.Error(),
			})
		}

		c.JSON(http.StatusOK, gin.H{
			"data": notes,
		})
		// c.JSON(http.StatusOK, gin.H{
		// 	"data": n.notesService.GetNotesService(),
		// })
	}
}
