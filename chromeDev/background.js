// 请注意，背景脚本是独立的，运行在后台的脚本
var state = 1;

// 创建通知
function createNotification(title, msg) {
    const notificationOptions = {
        type: 'basic',
        iconUrl: 'images/icon.png', // 通知图标
        title: title, // 通知标题
        message: msg // 通知消息
    };
    chrome.notifications.create('', notificationOptions, (notificationId) => {
        console.log(`Created notification with ID: ${notificationId}`);
    });
}

// 接受消息
chrome.runtime.onMessage.addListener(function (request, sender, sendResponse) {
    console.log(request.cmd);
    //做出回应 
    if (request.cmd == 'background_SetState') {
        // 因为是独立脚本，所以你不能用alert来输出消息
        // 具体去参考后台脚本这个教程
        //createNotification('一个通知', request.value);
        console.log(`background :${request.value}`)
        if (state != request.value) {
            state = request.value
        }

        sendResponse(state);

        //sendMsg("1899")
        return;
    } else if (request.cmd == 'background_Cookie') {
        console.log('background_Cookie');
        sendMsg(request.value, function (d) {
            console.log("----fill back----");
            console.log(d);
            sendResponse("aaaaaaa")
            sendPanel(d.content);
        })

        sendResponse("ccccc")

    } else if (request.cmd == 'background_FmDown') {
        sendFileDown(request.value, function () { console.log("----background_FmDown back----"); })
    } else if (request.cmd == 'background_Log') {
        outPut(request.value)
    } else if (request.cmd == 'background_fmFileName') {
        fmFileName(request.value)
    }else if (request.cmd == 'background_fmIsFileDown') {
        fmIsFileDown(request.value,sendResponse,sender.tab.id)
    }else if (request.cmd=='background_saveContent'){
        isQQDowning=true
        saveFile(request.value.fileName,request.value.content)
    }else if (request.cmd=='background_getDownState'){
        sendResponse(isQQDowning)
    }
});

let isQQDowning=false

function sendPanel(msg) {
    chrome.runtime.sendMessage({ cmd: 'panel_time', value: msg }, function (response) {

    });
}

const con_url_downH = 'http://localhost:9920/express/'
function sendFileDown(paramStr, cb) {
    // var pa='http://localhost:9020/code/fillcook?'+pa
    console.log(paramStr)
    //fetch(pa);

    var obj = JSON.parse(paramStr)
    console.log(obj)

    var url = con_url_downH + 'downHFile?'
    // url+="saveFile="+obj.FileName
    // url+="&"

    // url+="downUrl="+obj.DownUrl
    // url+="&"

    // url+="headStr="+obj.HeadStr

    const headers = new Headers();
    headers.append('Content-Type', 'application/json;charset=utf-8;');
    const request = new Request(url, {
        method: 'POST',
        headers,
        body: paramStr
    })
 

    fetch(request)
        .then(response => response.json())
        .then(data => {
            console.log(data)
            cb(data)
        })
    return 
}

function sendMsg(pa, cb) {
    // var pa='http://localhost:9020/code/fillcook?'+pa
    console.log(pa)
    //fetch(pa);


    const headers = new Headers();
    headers.append('Content-Type', 'application/json;charset=utf-8;');
    const request = new Request('http://localhost:9020/code/fillcook/', {
        method: 'POST',
        headers,
        body: pa
    })



    fetch(request)
        .then(response => response.json())
        .then(data => {
            console.log(data)
            cb(data)
        })
    return

    console.log('sendMsg start');
    chrome.storage.local.get(['wxData'], function (result) {
        console.log('sendMsg start' + result.toString());
        if (result) {
            const params = {
                id: pa,
                openid: null
            }

            const headers = new Headers();
            headers.append('Content-Type', 'application/json');

            const request = new Request('http://localhost:9007/', {
                method: 'POST',
                headers,
                body: JSON.stringify(params)
            })

            fetch(request)
                .then(response => response.json())
                .then(data => {
                    console.log(data)
                })
        }

    })
}

function outPut(msg) {
    console.log(msg);
}

function NextClick() {
    setTimeout(function () { 
        // 获取到页面id
        chrome.tabs.query({ active: true, currentWindow: true }, function (tabs) {
            //console.log(tabs);
            // 发送消息
            chrome.tabs.sendMessage(tabs[0].id, message, function (response) {
                if (callback) callback(response);
            });
        });

    }, 15 * 1000)


}

function fmFileName(obj, cb) {
    console.log(obj)
    var url = con_url_downH + 'fmFileName?'

    url += "oldName=" + obj.oldName
    url += "&"

    url += "newName=" + obj.newName

    const headers = new Headers();
    headers.append('Content-Type', 'application/json;charset=utf-8;');
    const request = new Request(url, {
        method: 'GET',
        headers
    })

    // NextClick()

    fetch(request)
        .then(response => response.json())
        .then(data => {
            console.log(data)
            cb(data)
        })
}

function fmIsFileDown(name,cb,tabId){
        var url = con_url_downH + 'checkFile?'
           url += "fileName=" + name

          const headers = new Headers();
    headers.append('Content-Type', 'application/json;charset=utf-8;');
    const request = new Request(url, {
        method: 'GET',
        headers
    })

    fetch(request)
        .then(response => response.json())
        .then(data => {
            console.log(data)
            cb(data)

            if (data.content.toString()==name.toString()) {
                chrome.tabs.sendMessage(tabId, { cmd: 'content_IsFileDown', value: name }, function (response) {

                });
            }



            //    chrome.runtime.sendMessage({ cmd: 'panel_fmSetDown', value: msg }, function (response) {

            // });
        })
}

function saveFile(fileName,content){
    var bodyObj={
      FileName:fileName,
      Content:content
    }

    console.log('saveFile:'+fileName)
    var url=con_url_downH+'saveContentFile?'+'fileName='+fileName
    const headers = new Headers();
    headers.append('Content-Type', 'application/json;charset=utf-8;');
    const request = new Request(url, {
        method: 'POST',
        headers,
        body: content
    })
 
    fetch(request)
        .then(response => response.json())
        .then(data => {
           // console.log(data) 
        })
}

