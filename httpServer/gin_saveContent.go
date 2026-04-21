package httpServer

import (
	"net/http"

	"lacalServer/common"

	"github.com/gin-gonic/gin"
)

// saveContentFile
func init() {
	RegisterRoot("saveContentFile", Con_Type_Post, saveContentFile)
	RegisterRoot("joinContent", Con_Type_Get, joinContent)
}

func joinContent(c *gin.Context) {
	fileName, exists := paramQuery[string](c, "fileName")
	if !exists {
		return
	}

	err := common.JoinContent("E:/Temp/book/", fileName)
	if err != nil {
		c.JSON(http.StatusOK, CreateErrHSResponse(err.Error()))
	} else {
		c.JSON(http.StatusOK, CreateSuccessHSResponse(fileName))
	}
}

func saveContentFile(c *gin.Context) {
	fileName, exists := paramQuery[string](c, "fileName")
	if !exists {
		return
	}

	da, err := c.GetRawData()
	if err != nil {
		c.Error(err)
		return
	}
	//
	//obj := saveContent{}
	//json.Unmarshal(da, &obj)

	err = common.SaveContent(fileName, da)
	if err != nil {
		c.JSON(http.StatusOK, CreateErrHSResponse(err.Error()))
	} else {
		c.JSON(http.StatusOK, CreateSuccessHSResponse(fileName))
	}
}

type saveContent struct {
	FileName string
	Content  string
}
