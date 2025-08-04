package helpers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"sync"
	"time"

	"github.com/gojek/heimdall/v7"
	"github.com/gojek/heimdall/v7/httpclient"
)

type Httpx struct {
	BaseUrl string
	pool    sync.Pool
}

type HttpxRequest struct {
	Data        *string
	QueryParams *string
	Headers     map[string]string
}

func NewHttpx(baseUrl string) *Httpx {
	return &Httpx{
		BaseUrl: baseUrl,
		pool: sync.Pool{
			New: func() interface{} {
				timeout := 10000 * time.Millisecond
				backoff := heimdall.NewExponentialBackoff(3*time.Second, 15*time.Second, 2, 0)
				retrier := heimdall.NewRetrier(backoff)

				return httpclient.NewClient(
					httpclient.WithHTTPTimeout(timeout),
					httpclient.WithRetrier(retrier),
					httpclient.WithRetryCount(3),
				)
			},
		},
	}
}

func (m *Httpx) Get(res any, path string, data HttpxRequest) error {
	return m.getAndUnmarshalJson(res, path, data)
}

func (m *Httpx) Post(res any, path string, data HttpxRequest) error {
	return m.postAndUnmarshalJson(res, path, data)
}

func (m *Httpx) getAndUnmarshalJson(res any, path string, data HttpxRequest) error {
	client := m.pool.Get().(*httpclient.Client)
	url := fmt.Sprintf("%s%s", m.BaseUrl, path)

	if data.QueryParams != nil {
		url = url + "?" + *data.QueryParams
	}

	jB, err := json.Marshal(data)
	if err != nil {
		return err
	}

	dataReader := strings.NewReader("")
	if data.Data != nil {
		dataReader = strings.NewReader(string(jB))
	}

	req, err := http.NewRequest(http.MethodGet, url, dataReader)
	if err != nil {
		return err
	}

	if data.Headers != nil {
		for key, value := range data.Headers {
			req.Header.Set(key, value)
		}
	}

	rcv := getPointer(res)

	rsp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer rsp.Body.Close()

	if err := json.NewDecoder(rsp.Body).Decode(rcv); err != nil {
		fmt.Println("error decoding response", err)
		return err
	}

	return nil
}

func (m *Httpx) postAndUnmarshalJson(res any, path string, data HttpxRequest) error {
	client := m.pool.Get().(*httpclient.Client)
	url := fmt.Sprintf("%s%s", m.BaseUrl, path)

	if data.QueryParams != nil {
		url = url + "?" + *data.QueryParams
	}

	dataReader := strings.NewReader("")
	if data.Data != nil {
		dataReader = strings.NewReader(*data.Data)
	}

	req, err := http.NewRequest(http.MethodPost, url, dataReader)
	if err != nil {
		return err
	}

	req.Header.Add("content-type", "application/json")
	if data.Headers != nil {
		for key, value := range data.Headers {
			req.Header.Set(key, value)
		}
	}

	rcv := getPointer(res)

	rsp, err := client.Do(req)
	if err != nil {
		return err
	}

	defer rsp.Body.Close()

	if err := json.NewDecoder(rsp.Body).Decode(rcv); err != nil {
		return err
	}

	return nil
}

func getPointer(v interface{}) interface{} {
	vv := valueOf(v)
	if vv.Kind() == reflect.Ptr {
		return v
	}
	return reflect.New(vv.Type()).Interface()
}

func valueOf(i interface{}) reflect.Value {
	return reflect.ValueOf(i)
}
