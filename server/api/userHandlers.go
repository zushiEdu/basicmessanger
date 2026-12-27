package api

import (
	"errors"
	"fmt"
	"github.com/gin-gonic/gin"
	"main/databaseOperations"
	"main/smallFunctions"
	"main/types"
	"net/http"
	"strings"
)

func bearerToken(ctx *gin.Context) string {
	return strings.TrimPrefix(ctx.GetHeader("Authorization"), "Bearer ")
}

func CreateUserHandler(ctx *gin.Context) {
	fmt.Println("Got create user request")

	var user types.User
	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(400, gin.H{"message": err.Error()})
		fmt.Println("Could not process request body")
		return
	}

	id, err := databaseOperations.CreateUser(user, databaseOperations.GetDB())
	if err == nil {
		ctx.JSON(http.StatusOK, gin.H{"message": "Success", "id": id})
	} else if errors.Is(err, smallFunctions.ErrPasswordLength) {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	} else {
		// **Should** always be user with email already exists
		ctx.JSON(http.StatusConflict, gin.H{"message": err.Error()})
	}
}

func EditUserHandler(ctx *gin.Context) {
	fmt.Println("Got edit user request")

	db := databaseOperations.GetDB()
	userId, loggedIn := databaseOperations.UserIdFromToken(bearerToken(ctx), db)
	if !loggedIn {
		ctx.JSON(http.StatusForbidden, gin.H{"message": "Invalid token"})
		return
	}

	var user types.User
	if err := ctx.ShouldBindJSON(&user); err != nil {
		ctx.JSON(400, gin.H{"message": err.Error()})
		fmt.Println("Could not process request body")
		return
	}

	user.Id = userId
	err := databaseOperations.EditUser(user, db)
	if err == nil {
		ctx.JSON(http.StatusOK, gin.H{"message": "Success"})
	} else if errors.Is(err, smallFunctions.ErrPasswordLength) {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": err.Error()})
	} else {
		ctx.JSON(http.StatusConflict, gin.H{"message": err.Error()})
	}
}

func GetUserHandler(ctx *gin.Context) {
	fmt.Println("Got get user request")

	mode := ctx.Query("mode")
	email := ctx.Query("email")

	token := bearerToken(ctx)

	db := databaseOperations.GetDB()
	if !databaseOperations.TokenIsValid(token, db) {
		ctx.JSON(http.StatusForbidden, gin.H{"message": "Invalid token"})
		return
	}

	if mode == "single" {
		if email == "" {
			ctx.JSON(http.StatusBadRequest, gin.H{"message": "Email is required"})
			return
		}
		user, err := databaseOperations.GetUser(email, db)
		if err == nil {
			ctx.JSON(http.StatusOK, gin.H{"message": "Success", "data": user})
		} else {
			ctx.JSON(http.StatusConflict, gin.H{"message": err.Error()})
		}
	} else if mode == "multi" {
		list := databaseOperations.GetIdList(token, db)
		ctx.JSON(http.StatusOK, gin.H{"message": "Success", "data": list})
	} else {
		ctx.JSON(http.StatusConflict, gin.H{"message": "Invalid request"})
	}
}

func DeleteUserHandler(ctx *gin.Context) {
	fmt.Println("Got delete user request")

	db := databaseOperations.GetDB()
	userId, loggedIn := databaseOperations.UserIdFromToken(bearerToken(ctx), db)
	if !loggedIn {
		ctx.JSON(http.StatusForbidden, gin.H{"message": "Invalid token"})
		return
	}

	err := databaseOperations.DeleteUser(userId, db)
	if err == nil {
		ctx.JSON(http.StatusOK, gin.H{"message": "Success"})
	} else {
		ctx.JSON(http.StatusConflict, gin.H{"message": err.Error()})
	}
}
