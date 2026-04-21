package httpServer

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"lacalServer/FileSave"
	"lacalServer/common"

	"github.com/gin-gonic/gin"
)

func init() {
	RegisterRoot("downFile", Con_Type_Post, downFile)
	RegisterRoot("getStatus", Con_Type_Get, getStatus)
	RegisterRoot("downM3u8", Con_Type_Post, downM3u8)

	RegisterRoot("downM3u8Dir", Con_Type_Get, downM3u8Dir)

	RegisterRoot("downHFile", Con_Type_Post, downHFile)

	RegisterRoot("clearHDownCash", Con_Type_Get, clearHDownCash)
}

const con_down_dir = "F:/move"

func downM3u8(c *gin.Context) {
	da, err := c.GetRawData()
	if err != nil {
		c.Error(err)
		return
	}

	type sst struct {
		m3u8Url string
		Name    string
		BaseUrl string
	}

	var obj = sst{}
	json.Unmarshal(da, &obj)

	err = FileSave.DownM3u8Url(con_down_dir, obj.Name, obj.m3u8Url, obj.BaseUrl)
	if err != nil {
		c.JSON(http.StatusOK, CreateErrHSResponse(fmt.Sprintf("%v", err)))
		return
	}

	c.JSON(http.StatusOK, CreateSuccessHSResponse("downing start"))
}

func downM3u8Dir(c *gin.Context) {
	dirname, exists := c.GetQuery("dirname")
	if exists == false {
		c.JSON(http.StatusOK, CreateErrHSResponse("need name"))
		return
	}

	_, err := os.Stat(dirname)
	if err != nil {
		c.JSON(http.StatusOK, CreateErrHSResponse("dir not exits"))
		return
	}

	go FileSave.DownM3u8(dirname)
	c.JSON(http.StatusOK, CreateSuccessHSResponse("downing start"))
}

func downFile(c *gin.Context) {
	da, err := c.GetRawData()
	if err != nil {
		c.Error(err)
		return
	}

	type sst struct {
		Src  string
		Name string
	}

	var obj = sst{}
	json.Unmarshal(da, &obj)
}

func getStatus(c *gin.Context) {
	//name, exists := c.GetQuery("name")
	//if exists == false {
	//	c.JSON(http.StatusOK, CreateErrHSResponse("need name"))
	//}
	//
	//item, exists := GetGroupItem(name)
	//if exists == false {
	//
	//}
}

type fd struct {
	FileName string
	DownUrl  string
	HeadStr  string
}

var dfMap = make(map[string]struct{}, 200)
var dfLocker = sync.RWMutex{}

func hasFile(str string) bool {
	dfLocker.RLock()
	defer dfLocker.RUnlock()

	_, ok := dfMap[str]
	return ok
}

func clearHDownCash(c *gin.Context) {
	dfLocker.Lock()
	defer dfLocker.Unlock()
	dfMap = make(map[string]struct{}, 200)
	c.JSON(http.StatusOK, CreateSuccessHSResponse("ok"))
}

func downHFile(c *gin.Context) {
	da, err := c.GetRawData()
	if err != nil {
		c.Error(err)
		return
	}

	var obj = fd{}
	json.Unmarshal(da, &obj)

	if hasFile(obj.FileName) {
		return
	}

	hears := make(map[string]string, 8)
	list := strings.Split(obj.HeadStr, "||||")
	for i := 0; i < len(list); i += 2 {
		hears[list[i]] = list[i+1]
	}

	_, err = os.Stat(obj.FileName)
	if err == nil {
		return
	}

	dfLocker.Lock()
	defer dfLocker.Unlock()

	fmt.Println(obj.DownUrl)
	err = common.HttpDownB(obj.DownUrl, hears, obj.FileName)
	if err != nil {
		c.JSON(http.StatusOK, CreateErrHSResponse(err.Error()))
	} else {
		c.JSON(http.StatusOK, CreateSuccessHSResponse("downing start"))
	}

	dfMap[obj.FileName] = struct{}{}
}

func paramQuery[T int32 | int64 | string | bool](c *gin.Context, k string) (v T, exists bool) {
	vv, exists := c.GetQuery(k)
	if exists == true {
		v, exists = ToE[T](vv)
		if exists == true {
			return
		}
	}

	c.JSON(http.StatusOK, CreateErrHSResponse(fmt.Sprintf("need %s", k)))
	return
}

func ToE[T any](vv string) (v T, exists bool) {
	exists = true
	tName := reflect.TypeOf(v).Name()
	switch tName {
	case "string":
		v = any(vv).(T)
		break
	case "int32":
		n32, err := strconv.Atoi(vv)
		if err != nil {
			exists = false
			return
		}

		v = any(int32(n32)).(T)

	case "int64":
		n32, err := strconv.Atoi(vv)
		if err != nil {
			exists = false
			return
		}

		v = any(int64(n32)).(T)
	case "int":
		n, err := strconv.Atoi(vv)
		if err != nil {
			exists = false
			return
		}

		v = any(n).(T)

	case "bool":
		b, err := strconv.ParseBool(vv)
		if err != nil {
			exists = false
			return
		}

		v = any(b).(T)
	}

	return
}
