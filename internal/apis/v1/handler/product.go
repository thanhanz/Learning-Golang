package v1handler

import (
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {

}

var slugRegex = regexp.MustCompile(`^[a-z0-9]+([-.][a-z0-9]+)*$`)


func NewProductHandler() *ProductHandler {
	return &ProductHandler{}
}

func (u *ProductHandler) GetUsersV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Get all products"})
}

func (u *ProductHandler) GetUserBySlugV1(ctx *gin.Context) {

	slug := ctx.Param("slug")

	if !slugRegex.MatchString(slug) {
		ctx.JSON(http.StatusBadRequest, gin.H{"message": "Error slug name"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get product by Slug (V1)",
		"slug": slug,
	})
}

func (u *ProductHandler) PostUser(ctx *gin.Context) {
	ctx.JSON(http.StatusCreated, gin.H{"message": "Post product (V1)"})
}

func (u *ProductHandler) PutUser(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{"message": "Update product (V1)"})
}

func (u *ProductHandler) DeleteUser(ctx *gin.Context) {
	ctx.JSON(http.StatusNoContent, gin.H{"message": "Delete product (V1)"})
}