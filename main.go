package main

import (
	"io"
	"net/http"
	"os"
	"github.com/gin-gonic/gin"
)


func main(){
	port := os.Getenv("PORT")

	if port == ""{
		port = "8080"
	}

	r := gin.Default();
	// provided memory address of gin.Context 
	// to avoid copying it
	r.GET("/ping", getData)
	r.GET("/getQueryString", getQueryString)
	r.POST("/check", getDataPost)

	r.Run()
}
func getData(c *gin.Context){
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
}

func getDataPost(c *gin.Context){
	body := c.Request.Body
	value, _ := io.ReadAll(body)

	c.JSON(200, gin.H{
		"data": "Hi I am POST method from GIN Framework",
		"bodyData": string(value),
	})

}

// http://localhost:8080/getQueryString?name=Mark&age=30
func getQueryString(c *gin.Context){
	name := c.Query("name")
	age := c.Query("age")
	c.JSON(200, gin.H{
		"data": "Hi i am GIN Framework",
		"name": name,
		"age": age,
	})

}