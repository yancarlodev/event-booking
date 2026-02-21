package routes

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/yancarlodev/event-booking/models"
)

func registerForEvent(ctx *gin.Context) {
	userId := ctx.GetInt64("userId")
	eventId, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, &gin.H{"message": "could not parse event id"})
		return
	}

	event, err := models.GetEventById(eventId)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, &gin.H{"message": "could not find event"})
		return
	}

	err = event.Register(userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, &gin.H{"message": "there was an error when registering to event"})
		return
	}

	ctx.JSON(http.StatusCreated, &gin.H{"message": "registered with success"})
}

func cancelRegistration(ctx *gin.Context) {
	userId := ctx.GetInt64("userId")
	eventId, err := strconv.ParseInt(ctx.Param("id"), 10, 64)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, &gin.H{"message": "there was an error parsing the event id"})
		return
	}

	var event models.Event
	event.Id = eventId

	err = event.Unregister(userId)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, &gin.H{"message": "there was and error canceling the registration"})
		return
	}

	ctx.JSON(http.StatusNoContent, nil)
}
