package FileSave

import (
	"fmt"
	"io/fs"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"lacalServer/common"
)

type DownInfo struct {
	SavePath string `json:"savepath"`
	Path     string `json:"path"`
	FileName string `json:"filename"`
}

func (info *DownInfo) Println() {
	fmt.Printf("…………………………\n")
	fmt.Printf("SavePath:%s\n", info.SavePath)
	fmt.Printf("Path:%s\n", info.Path)
	fmt.Printf("FileName:%s\n", info.FileName)
}

func DownFiles(files []DownInfo, path string) bool {
	result := MakePath(path)
	if !result {
		return false
	}
	for _, p := range files {
		//p.Println()
		fpath := path + "/" + p.FileName
		dir := filepath.Dir(fpath)
		fmt.Println(dir)
		MakePath(dir)
		common.HttpDown(p.Path, path+"/"+p.FileName)

	}
	//common.HttpDown(files)
	return true
}

func MakePath(path string) bool {
	err := os.MkdirAll(path, os.ModePerm)
	return err == nil
}

func DownMuVideoFile(muFile string, httpTitle string, savePath string) bool {
	content, err := ioutil.ReadFile(muFile)
	if err != nil {
		return false
	}

	lines := strings.Split(string(content), "\n")
	list := []DownInfo{}
	for _, line := range lines {

		if strings.Index(line, ".ts") > 0 {
			line = getNoCtlStr(line)
			info := DownInfo{}
			info.SavePath = savePath
			info.Path = httpTitle + strings.Trim(line, " ")
			info.FileName = strings.Trim(line, " ")
			list = append(list, info)
			// fmt.Println(info.Path)
			// fmt.Println("…………………………")

			for _, char := range []rune(line) {
				fmt.Println(char)
			}

		}
	}
	//fmt.Println(list)
	DownFiles(list, savePath)
	return true
}

func getNoCtlStr(str string) string {
	var s []byte = []byte{}

	for i := 0; i < len(str); i++ {
		b := str[i]
		if b < ' ' || b == 0x7f {
			continue
		} else {
			s = append(s, b)
		}
	}

	return string(s)
}

func DownMuVFile(pathList []string, savePath string) bool {
	f, _ := os.Create(savePath)
	var offset int64 = 0
	defer f.Close()

	result := true
	for _, fp := range pathList {
		result = result && downPutInFile(fp, f, &offset)
	}
	if result {
		fmt.Printf("下载成功：%s", savePath)
	} else {
		fmt.Printf("下载失败：%s", savePath)
	}
	return result
}

func DownM3u8(dir string) {
	isFind := false
	baseUrl := ""
	var downNameList []string
	filepath.Walk(dir, func(path string, info fs.FileInfo, err error) error {
		if isFind {
			return nil
		}

		ext := filepath.Ext(path)
		if ext == ".m3u8" {
			isFind = true

			//content, err := ioutil.ReadFile(path)
			//if err != nil {
			//	return err
			//}

			downNameList, baseUrl = getListfromFile(path)

		}

		return nil
	})

	if isFind == false {
		return
	}

	DownListSync(dir, baseUrl, downNameList, 7)

	//for _, fItem := range downNameList {
	//	downUrl := baseUrl + fItem
	//	savePath := dir + "/" + fItem
	//
	//	common.HttpDown(downUrl, savePath)
	//}

}

func DirDownVideo(dir string) {
	fmt.Println("start!!!")
	fileMap := map[string]*[]string{}
	filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		fmt.Printf("……………………………………\n")
		fmt.Printf("%s \n", path)
		fmt.Printf("%s \n", info.Name())
		fmt.Printf("%s \n", info.IsDir())
		ext := filepath.Ext(path)
		if ext == ".m3u8" {
			// videoName := strings.Replace(info.Name(), ".m3u8", "", 1) + ".mp4"
			// _, err := os.Stat(strings.Replace(path, info.Name(), videoName, 1))
			// if err != nil {
			// 	return
			// }

			dirPath := filepath.Dir(path)
			list, ok := fileMap[dirPath]
			if !ok {
				list = &[]string{path}
				fileMap[dirPath] = list
			} else {
				temp := append(*list, path)
				fileMap[dirPath] = &temp
			}
		}

		return nil
	})

	for path, filesP := range fileMap {
		files := *filesP
		fileName := strings.Replace(files[0], ".m3u8", ".mp4", 1)
		_, err := os.Stat(fileName)
		if err == nil {
			continue
		}

		fmt.Printf("正在下载文件:%s\n", fileName)
		DownMVideoFile(files, path, filepath.Base(fileName))
		fmt.Printf("下载成功:%s\n", fileName)
	}

	fmt.Println("end!!!")
}

