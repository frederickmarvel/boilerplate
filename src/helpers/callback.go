package helpers

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/gojek/heimdall/v7/httpclient"
	"gitlab.com/dana-kripto-indonesia/nobi-golang-starter/src/constant"
	"gitlab.com/hmcorp/earn-pool/integration/clog"
)

func Callback(url string, data any) error {
	client := httpclient.NewClient(httpclient.WithHTTPTimeout(1000 * time.Millisecond))

	dataBytes, err := json.Marshal(data)
	if err != nil {
		fmt.Println("Callback:", err)
		clog.SendclogRPC(clog.ClogRPC{
			Event:   constant.ClogEventError,
			Level:   clog.ERROR,
			Title:   "Error parsing callback data",
			Message: err.Error(),
			Fields: []clog.ClogFieldRPC{
				{Key: "source", Value: GetCaller()},
			},
		}, clog.LogDiscord)
		return err
	}

	resp, err := client.Post(url, bytes.NewBuffer(dataBytes), nil)
	if err != nil {
		fmt.Println("Callback error sending request:", err)
		clog.SendclogRPC(clog.ClogRPC{
			Event:   constant.ClogEventError,
			Level:   clog.ERROR,
			Title:   "Error sending request to callback url",
			Message: err.Error(),
			Fields: []clog.ClogFieldRPC{
				{Key: "source", Value: GetCaller()},
				{Key: "url", Value: url},
				{Key: "error", Value: err},
			},
		}, clog.LogDiscord)
		return err
	}

	bodyReq, err := io.ReadAll(resp.Request.Body)
	headReq, _ := json.Marshal(resp.Request.Header)
	bodyRes, err := io.ReadAll(resp.Body)
	headRes, _ := json.Marshal(resp.Header)

	fmt.Printf("Callback URL: %s\n- Req Headers: %s\n- Req: %s\n- Res Headers: %s\n- Res: %s\n", url, string(headReq), string(bodyReq), string(bodyRes), string(headRes))
	clog.SendclogRPC(clog.ClogRPC{
		Event:   constant.ClogEventInfo,
		Level:   clog.INFO,
		Title:   "Callback Sent",
		Message: fmt.Sprintf("URL: %s", url),
		Fields: []clog.ClogFieldRPC{
			{Key: "source", Value: GetCaller()},
			{Key: "status code", Value: resp.StatusCode},
			{Key: "status", Value: resp.Status},
			{Key: "req header", Value: string(headReq)},
			{Key: "req", Value: string(bodyReq)},
			{Key: "res header", Value: string(headRes)},
			{Key: "res", Value: string(bodyRes)},
		},
	}, clog.LogDiscord)

	return nil
}

func CallbackIgnore(url string, data any) {
	CallbackWithFunc(url, data)
}

func CallbackWithFunc(url string, data any, fn ...func(error)) {
	go func() {
		if strings.HasPrefix(url, "http://") || strings.HasPrefix(url, "https://") {
			err := Callback(url, data)
			if err != nil {
				if len(fn) > 0 {
					fn[0](err)
				}
			}
		}
	}()
}
