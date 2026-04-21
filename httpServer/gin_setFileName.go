package httpServer

import (
	"net/http"
	"os"
	"sync"

	"github.com/gin-gonic/gin"
)

func init() {
	RegisterRoot("fmFileName", Con_Type_Get, fmFileName)
}

var fmFileNameLocker sync.Mutex

func fmFileName(c *gin.Context) {
	oldName, exists := paramQuery[string](c, "oldName")
	if !exists {
		return
	}

	newName, exists := paramQuery[string](c, "newName")
	if !exists {
		return
	}

	fmFileNameLocker.Lock()
	defer fmFileNameLocker.Unlock()

	_, err := os.Stat(oldName)
	if err != nil {
		c.JSON(http.StatusOK, CreateErrHSResponse(err.Error()))
	}

	err = os.Rename(oldName, newName)
	if err != nil {
		c.JSON(http.StatusOK, CreateErrHSResponse(err.Error()))
	} else {
		c.JSON(http.StatusOK, CreateSuccessHSResponse(oldName))
	}
}
