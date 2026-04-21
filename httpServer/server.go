package httpServer

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"

	"lacalServer/FileSave"
)

// "net/http"

type RespStauts struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type ResponseToClient struct {
	Status RespStauts `json:"status"`
	Data   int        `json:"data"`
}

func StartServer() {
	mux := http.NewServeMux()
	mux.HandleFunc("/down/img", imgDown)
	mux.HandleFunc("/down/downfiles", handleFileDown)
	if err := http.ListenAndServe(":9520", mux); err != nil {
		fmt.Println(err)
	}

}

func imgDown(res http.ResponseWriter, r *http.Request) {
	var buf []byte
	buf, _ = ioutil.ReadAll(r.Body)

	type sst struct {
		Src  string
		Name string
	}

	fmt.Println(string(buf))
	var obj = sst{}
	json.Unmarshal(buf, &obj)
	fmt.Println(obj)
}

func handleFileDown(res http.ResponseWriter, r *http.Request) {
	// 读取客户端的内容
	var buf []byte
	buf, _ = ioutil.ReadAll(r.Body)
	fmt.Println(r.Method, "……")
	fmt.Println("receive data from body", string(buf))
	fileinfos := []FileSave.DownInfo{}
	json.Unmarshal(buf, &fileinfos)
	fmt.Println(fileinfos)

	msg := ResponseToClient{}
	msg.Status = RespStauts{200, "下载成功"}

	if len(fileinfos) > 0 {
		success := FileSave.DownFiles(fileinfos, fileinfos[0].SavePath)
		if success {
			msg.Data = 1
		}
	} else {
		msg.Data = -1
	}

	mjson, e := json.Marshal(msg)
	if e != nil {
		fmt.Println(e)
	}
	// 以json格式响应给客户端
	fmt.Fprintf(res, "%v\n", string(mjson))

}