func DownMVideoFileOne(path string, savePath string, fileName string) bool {
	list := []string{path}
	return DownMVideoFile(list, savePath, fileName)
}

func DownMVideoFile(pathList []string, savePath string, fileName string) bool {
	MakePath(savePath)
	allfiles, success := DownMFile(pathList, savePath)
	if !success {
		return false
	}
	fmt.Println("下载完成！！！！")
	f, _ := os.Create(savePath + "/" + fileName)
	defer f.Close()
	var offset int64 = 0
	for i, file := range allfiles {
		content, err := ioutil.ReadFile(savePath + "/" + file)
		if err != nil {
			fmt.Println(err)
			break
		}

		f.WriteAt(content, offset)
		fmt.Printf("splice:%d/%d\n", i+1, len(allfiles))
		os.Remove(savePath + "/" + file)
		offset += int64(len(content))
	}
	fmt.Printf("文件合成完成\n")

	return true

}

func DownMFile(pathList []string, savePath string) ([]string, bool) {
	allFilePaths := []string{}

	var httpTitle string = ""
	for _, path := range pathList {
		list, h := getListfromFile(path)
		allFilePaths = append(allFilePaths, list...)
		if len(httpTitle) == 0 {
			httpTitle = h
		}
	}
	allResult := make([]bool, len(allFilePaths), len(allFilePaths))
	count, tryNum := 3, 3
	chlIndex := make(chan int, count)
	chlExit := make(chan int, count)
	for i := 0; i < count; i++ {
		go func(chlIndex chan int, chlExit chan int) {
			defer func() { chlExit <- 1 }()
			for {
				index, ok := <-chlIndex
				if !ok {
					break
				}
				fileName := allFilePaths[index]
				num := 0
				for {
					num++
					if num > tryNum {
						allResult[index] = false
						break
					}
					success := common.HttpDown(httpTitle+"/"+fileName, savePath+"/"+fileName)
					if success {
						allResult[index] = true
						break
					}
				}

				fmt.Printf("total:%d;current:%d\n", len(allFilePaths), index)
			}
		}(chlIndex, chlExit)
	}

	for i, _ := range allFilePaths {
		chlIndex <- i
	}
	close(chlIndex)
	for i := 0; i < count; i++ {
		<-chlExit
	}
	close(chlExit)
	result := true
	for _, r := range allResult {
		result = result && r
	}
	return allFilePaths, result
}

func getListfromFile(muFile string) ([]string, string) {
	var httpTitle string
	list := []string{}
	content, err := ioutil.ReadFile(muFile)
	if err != nil {
		return list, httpTitle
	}
	lines := strings.Split(string(content), "\n")
	for _, h := range lines {
		if strings.Index(h, "http") >= 0 {
			httpTitle = getNoCtlStr(h)
			httpTitle = strings.ReplaceAll(httpTitle, "#EXT-X-BASEURL:", "")
		} else if strings.Index(h, ".ts") > 0 {
			h = getNoCtlStr(h)
			list = append(list, h)
		}
	}
	return list, httpTitle
}

func downPutInFile(muFile string, file *os.File, offsetP *int64) bool {
	content, err := ioutil.ReadFile(muFile)
	if err != nil {
		return false
	}

	lines := strings.Split(string(content), "\n")
	var httpTitle string
	list := []string{}
	for _, h := range lines {
		if strings.Index(h, "http") >= 0 {
			httpTitle = getNoCtlStr(h)
		} else if strings.Index(h, ".ts") > 0 {
			h = getNoCtlStr(h)
			list = append(list, h)
		}
	}

	for i, line := range list {
		downIntoFile(httpTitle+"/"+line, file, offsetP)
		fmt.Printf("total:%d;finished:%d\n", len(list), i)
	}

	return true
}

func downIntoFile(path string, file *os.File, offsetP *int64) bool {
	res, err := http.Get(path)
	if err != nil {
		fmt.Println(err)
		return false
	}

	//_, err := file.Write(res.Body)
	//n, err := io.CopyN(file, res.Body, *offsetP)
	//res.Close()
	buf, err := ioutil.ReadAll(res.Body)
	if err != nil {
		fmt.Println(err)
		return false
	}
	_, err = file.WriteAt(buf, *offsetP)
	if err != nil {
		fmt.Println(err)
		return false
	}
	*offsetP += int64(len(buf))

	return true
}

func SpliceFile(paths []string, savePath string) bool {
	f, _ := os.Create(savePath)
	defer f.Close()
	var offset int64 = 0
	for _, p := range paths {
		rf, _ := os.Open(p)
		contents, _ := ioutil.ReadAll(rf)
		f.WriteAt(contents, offset)
		offset += int64(len(contents))
		rf.Close()
	}
	return true
}
