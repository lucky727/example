package main

import (
	"fmt"
	"net/http"
	"slices"

	"github.com/gin-gonic/gin"
)

type User struct {
	Name   string `json:"Name"`
	Number string `json:"Number"`
	Email  string `json:"Email"`
}

var users = []User{
	{Name: "rahul01", Number: "9123456781", Email: "rahul01@gmail.com"},
	{Name: "neha02", Number: "9123456782", Email: "neha02@gmail.com"},
	{Name: "amit03", Number: "9123456783", Email: "amit03@gmail.com"},
}

func getusers(c *gin.Context) {
	fmt.Println("the current req url is ", c.Request.URL)
	c.IndentedJSON(http.StatusOK, users)
}

func addusers(c *gin.Context) {
	var newuser User

	err := c.BindJSON(&newuser)
	if err != nil {
		fmt.Println("error adding data", err)
		return
	}
	users = append(users, newuser)
	c.IndentedJSON(http.StatusCreated, newuser)
}

func findusers(c *gin.Context) {

	email := c.Query("email")
	name := c.Query("name")

	if name == "" && email == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "please enter a name or email"})
		return
	}
	for _, value := range users {
		if value.Name == name || value.Email == email {
			c.JSON(http.StatusOK, value)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
}

func updateusers(c *gin.Context) {
	var updateuser User

	err := c.BindJSON(&updateuser)
	if err != nil {
		fmt.Println("error updating data", err)
		return
	}
	for i, value := range users {
		if value.Email == updateuser.Email {
			users[i] = updateuser
			c.IndentedJSON(http.StatusOK, updateuser)
			return
		}
	}
	c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})
}

func deleteusers(c *gin.Context) {
	name := c.Query("name")

	for index, user := range users {
		if user.Name == name {
			users = slices.Delete(users, index, index+1)
			c.JSON(http.StatusOK, gin.H{"status": "user deleted"})
			return

		}

	}
	c.JSON(http.StatusNotFound, gin.H{"error": "user not found"})

}

// main function
func main() {
	router := gin.Default()
	router.GET("/", getusers)
	router.GET("/find", findusers)
	router.POST("/add", addusers)
	router.PUT("/update", updateusers)
	router.DELETE("/delete", deleteusers)
	router.Run("127.0.0.1:8000")
}
