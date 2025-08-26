package user

import (
	"github.com/gin-gonic/gin"
	"strconv"
)

type User struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

type UpdateUserRequest struct {
    Name  *string `json:"name"`
    Email *string `json:"email"`
}

var users = []User{}

func createUser(c *gin.Context) {
	var user User
	err := c.ShouldBindBodyWithJSON(&user)
	if err != nil {
		c.JSON(400, gin.H{"error": "invalid json"})
		return
	} else {
		user.ID = len(users) + 1
		users = append(users, user)
		c.JSON(200, user)

	}
}

func getUserByID(c *gin.Context) {
	userId := c.Param("id")
	for i := 0; i < len(users); i++ {
		if strconv.Itoa(users[i].ID) == userId {
			c.JSON(200, users[i])
			return
		}
	}
	c.JSON(400, "user not found")
}

func updateUser(c *gin.Context) {
	var req UpdateUserRequest
	userId := c.Param("id")
	if err:=c.BindJSON(&req);err!=nil{
		c.JSON(400,"incorrect json")
		return
	}
	for i := 0; i < len(users); i++ {
		if strconv.Itoa(users[i].ID) == userId {
			if req.Name!=nil{
				users[i].Name=*req.Name
			}
			if req.Email!=nil{
				users[i].Email=*req.Email
			}
			c.JSON(200,users[i])
			return
		}
	}
	c.JSON(400, "user not found")
}

func GetAllUsers(c *gin.Context) {

	c.JSON(200, users)

}

func deleteUser(c*gin.Context){
	 newusers:=[]User{}
	userId := c.Param("id")
		for i := 0; i < len(users); i++ {
		   if strconv.Itoa(users[i].ID) == userId {
			continue
		  }
		  newusers=append(newusers,users[i])
	}
	c.JSON(200,newusers)
}
func RegisterRoutes(r *gin.Engine) {
	r.POST("/user", createUser)
	r.GET("/user", GetAllUsers)
	r.GET("/user/:id", getUserByID)
	r.PATCH("/user/:id", updateUser)
	r.DELETE("/user/:id", deleteUser)
}
