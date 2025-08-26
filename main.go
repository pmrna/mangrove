// api
package main

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type user struct {
	ID	int		 `json:"id"`
	Username string `json:"username"`
	Bio	string		 `json:"bio"`
}

// example users for test
var users = []user{
	{ID: 1, Username: "johndoe1", Bio: "I am john doe"},
	{ID: 2, Username: "johndoe2", Bio: "I am john doe 2"},
	{ID: 3, Username: "johndoe3", Bio: "I am john doe 3"},
}

func getUsers(c *gin.Context) {
	c.IndentedJSON(http.StatusOK, users)
}

func main() {
	router := gin.Default()
	router.GET("/users", getUsers)

	router.Run("localhost:6969")
}



// TODO: implement db (sqlite for prototyping only), complete actions.