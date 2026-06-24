package proxy

import (
	"net/http"
	"time"
)

type Cache struct {
	Response     http.Response
	ResponseBody []byte
	time         time.Time
}
