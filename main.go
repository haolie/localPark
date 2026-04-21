package main

import (
	"context"
	"fmt"
	"lacalServer/httpServer"
	//"./common"
)

func main() {
	fmt.Println("serverStart")
	// files := []string{
	// 	"https://dss0.bdstatic.com/5aV1bjqh_Q23odCf/static/activity/js/activity_start_31d46e4f.js",
	// 	"https://dss0.bdstatic.com/5aV1bjqh_Q23odCf/static/tipsplus/js/min_tips_f870f501.js",
	// }
	// FileSave.DownFiles(files, "e:/3323/434/5534")
	//common.HttpDown("https://www.800-cdn.com/20190717/cWZ6LVPp/720kb/hls/cbOCaX63406167.ts", "E:/work/2020/test/2.txt")
	//common.HttpDown("https://www.800-cdn.com/20190717/cWZ6LVPp/720kb/hls/cbOCaX63406000.ts", "E:/work/2020/test/5.txt")
	//go httpServer.StartServer()

	//	FileSave.DownM3u8("F:/move/我为卿狂")
	go httpServer.StartGin(context.Background())
	//paths := []string{"E:/work/2020/test/1.txt", "E:/work/2020/test/2.txt"}
	//FileSave.SpliceFile(paths, "E:/work/2020/test/test.txt")
	//paths := []string{"E:/work/2020/mu/mh1.txt"}
	//	FileSave.DownMuVFile(paths, "E:/work/2020/mu/01.mp4")
	//FileSave.DownMVideoFile(paths, "E:/work/2020/mu/22", "22.mp4")
	//FileSave.DirDownVideo("E:/haolie/learning/webgl")
	//FileSave.DownMuVideoFile("E:/work/2020/mu/mh1.txt", "https://www.800-cdn.com/20190717/cWZ6LVPp/720kb/hls/", "E:/work/2020/mu/01")
	select {}
}
