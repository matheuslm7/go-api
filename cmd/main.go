package main

import (
	"github.com/gin-gonic/gin"
	"go-api/controller"
	"go-api/repository"
	"go-api/usecase"
	"go-api/db_connect"
)

func main() {
	server := gin.Default()

	dbConnection, err := db_connect.ConnectDB()
	if err != nil {
		panic(err)
	}

	ProductRepository := repository.NewProductRepository(dbConnection)

	ProductUsecase := usecase.NewProductUsecase(ProductRepository)

	ProductController := controller.NewProductController(ProductUsecase)


	server.GET("/v1/ping", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"message": "pong",
		})
	})

	server.GET("/v1/products", ProductController.GetProducts)

	server.POST("/v1/product", ProductController.CreateProduct)

	server.GET("/v1/product/:id", ProductController.GetProduct)

	server.PUT("/v1/product/:id", ProductController.UpdateProduct)

	server.DELETE("/v1/product/:id", ProductController.DeleteProduct)


	server.Run(":8080")
}