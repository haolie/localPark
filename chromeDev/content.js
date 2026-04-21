{



    var pList = document.getElementsByClassName('album-programs-root')
    if (pList.length > 0) {
        var btn = `<div class="actionRoot"><button id="startFmUpdateName" class="shareBtn"><span class="sprite sprite-share"></span>分享</button><button id="startFmDown" class="downloadBtn"><span class="sprite sprite-download"></span>下载</button><button id="startFmCheck" class="downloadBtn"><span class="sprite sprite-download"></span>check
</button></div>`

        pList[0].insertAdjacentHTML('beforeend', btn)

        document.getElementById('startFmUpdateName').addEventListener('click', function (event) {
            fmFileName()
        });

        document.getElementById('startFmCheck').addEventListener('click', function (event) {

            fmStartFileCheck();


            var nextBtn = document.getElementsByClassName("paging-item-btn")[1]

            nextBtn.getElementsByTagName("a")[0].addEventListener('click', function () {
                setTimeout(() => {
                    fmStartFileCheck();
                }, 700);


            })
        });



    }


    // 主动给发送消息
    chrome.runtime.sendMessage({ text: '你好，我是content-script呀，我主动发消息给后台！' }, function (response) {
        console.log('收到来自后台的回复：' + response);
    });

    // 监听消息
    chrome.runtime.onMessage.addListener(function (request, sender, sendResponse) {
        if (request.cmd == 'content') {
            alert(request.value);
        }

        if (request.cmd == 'content_IsFileDown'){
               fmSetFileDown(request.value)
        }

        //     if(request.cmd=="content_fm_next"){
        //                  var div= document.getElementsByClassName("audio-player")
        // div=div[0].getElementsByClassName("btns")
        // div=div[0].getElementsByClassName("next")
        // div[0].click()

        //     }

        if (request.cmd == 'content_fmFileName') {
            console.log('收到来自后台的回复：' + request);
            fmFileName()
        }

        sendResponse('content收到了你的消息！');
    });


     
}

// qingtinFM 下载文件名修改
const fmPerName = "E:/Temp/qtdown/"
function fmFileName() {
    var lines = document.getElementsByClassName("pTitle")
    for (var i = 0; i < lines.length; i++) {
        var line = lines[i]

        var tempList = line.getAttribute('href').split("/")
        var oldName = tempList[tempList.length - 1]
        oldName = fmPerName + oldName + '.mp3'

        var newName = line.getElementsByClassName("chargeP")[0].getAttribute("title").split("集")[0].replace("第", "")
        newName = fmPerName + newName + '.mp3'

        chrome.runtime.sendMessage({ cmd: 'background_fmFileName', value: { oldName: oldName, newName: newName } }, function (response) {

        });
    }

    var nextBtn = document.getElementsByClassName("paging-item-btn")[1]
    if (nextBtn.className == "paging-item-btn") {
        nextBtn.getElementsByTagName("a")[0].click()

        setTimeout(() => {

            fmFileName()

        }, 5 * 1000);
    }
}

 
// qingtinFM 判断文件是否已下载
function fmIsFileDown(line){

       var tempList = line.getAttribute('href').split("/")
        var name = tempList[tempList.length - 1]
 
     // chrome.runtime.sendMessage({ cmd: 'background_fmIsFileDown', value: { name } });
       chrome.runtime.sendMessage({ cmd: 'background_fmIsFileDown', value: name }, function (response) {

        });
}

function contentTest(name){
   console.log("---contentTest ----")
}

// 开始判断是否已下载
function fmStartFileCheck(){
     var lines = document.getElementsByClassName("pTitle")
            for (var i = 0; i < lines.length; i++) {
                var line = lines[i]

                fmIsFileDown(line)
            }
}

// qingtinFM 标记文件已下载
function fmSetFileDown(name){
        var lines = document.getElementsByClassName("pTitle")
       for (var i = 0; i < lines.length; i++) {
        var line = lines[i]

        var tempList = line.getAttribute('href').split("/")
        var oldName = tempList[tempList.length - 1]
        if(oldName==name){
           line.style.background="greenyellow"
        }  
    
    }
}

let QQYudu = {
    // 保存路径
    basePath:"E:/Temp/book/",
     
    // 页面注入 
    pageFill:function(){

        var fill = '<li id="startLocalDown"><div class="item-box"><i  class="iconfont icon-auto-read"></i> <span >开始下载</span></div></li>'
        document.getElementsByClassName('sider-left')[0].insertAdjacentHTML('beforeend', fill)
        document.getElementById('startLocalDown').addEventListener('click', function (event) {
            QQYudu.startLoop()
        });

    },
    // 爬取文字
    getText:function(){
        var chapterDiv=document.getElementById('article')
        var pLines=chapterDiv.getElementsByTagName('p')
        var content=""
        for (var i = 0; i < pLines.length; i++) {
            content+=pLines[i].innerText
        }

        return content
    },
    // 返回文件名
    getName:function(){
       var n= document.getElementsByClassName('chapter-title')[0].innerText
       n=n.replace(" ","")
       return QQYudu.basePath+n+'.txt'
    },
    // 后台下载
    sendDown:function(){
        var pageName=QQYudu.getName()
        var content=QQYudu.getText()

        console.log("sendDown:"+pageName)
        chrome.runtime.sendMessage({ cmd: 'background_saveContent', value: { fileName: pageName, content: content } }, function (response) {

        });

        //  chrome.runtime.sendMessage({ cmd: 'background_fmIsFileDown', value: pageName }, function (response) {

        // });

    },
    // 判断是否最后一页
    tryNextPage:function(){
  console.log('tryNextPage 0')
        var btnList = document.getElementsByClassName('footer')[0].getElementsByTagName('button')
        var btn=btnList[btnList.length-1]
        if (btn.innerText=='下一章'){
                        console.log('tryNextPage 1')
           btn.click()
           console.log('tryNextPage 2')
           return true
        }

        return false
    },
    // 判断是否QQ阅读
    checkIsQQPage:function(){
        return window.location.host=='book.qq.com'
    },
    startLoop:function(){
        QQYudu.sendDown()
        if (!QQYudu.tryNextPage()){
            return
        }
 

    }
}

function startQQYueDu() {
    if (!QQYudu.checkIsQQPage()) {
        return
    }

    QQYudu.pageFill()
    chrome.runtime.sendMessage({ cmd: 'background_getDownState', value: {} }, function (response) {
        if (response) {
            setTimeout(() => {
                QQYudu.startLoop()
            }, 5 * 1000);
        }
    });
}

startQQYueDu()


