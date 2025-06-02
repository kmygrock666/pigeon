package httpservice

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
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
	Host   string
	IP     string
	SSL    string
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
		Host: host,
		IP:   ip,
		SSL:  https,
	}
}

func (h *HttpClientWrapper) formateURL(uri string) (url string) {
	addr := h.IP
	if h.IP == "127.0.0.1" && h.Host != "" {
		addr = h.Host
	}

	if !strings.Contains(uri, "http:") && !strings.Contains(uri, "https:") {
		url = h.SSL + "://" + addr + uri
	} else {
		url = uri
	}

	return
}

func (h *HttpClientWrapper) Do(req *http.Request) *Response {
	if h.Log {
		log.Printf("[HTTP][%s] Request: %s %s", h.Name, req.Method, req.URL.String())
		if req.Header != nil {
			log.Printf("[HTTP][%s] Request Headers: %v", h.Name, req.Header)
		}
		if req.Body != nil {
			body, _ := io.ReadAll(req.Body)
			log.Printf("[HTTP][%s] Request Body: %s", h.Name, string(body))
			req.Body = io.NopCloser(bytes.NewBuffer(body))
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
				body, _ := io.ReadAll(resp.Body)
				log.Printf("[HTTP][%s] Response Body: %s", h.Name, string(body))
				resp.Body = io.NopCloser(bytes.NewBuffer(body))
			}
		}
	}
	if err != nil {
		return &Response{Err: err}
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return &Response{
		Header:  resp.Header,
		Cookies: resp.Cookies(),
		Body:    body,
		Code:    resp.StatusCode,
		Err:     nil,
	}
}

// 新增簡單呼叫方法
// method: "GET"/"POST"/...
// path: 完整 URL 或相對於 host 的路徑
// headers: map[string]string
// params: map[string][]string (GET 會自動加到 query，POST 會 encode 成 body)
func (h *HttpClientWrapper) DoRequest(ctx context.Context, method, path string, headers map[string]string, params map[string][]string) *Response {
	var req *http.Request
	var err error

	// 自動補 host
	path = h.formateURL(path)
	if method == "GET" {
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
		form := url.Values(params).Encode()
		req, err = http.NewRequestWithContext(ctx, method, path, bytes.NewBufferString(form))
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if err != nil {
		return &Response{Err: err}
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return h.Do(req)
}

// 便捷方法
func (h *HttpClientWrapper) Get(ctx context.Context, path string, headers map[string]string, params map[string][]string) *Response {
	return h.DoRequest(ctx, "GET", path, headers, params)
}

func (h *HttpClientWrapper) Post(ctx context.Context, path string, headers map[string]string, params map[string][]string) *Response {
	return h.DoRequest(ctx, "POST", path, headers, params)
}

func (h *HttpClientWrapper) Put(ctx context.Context, path string, headers map[string]string, params map[string][]string) *Response {
	return h.DoRequest(ctx, "PUT", path, headers, params)
}

func (h *HttpClientWrapper) Delete(ctx context.Context, path string, headers map[string]string, params map[string][]string) *Response {
	return h.DoRequest(ctx, "DELETE", path, headers, params)
}

func (h *HttpClientWrapper) DoJSON(ctx context.Context, method, path string, headers map[string]string, body interface{}) *Response {
	data, err := json.Marshal(body)
	if err != nil {
		return &Response{Err: err}
	}

	path = h.formateURL(path)
	req, err := http.NewRequestWithContext(ctx, method, path, bytes.NewBuffer(data))
	if err != nil {
		return &Response{Err: err}
	}
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	return h.Do(req)
}

func (h *HttpClientWrapper) PostJSON(ctx context.Context, path string, headers map[string]string, body interface{}) *Response {
	return h.DoJSON(ctx, "POST", path, headers, body)
}

func (h *HttpClientWrapper) PutJSON(ctx context.Context, path string, headers map[string]string, body interface{}) *Response {
	return h.DoJSON(ctx, "PUT", path, headers, body)
}
