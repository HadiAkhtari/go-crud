package main

import (
	"github.com/HadiAkhtari/go-crud/initializers"
	"github.com/HadiAkhtari/go-crud/models"
)

func init() {
	initializers.LoadEnvVariables()
	initializers.ConnectToDB()

}

func main() {
	initializers.DB.AutoMigrate(&models.Post{})

}
