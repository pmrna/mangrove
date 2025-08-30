// api
package main

import (
	"net/http"
	"slices"
	"strconv"

	"github.com/gin-gonic/gin"
)

type user struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
	Bio      string `json:"bio"`
}

// example users for test
var users = []user{
	{ID: 1, Username: "johndoe1", Bio: "I am john doe"},
	{ID: 2, Username: "johndoe2", Bio: "I am john doe 2"},
	{ID: 3, Username: "johndoe3", Bio: "I am john doe 3"},
}

var errNotFound = "404 The resource you asked for doesn't exist"
var invalidRequest = "400 Bad Request"

func getUsers(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, users)
}

func getUser(c *gin.Context) {
	paramID := c.Param("id")
	parsedID, err := strconv.Atoi(paramID)

	if err != nil {
		c.IndentedJSON(http.StatusBadRequest, invalidRequest)
		return
	} else if parsedID <= 0 {
		c.IndentedJSON(http.StatusBadRequest, invalidRequest)
		return
	}

	userID := slices.IndexFunc(users, func(c user) bool { return c.ID == parsedID })

	if userID == -1 {
		c.IndentedJSON(http.StatusNotFound, errNotFound)
		return
	}

	c.IndentedJSON(http.StatusOK, users[userID])
}

func createUser(c *gin.Context) {
	var newUser user

	if err := c.BindJSON(&newUser); err != nil {
		return
	}

	users = append(users, newUser)
	c.IndentedJSON(http.StatusCreated, newUser)
}

func updateUser(c *gin.Context) {}

func deleteUser(c *gin.Context) {}

func main() {
	router := gin.Default()
	router.GET("/users", getUsers)
	router.GET("/users/:id", getUser)
	router.POST("/users", createUser)
	router.PATCH("/users/:id", updateUser)
	router.DELETE("/users/:id", deleteUser)

	router.Run(":6969")
}

// TODO: implement db (sqlite for prototyping only), complete actions.
