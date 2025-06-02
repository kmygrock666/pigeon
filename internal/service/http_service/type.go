package httpservice

import "net/http"

type Body []byte

type Response struct {
	Header  http.Header
	Cookies []*http.Cookie
	Body    Body
	Code    int
	Err     error
}
