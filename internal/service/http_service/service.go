package httpservice

import (
	"bytes"
	"context"
	"encoding/json"
	"io/ioutil"
	"log"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type HttpClientWrapper struct {
	Client *http.Client
	Log    bool
	Name   string
}

func NewHttpClientWrapper(ctx context.Context, name, host, ip string, timeout time.Duration, https string, logSwitch bool) *HttpClientWrapper {
	transport := &http.Transport{
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			start := time.Now()
			conn, err := (&net.Dialer{}).DialContext(ctx, network, addr)
			if logSwitch {
				log.Printf("[HTTP][%s] TCP connect %s %s, cost=%v, err=%v", name, network, addr, time.Since(start), err)
			}
			return conn, err
		},
		MaxIdleConns:        100,
		MaxIdleConnsPerHost: 10,
	}
	return &HttpClientWrapper{
		Client: &http.Client{
			Timeout:   timeout,
			Transport: transport,
		},
		Log:  logSwitch,
		Name: name,
	}
}

func (h *HttpClientWrapper) Do(req *http.Request) (*http.Response, error) {
	if h.Log {
		log.Printf("[HTTP][%s] Request: %s %s", h.Name, req.Method, req.URL.String())
		if req.Body != nil {
			body, _ := ioutil.ReadAll(req.Body)
			log.Printf("[HTTP][%s] Request Body: %s", h.Name, string(body))
			req.Body = ioutil.NopCloser(bytes.NewBuffer(body))
		}
	}
	start := time.Now()
	resp, err := h.Client.Do(req)
	cost := time.Since(start)
	if h.Log {
		if err != nil {
			log.Printf("[HTTP][%s] Response error: %v, cost=%v", h.Name, err, cost)
		} else {
			log.Printf("[HTTP][%s] Response: %s, cost=%v", h.Name, resp.Status, cost)
			if resp.Body != nil {
				body, _ := ioutil.ReadAll(resp.Body)
				log.Printf("[HTTP][%s] Response Body: %s", h.Name, string(body))
				resp.Body = ioutil.NopCloser(bytes.NewBuffer(body))
			}
		}
	}
	return resp, err
}

// 新增簡單呼叫方法
// method: "GET"/"POST"/...
// path: 完整 URL 或相對於 host 的路徑
// headers: map[string]string
// params: map[string][]string (GET 會自動加到 query，POST 會 encode 成 body)
func (h *HttpClientWrapper) DoRequest(ctx context.Context, method, path string, headers map[string]string, params map[string][]string) (*http.Response, error) {
	var req *http.Request
	var err error

	if method == "GET" {
		// 用 url.Values 組 query string
		if len(params) > 0 {
			q := url.Values(params).Encode()
			if q != "" {
				if strings.Contains(path, "?") {
					path += "&" + q
				} else {
					path += "?" + q
				}
			}
		}
		req, err = http.NewRequestWithContext(ctx, method, path, nil)
	} else {
		// POST/PUT 等 encode 為 x-www-form-urlencoded
		form := url.Values(params).Encode()
		req, err = http.NewRequestWithContext(ctx, method, path, bytes.NewBufferString(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return h.Do(req)
}

// 便捷方法
func (h *HttpClientWrapper) Get(ctx context.Context, path string, headers map[string]string, params map[string][]string) (*http.Response, error) {
	return h.DoRequest(ctx, "GET", path, headers, params)
}

func (h *HttpClientWrapper) Post(ctx context.Context, path string, headers map[string]string, params map[string][]string) (*http.Response, error) {
	return h.DoRequest(ctx, "POST", path, headers, params)
}

func (h *HttpClientWrapper) Put(ctx context.Context, path string, headers map[string]string, params map[string][]string) (*http.Response, error) {
	return h.DoRequest(ctx, "PUT", path, headers, params)
}

func (h *HttpClientWrapper) Delete(ctx context.Context, path string, headers map[string]string, params map[string][]string) (*http.Response, error) {
	return h.DoRequest(ctx, "DELETE", path, headers, params)
}

func (h *HttpClientWrapper) DoJSON(ctx context.Context, method, path string, headers map[string]string, body interface{}) (*http.Response, error) {
	data, err := json.Marshal(body)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, method, path, bytes.NewBuffer(data))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return h.Do(req)
}

func (h *HttpClientWrapper) PostJSON(ctx context.Context, path string, headers map[string]string, body interface{}) (*http.Response, error) {
	return h.DoJSON(ctx, "POST", path, headers, body)
}

func (h *HttpClientWrapper) PutJSON(ctx context.Context, path string, headers map[string]string, body interface{}) (*http.Response, error) {
	return h.DoJSON(ctx, "PUT", path, headers, body)
}
