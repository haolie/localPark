package httpServer

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

func init() {
	RegisterRoot("checkFile", Con_Type_Get, checkFile)
}

const con_dir = "E:/Temp/qtdown/"

func checkFile(c *gin.Context) {
	name, exists := paramQuery[string](c, "fileName")
	if !exists {
		return
	}

	dName := fmt.Sprintf("%s/%s.mp3", con_dir, name)
	_, err := os.Stat(dName)
	exists = err != nil

	if err != nil {
		c.JSON(http.StatusOK, CreateSuccessHSResponse(0))
	} else {
		c.JSON(http.StatusOK, CreateSuccessHSResponse(name))
	}
}
