package main

import (
	"github.com/gin-gonic/gin"
	"github.com/yancarlodev/event-booking/db"
	"github.com/yancarlodev/event-booking/models"
	"net/http"
)

func main() {
	db.InitDB()

	server := gin.Default()

	server.GET("/events", getEvents)
	server.POST("/events", createEvent)

	server.Run(":8081")
}

func getEvents(ctx *gin.Context) {
	events, err := models.GetAllEvents()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, &gin.H{"message": "error when retrieving the events"})
		return
	}

	ctx.JSON(http.StatusOK, &events)
}

func createEvent(ctx *gin.Context) {
	var event models.Event
	err := ctx.ShouldBindJSON(&event)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, &gin.H{"message": "error parsing body", "error": err.Error()})
		return
	}

	event.UserId = 1

	err = event.Save()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, &gin.H{"message": "error when creating the event"})
		return
	}

	ctx.JSON(http.StatusCreated, &gin.H{"event": &event, "message": "event created"})
}
