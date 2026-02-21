package routes

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/yancarlodev/event-booking/models"
	"github.com/yancarlodev/event-booking/utils"
)

func createUser(ctx *gin.Context) {
	var user models.User
	err := ctx.ShouldBindJSON(&user)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, &gin.H{"message": "error parsing body"})
		return
	}

	err = user.Save()
	if err != nil {
		fmt.Println(err)
		ctx.JSON(http.StatusInternalServerError, &gin.H{"message": "error saving user"})
		return
	}

	ctx.JSON(http.StatusCreated, &gin.H{
		"user":    &user,
		"message": "user created with success",
	})
}

func login(ctx *gin.Context) {
	var user models.User
	err := ctx.ShouldBindJSON(&user)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, &gin.H{"message": "could not parse body"})
		return
	}

	err = user.ValidateCredentials()
	if err != nil {
		ctx.JSON(http.StatusUnauthorized, &gin.H{"message": "email or password invalid"})
		return
	}

	token, err := utils.GenerateToken(user.Email, user.Id)
	if err != nil {
		ctx.JSON(http.StatusInternalServerError, &gin.H{"message": "email or password invalid"})
	}

	ctx.JSON(http.StatusOK, &gin.H{"message": "logged in", "token": token})
}
