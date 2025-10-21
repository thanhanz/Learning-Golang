package main

import (
	v1handler "starter-golang/internal/apis/v1/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	v1Apis := r.Group("/api/v1")
	{
		user := v1Apis.Group("/users")
		{
			userHandlerV1 := v1handler.NewUserHandler()
			user.GET("/", userHandlerV1.GetUsersV1)
			user.GET("/:id", userHandlerV1.GetUserByIdV1)
			user.GET("/admin/:uuid", userHandlerV1.GetUserByUuidV1)
			user.POST("/", userHandlerV1.PostUser)
			user.PUT("/:id", userHandlerV1.PutUser)
			user.DELETE("/:id", userHandlerV1.DeleteUser)
		}

		product := v1Apis.Group("/products")
		{
			productHandlerV1 := v1handler.NewProductHandler()
			product.GET("/", productHandlerV1.GetUsersV1)
			product.GET("/:slug", productHandlerV1.GetUserBySlugV1)
			product.POST("/", productHandlerV1.PostUser)
			product.PUT("/:id", productHandlerV1.PutUser)
			product.DELETE("/:id", productHandlerV1.DeleteUser)
		}
	}

	r.Run(":8081")
}
