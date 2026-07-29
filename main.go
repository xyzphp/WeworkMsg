package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"github.com/NICEXAI/WeWorkFinanceSDK"
	"github.com/tidwall/gjson"
	"github.com/tidwall/sjson"
	"io"
	"log"
	"net/http"
	"time"
)

type ChatData struct {
	Seq          uint64      `json:"seq,omitempty"`           // 消息的seq值，标识消息的序号。再次拉取需要带上上次回包中最大的seq。Uint64类型，范围0-pow(2,64)-1
	MsgId        string      `json:"msgid,omitempty"`         // 消息id，消息的唯一标识，企业可以使用此字段进行消息去重。
	PublickeyVer uint32      `json:"publickey_ver,omitempty"` // 加密此条消息使用的公钥版本号。
	Message      interface{} `json:"message"`
}

func main() {
	log.SetFlags(log.Ltime | log.Lshortfile)

	err := loadConfig()
	if err != nil {
		log.Printf("err: %+v", err)
		return
	}

	client, err := WeWorkFinanceSDK.NewClient(Cfg.CorpId, Cfg.CorpSecret, Cfg.RsaPrivateKey)
	if err != nil {
		fmt.Printf("SDK 初始化失败：%v \n", err)
		return
	}

	http.HandleFunc("/get_chat_data", func(writer http.ResponseWriter, request *http.Request) {
		defer request.Body.Close()

		b, err := io.ReadAll(request.Body)
		if err != nil {
			debugLogf("get_chat_data read body failed remote=%s: %v", request.RemoteAddr, err)
			responseError(writer, err)
			return
		}

		seq := gjson.GetBytes(b, "seq").Uint()
		limit := gjson.GetBytes(b, "limit").Uint()
		proxy := gjson.GetBytes(b, "proxy").String()
		passwd := gjson.GetBytes(b, "passwd").String()
		timeout := gjson.GetBytes(b, "timeout").Int()
		debugLogf("get_chat_data start remote=%s seq=%d limit=%d timeout=%d proxy_set=%t", request.RemoteAddr, seq, limit, timeout, proxy != "")

		//同步消息
		chatDataList, err := client.GetChatData(seq, limit, proxy, passwd, int(timeout))
		if err != nil {
			debugLogf("get_chat_data sync failed remote=%s seq=%d limit=%d: %v", request.RemoteAddr, seq, limit, err)
			responseError(writer, err)
			return
		}

		debugLogf("get_chat_data sync completed remote=%s count=%d", request.RemoteAddr, len(chatDataList))
		list := make([]ChatData, 0, len(chatDataList))

		for _, chatData := range chatDataList {
			//消息解密
			chatInfo, err := client.DecryptData(chatData.EncryptRandomKey, chatData.EncryptChatMsg, Cfg.RsaPrivateKey)
			if err != nil {
				debugLogf("get_chat_data decrypt failed seq=%d msgid=%s: %v", chatData.Seq, chatData.MsgId, err)
				responseError(writer, err)
				return
			}
			debugLogf("get_chat_data message seq=%d msgid=%s type=%s", chatData.Seq, chatData.MsgId, chatInfo.Type)

			var cd ChatData

			cd.Seq = chatData.Seq
			cd.MsgId = chatData.MsgId
			cd.PublickeyVer = chatData.PublickeyVer

			cd.Message, err = decodeChatMessage(chatInfo)
			if err != nil {
				debugLogf("get_chat_data decode failed seq=%d msgid=%s type=%s: %v", chatData.Seq, chatData.MsgId, chatInfo.Type, err)
				responseError(writer, err)
				return
			}

			list = append(list, cd)
		}

		debugLogf("get_chat_data success remote=%s returned=%d", request.RemoteAddr, len(list))
		responseOk(writer, list)
	})
	http.HandleFunc("/get_media_data", func(writer http.ResponseWriter, request *http.Request) {
		defer request.Body.Close()

		b, err := io.ReadAll(request.Body)
		if err != nil {
			debugLogf("get_media_data read body failed remote=%s: %v", request.RemoteAddr, err)
			responseError(writer, err)
			return
		}

		sdkfileid := gjson.GetBytes(b, "sdk_file_id").String()
		proxy := gjson.GetBytes(b, "proxy").String()
		passwd := gjson.GetBytes(b, "passwd").String()
		timeout := gjson.GetBytes(b, "timeout").Int()
		debugLogf("get_media_data start remote=%s sdk_file_id=%s timeout=%d proxy_set=%t", request.RemoteAddr, sdkfileid, timeout, proxy != "")

		isFinish := false
		buffer := bytes.Buffer{}
		indexBuf := ""
		for !isFinish {
			//获取媒体数据
			mediaData, err := client.GetMediaData(indexBuf, sdkfileid, proxy, passwd, int(timeout))
			if err != nil {
				debugLogf("get_media_data fetch failed sdk_file_id=%s: %v", sdkfileid, err)
				responseError(writer, err)
				return
			}
			buffer.Write(mediaData.Data)
			if mediaData.IsFinish {
				isFinish = mediaData.IsFinish
			}
			indexBuf = mediaData.OutIndexBuf
		}

		debugLogf("get_media_data success sdk_file_id=%s bytes=%d", sdkfileid, buffer.Len())
		responseOk(writer, base64.StdEncoding.EncodeToString(buffer.Bytes()))
	})

	debugLogf("server listening on :%s", Cfg.Port)
	server := &http.Server{Addr: ":" + Cfg.Port, Handler: requestLogger(http.DefaultServeMux)}
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Printf("server stopped: %v", err)
	}
}

func requestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if Cfg == nil || !Cfg.DebugLog {
			next.ServeHTTP(w, r)
			return
		}
		started := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("http request method=%s path=%s remote=%s duration=%s", r.Method, r.URL.Path, r.RemoteAddr, time.Since(started))
	})
}

func debugLogf(format string, args ...interface{}) {
	if Cfg != nil && Cfg.DebugLog {
		log.Printf(format, args...)
	}
}

func responseError(w http.ResponseWriter, err error) {
	response(w, 1, err.Error())
}

func responseOk(w http.ResponseWriter, data interface{}) {
	response(w, 0, data)
}

func response(w http.ResponseWriter, errCode int, data interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	resp, _ := sjson.SetBytes([]byte{}, "err_code", errCode)
	resp, _ = sjson.SetBytes(resp, "data", data)
	_, _ = w.Write(resp)
}
