const Key_btn = 'dev_btnState'
const Key_showTime = 'div_nextTime'

// chrome.devtools.network.onRequestFinished.addListener(
//     function(request) {
//         console.log(request.request.url)
//         if (request.request.url.indexOf('result?') >= 0||request.request.url.indexOf('querytype') >= 0){

// 			for (var i = 0; i < request.request.headers.length; i++) {
// 				var item = request.request.headers[i]
// 				if (item.name == 'Cookie') {
// 					// document.getElementById('netWorkList').innerText = item.value
// 					// $.get('http://localhost:9001/' + item.value)
// 					// $.get('http://192.168.1.105:9001/' + item.value)
// 					// $.get('http://192.168.1.90:9001/' + item.value)
// 					//alert($.get)

//                     console.log("background_Cookie:"+item.value);  
//                     chrome.runtime.sendMessage({ cmd: 'background_Cookie',value: item.value }, function(response) {

//                     });	
// 				}
// 			}
// 		}
// });

function log(msg) {
    chrome.devtools.inspectedWindow.eval(
        'console.log( unescape("' +
        escape(msg) + '"))');
}

chrome.devtools.network.onRequestFinished.addListener(
    function (request) {



        if (request.request.url.indexOf('result?') >= 0 || request.request.url.indexOf('querytype') >= 0) {
            `console.log(${JSON.stringify(request.request.url)})`
            chrome.devtools.inspectedWindow.eval(
                'console.log("Large imagesassdfa: " + unescape("' +
                escape(request.request.url) + '"))');

            for (var i = 0; i < request.request.headers.length; i++) {
                var item = request.request.headers[i]
                if (item.name == 'Cookie') {
                    // document.getElementById('netWorkList').innerText = item.value
                    // $.get('http://localhost:9001/' + item.value)
                    // $.get('http://192.168.1.105:9001/' + item.value)
                    // $.get('http://192.168.1.90:9001/' + item.value)
                    //alert($.get)

                    //log(item.value)
                    console.log("background_Cookie:" + item.value);
                    chrome.runtime.sendMessage({ cmd: 'background_Cookie', value: item.value }, function (response) {
                        log("_______res______")
                        log(response)
                    });

                    //  chrome.runtime.sendMessage({ cmd: 'background_Cookie', value: item.value }).then((res)=>{
                    //        log("_______res______")
                    //         log(response)
                    //  });
                }
            }
        }

        fmDown(request.request)
    }
);

 

// 监听消息
chrome.runtime.onMessage.addListener(function (request, sender, sendResponse) {
    //做出回应 
    if (request.cmd == 'panel_time') {
        if (Number.isInteger(request.value)) {
            waitLoad(request.value)
        }


        return;
    }else if(request.cmd = 'panel_fmSetDown'){
        fmSetDown(request.value)
    }
});


// 获取页面id，然后给指定的页面发送消息
function sendMessageToContentScript(message, callback) {
    // 获取到页面id
    chrome.tabs.query({ active: true, currentWindow: true }, function (tabs) {
        //console.log(tabs);
        // 发送消息
        chrome.tabs.sendMessage(tabs[0].id, message, function (response) {
            if (callback) callback(response);
        });
    });
}

var state = 0

// 发消息给background
document.getElementById(Key_btn).addEventListener('click', function (event) {

    chrome.runtime.sendMessage({ cmd: 'background_SetState', value: state ? 0 : 1 }, function (response) {
        state = response;
        if (response == 1) {
            document.getElementById(Key_btn).innerText = '结束'
            windowReload()
        } else {
            document.getElementById(Key_btn).innerText = '开始'
        }

    });
});

var reloadTimeout
function windowReload() {
    if (!state) return;

    chrome.devtools.inspectedWindow.eval('window.location.reload()')

}

function waitLoad(s) {
    if (reloadTimeout) {
        clearTimeout(reloadTimeout)
    }

    // s=900
    var d = new Date()
    var next = d.getTime() + s * 1000
    d = new Date(next)
    document.getElementById(Key_showTime).innerText = d.getFullYear() + "-" + d.getMonth() + "-" + d.getDate() + " " + d.getHours() + ":" + d.getMinutes() + ":" + d.getSeconds()

    reloadTimeout = setTimeout(function () {
        reloadTimeout = undefined
        if (state) {
            waitLoad(5)
            windowReload()
        }
    }, s * 1000)

}

function fmDown(request) {
    //https://audio.qtfm.cn/audiostream/redirect/391011/17823165?access_token=9ea5b6902564437fa2752692d52f47ca&device_id=MOBILESITE&qingting_id=e5c763f669e64327be06524d3ba7e639&t=1772190747485&sign=02bb0dd9fd7c360556a12c173f2489dc

    if (!request || !request.url) {
        return
    }

    if (request.url.indexOf('audio.qtfm.cn') < 0) {
        return
    }

    var tempList = request.url.split("?")
    tempList = tempList[0].split("/")
    var tempName = tempList[tempList.length - 1]


    var fileName = "E:/Temp/qtdown/" + tempName + ".mp3"
    var headStr = ""
    var sp = "||||"
    for (var i = 0; i < request.headers.length; i++) {
        if (headStr.length > 0) {
            headStr += sp
        }

        var item = request.headers[i]
        headStr += item.name
        headStr += sp
        headStr += item.value
    }

    var obj = {
        FileName: fileName,
        DownUrl: request.url,
        HeadStr: headStr
    }

    NextClick()

    var sendValue = JSON.stringify(obj)
    log("background_FmDown:" + sendValue)
    console.log("background_FmDown:" + sendValue);
    chrome.runtime.sendMessage({ cmd: 'background_FmDown', value: sendValue }, function (response) {
        log("_______res______")
        log(response)
    });




}

function fmSetDown(name){
    var ss="contentTest()"
        chrome.devtools.inspectedWindow.eval(ss)
}

function BackGroundOutPut(msg) {
    chrome.runtime.sendMessage({ cmd: 'background_Log', value: msg }, function (response) {
        log("_______res______")
        log(response)
    });
}

function NextClick() {
    setTimeout(function () {

  var ss = `     var div= document.getElementsByClassName("audio-player")
    div=div[0].getElementsByClassName("btns")
    div=div[0].getElementsByClassName("next")
    div[0].click()`

    chrome.devtools.inspectedWindow.eval(ss)

    }, 9000)


}

function sendMessageToContentScript(message, callback) {
    // // 获取到页面id
    // chrome.tabs.query({ active: true, currentWindow: true }, function (tabs) {
    //     //console.log(tabs);
    //     // 发送消息
    //     chrome.tabs.sendMessage(tabs[0].id, message, function (response) {
    //         if (callback) callback(response);
    //     });
    // });

  
}




