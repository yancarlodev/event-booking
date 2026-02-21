package routes

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yancarlodev/event-booking/models"
)

func updateEventById(ctx *gin.Context) {
	id := ctx.Param("id")
	parsedId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, &gin.H{"message": "could not parse event id"})
		return
	}

	event, err := models.GetEventById(parsedId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, &gin.H{"message": "error getting event"})
		return
	}

	var updatedEvent models.Event
	updatedEvent.Id = parsedId
	err = ctx.ShouldBindJSON(&updatedEvent)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, &gin.H{"message": "error parsing body"})
		return
	}

	userId := ctx.GetInt64("userId")
	if event.UserId != userId {
		ctx.JSON(http.StatusForbidden, &gin.H{"message": "forbidden access"})
		return
	}

	err = updatedEvent.Update()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, &gin.H{"message": "failed to update event"})
		return
	}

	ctx.JSON(http.StatusOK, &gin.H{"message": "event updated with success"})
}

func getEventById(ctx *gin.Context) {
	id := ctx.Param("id")
	parsedId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, &gin.H{"message": "error parsing event id"})
		return
	}

	event, err := models.GetEventById(parsedId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, &gin.H{"message": "could not get event"})
		return
	}

	ctx.JSON(http.StatusOK, &event)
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

	userId := ctx.GetInt64("userId")
	event.UserId = userId

	err = event.Save()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, &gin.H{"message": "error when creating the event"})
		return
	}

	ctx.JSON(http.StatusCreated, &gin.H{"event": &event, "message": "event created"})
}

func deleteById(ctx *gin.Context) {
	id := ctx.Param("id")
	parsedId, err := strconv.ParseInt(id, 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, &gin.H{"message": "could not parse event id"})
		return
	}

	event, err := models.GetEventById(parsedId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, &gin.H{"message": "could not found event"})
		return
	}

	userId := ctx.GetInt64("userId")
	if event.UserId != userId {
		ctx.JSON(http.StatusForbidden, &gin.H{"message": "forbidden access"})
		return
	}

	err = event.Delete()
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, &gin.H{"message": "could not delete event"})
	}

	ctx.JSON(http.StatusNoContent, nil)
}
