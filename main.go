package main
import (
	"ginapp/user"
    "github.com/gin-gonic/gin"
    "ginapp/database"
)
func main() {
	 
	 r := gin.Default()
     database.ConnectDatabase()
    user.RegisterRoutes(r)
    r.Run(":3000")
}
