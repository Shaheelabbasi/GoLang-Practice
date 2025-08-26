package main
import (
	"ginapp/user"
    "github.com/gin-gonic/gin"
)
func main() {
	
	 r := gin.Default()
    user.RegisterRoutes(r)
    r.Run(":5000")
}
