package FileSave

import (
	"fmt"
	"lacalServer/common"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
)

const con_down_num = 7

func DownM3u8Url(dir, name, m2u8Url, baseUrl string) error {
	dir = dir + "/" + name
	_, err := os.Stat(dir)
	if err == nil {
		return fmt.Errorf("%s aready exists", dir)
	}

	MakePath(dir)

	m2u8File := dir + "/" + filepath.Base(m2u8Url)
	if common.HttpDown(m2u8Url, m2u8File) == false {
		return fmt.Errorf("%s downFile", m2u8Url)
	}

	downList, _ := getListfromFile(m2u8File)
	DownListSync(dir, baseUrl, downList, con_down_num)

	return nil
}

func DownListSync(saveDir string, baseUrl string, nameList []string, n int) {
	inCh := make(chan string, n)
	wg := sync.WaitGroup{}
	outCh := make(chan struct{}, n)
	var num int32 = 0
	go func() {

		for tempName := range inCh {
			outCh <- struct{}{}

			go func(downName string) {
				downUrl := baseUrl + "/" + downName
				savePath := saveDir + "/" + downName
				MakePath(filepath.Dir(savePath))

				if common.IsPathExists(savePath) == false {
					common.HttpDown(downUrl, savePath)
				}

				<-outCh
				wg.Done()

				atomic.AddInt32(&num, 1)
				fmt.Printf("%d/%d\r\n", atomic.LoadInt32(&num), len(nameList))
			}(tempName)
		}
	}()

	for _, f := range nameList {
		inCh <- f
		wg.Add(1)
	}

	wg.Wait()
	close(inCh)
	close(outCh)
}
