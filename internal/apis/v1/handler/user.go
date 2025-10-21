package v1handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (u *UserHandler) GetUsersV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Get all users"})
}

func (u *UserHandler) GetUserByIdV1(ctx *gin.Context) {

	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Error convert idStr to id numberic"})
		return
	}

	if id <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Id must be positive"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get user by id (V1)",
		"user_id": id,
	})
}

func (u *UserHandler) GetUserByUuidV1(ctx *gin.Context) {

	uuidStr := ctx.Param("uuid")
	_, err := uuid.Parse(uuidStr)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Error convert idStr to UUID"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get user by UUID (V1)",
		"user_id": uuidStr,
	})
}

func (u *UserHandler) PostUser(ctx *gin.Context) {
	ctx.JSON(http.StatusCreated, gin.H{"message": "Post user (V1)"})
}

func (u *UserHandler) PutUser(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Update user (V1)"})
}

func (u *UserHandler) DeleteUser(ctx *gin.Context) {
	ctx.JSON(http.StatusNoContent, gin.H{"message": "Delete user (V1)"})
}
