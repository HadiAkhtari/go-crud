package controllers

import (
	"github.com/HadiAkhtari/go-crud/initializers"
	"github.com/HadiAkhtari/go-crud/models"
	"github.com/gin-gonic/gin"
	"net/http"
)

func PostCreate(ctx *gin.Context) {
	//get dara from req body
	var body struct {
		Body  string
		Title string
	}
	err := ctx.Bind(&body)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	//create a post
	post := models.Post{Title: body.Title, Body: body.Body}
	result := initializers.DB.Create(&post)
	if result.Error != nil {
		ctx.JSON(http.StatusInternalServerError, gin.H{"error": result.Error.Error()})
		return
	}

	//return it
	ctx.JSON(http.StatusCreated, gin.H{"post": post})
}

func PostsIndex(ctx *gin.Context) {
	//Get the posts
	var posts []models.Post
	initializers.DB.Find(&posts)
	//Respond with them
	ctx.JSON(200, gin.H{
		"posts": posts,
	})
}

func PostsShow(ctx *gin.Context) {
	//Get id off url
	id := ctx.Param("id")
	//Get the data
	var post models.Post
	initializers.DB.First(&post, id)

	//Respond with them
	ctx.JSON(200, gin.H{
		"post": post,
	})
}

func PostUpdate(ctx *gin.Context) {
	//Get id off url
	id := ctx.Param("id")
	//Get the data of req body
	var body struct {
		Body  string
		Title string
	}
	err := ctx.Bind(&body)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	//Find the post were updating
	var post models.Post
	initializers.DB.First(&post, id)
	//update it

	initializers.DB.Model(&post).Updates(models.Post{Title: body.Title, Body: body.Body})

	//respond with them
	ctx.JSON(200, gin.H{
		"post": post,
	})
}

func PostDelete(ctx *gin.Context) {
	//Get the id off url
	id := ctx.Param("id")
	//Delete
	initializers.DB.Delete(&models.Post{}, id)
	//Respond
	ctx.Status(200)
}
