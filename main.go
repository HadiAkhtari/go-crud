package main

import (
	"fmt"
	"github.com/HadiAkhtari/go-crud/controllers"
	"github.com/HadiAkhtari/go-crud/initializers"
	"github.com/gin-gonic/gin"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()
}

func main() {
	server := gin.Default()

	server.POST("/posts", controllers.PostCreate)
	server.GET("/posts", controllers.PostsIndex)
	server.GET("/posts/:id", controllers.PostsShow)
	server.PUT("/posts/:id", controllers.PostUpdate)
	server.DELETE("/posts/:id", controllers.PostDelete)
	fmt.Println("server is running...")
	server.Run()
}
