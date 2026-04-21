package common

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func StrToCodeNum(str string) int {
	str = strings.Replace(str, ".SH", "", -1)
	str = strings.Replace(str, ".SZ", "", -1)
	temp, _ := strconv.Atoi(str)
	if temp < 1000000 {
		temp += 1000000
	}
	return temp
}

func CodeNumToStr(num int) string {
	if num > 1600000 {
		return fmt.Sprintf("%d.sh", num-1000000)
	} else {
		temp := strconv.Itoa(num)[1:]
		return temp + ".sz"
	}

}

func HttpDown(url string, savePath string) bool {
	fmt.Println("……………………")
	//fmt.Printf("path:%s\n", url)
	fmt.Printf("savePath:%s\n", savePath)
	res, err := http.Get(url)
	if err != nil {
		fmt.Println(err)
		return false
	}

	f, err := os.Create(savePath)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	io.Copy(f, res.Body)

	return true
}

func HttpDownB(url string, headers map[string]string, savePath string) error {
	fmt.Println("……………………")
	//fmt.Printf("path:%s\n", url)
	fmt.Printf("savePath:%s\n", savePath)
	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return err
	}

	if headers != nil {
		for key, value := range headers {
			request.Header.Add(key, value)
		}
	}

	client := &http.Client{}
	resp, err := client.Do(request)

	f, err := os.Create(savePath)
	if err != nil {
		panic(err)
	}
	defer f.Close()
	_, err = io.Copy(f, resp.Body)

	return err
}

func (face CodeFace) Println() {
	fmt.Println("代码：", face.Code)
	fmt.Println("日期：", face.Date)
	fmt.Println("涨跌：", face.Change)
	fmt.Println("收盘价：", face.LastPrice)
	fmt.Println("开盘价：", face.StartPrice)
	fmt.Println("最高价：", face.MaxValue)
	fmt.Println("最低价：", face.MinValue)
	fmt.Println("换手率：", face.TurnoverRate)
	fmt.Println("换手：", face.Turnover)
	fmt.Println("成交量：", face.Volume)
	fmt.Println("昨日收：", face.YestPrice)
	fmt.Println("涨跌率：", face.Percent)
}

func GetFilePath(date string, no int) string {
	fName := fmt.Sprintf("./datefiles/%s/%s_%d.xls", date, date, no)
	path, _ := filepath.Abs(fName)
	return path
}

func IsPathExists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

func SaveContent(fileName string, content []byte) error {
	_, err := os.Stat(fileName)
	if err == nil {
		return nil
	}

	f, err := os.Create(fileName)
	if err != nil {
		panic(err)
	}
	defer f.Close()

	_, err = f.Write(content)
	return err
}

func JoinContent(dir, fileName string) error {

	//tf, errr := os.Create("e:/temp/1qqw.txt")
	//if errr != nil {
	//	return errr
	//}
	//
	//tf.WriteString("223")
	//return nil

	saveName := filepath.Join("E:/temp", fileName)
	_, err := os.Stat(saveName)
	if err == nil {
		return nil
	}

	files, err := os.ReadDir(dir)
	if err != nil {
		return err
	}

	nameMap := make(map[int]string, len(files))
	indexList := make([]int, 0, len(files))
	var buffer bytes.Buffer
	for _, file := range files {
		tempFileName := file.Name()
		strList := strings.Split(tempFileName, "章")
		if len(strList) < 2 {
			continue
		}

		namePart := strings.Replace(strList[0], "第", "", -1)
		nameIndex, err := strconv.Atoi(namePart)
		if err != nil {
			return err
		}

		nameMap[nameIndex] = tempFileName
		indexList = append(indexList, nameIndex)
	}

	sort.Ints(indexList)

	for _, index := range indexList {
		tempName := nameMap[index]
		tb, err := os.ReadFile(filepath.Join(dir, tempName))
		if err != nil {
			return err
		}
		
		buffer.WriteString("\r\n------------\r\n")
		buffer.WriteString(tempName)
		buffer.WriteString("\r\n")
		buffer.Write(tb)

	}

	f, err := os.Create(saveName)
	if err != nil {
		return err
	}

	defer f.Close()

	f.Write(buffer.Bytes())

	return nil
}
