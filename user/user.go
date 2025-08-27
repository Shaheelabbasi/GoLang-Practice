package user

import (
	//"fmt"
	"ginapp/database"
	"log"
	//"strconv"
	"github.com/gin-gonic/gin"
	"encoding/json"
)

type User struct {
	FirstName string `json:"firstName"`
    LastName  string `json:"lastName"`
    Email     string `json:"email"`
    Password  string `json:"password"`
}

type UpdateUserRequest struct {
    Name  *string `json:"name"`
    Email *string `json:"email"`
}

var users = []User{}

func createUser(c *gin.Context) {
var body User
   data, err := c.GetRawData()
    if err != nil {
        c.AbortWithStatusJSON(400, gin.H{"error": "Bad Input"})
        return
    }

    // Step 2: Unmarshal into struct
    if err := json.Unmarshal(data, &body); err != nil {
        c.AbortWithStatusJSON(400, gin.H{"error": "Invalid JSON"})
        return
    }
	    // Debug: print parsed struct
    log.Printf("Parsed body: %+v\n", body)
    database.Db.Exec(`INSERT INTO "user" ("firstName", "lastName", email, password) VALUES ($1, $2, $3, $4)`, body.FirstName, body.LastName,body.Email,body.Password)
   if err != nil {
      //fmt.Println(err)
      c.AbortWithStatusJSON(400, "Couldn't create the new user.")
   } else {
      c.JSON(200, "User is successfully created.")
   }
}
/*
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
/*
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
*/
func RegisterRoutes(r *gin.Engine) {
	r.POST("/user", createUser)
	//r.GET("/user", GetAllUsers)
	//r.GET("/user/:id", getUserByID)
	//r.PATCH("/user/:id", updateUser)
	//r.DELETE("/user/:id", deleteUser)
}
