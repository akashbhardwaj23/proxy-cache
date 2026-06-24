package proxy

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

type ProxyObject struct {
	Origin string
	Cache  map[string]Cache
}

func NewProxy(origin *string) *ProxyObject {
	return &ProxyObject{
		Origin: *origin,
		Cache:  make(map[string]Cache),
	}
}

func (p *ProxyObject) HandleHttp(w http.ResponseWriter, r *http.Request) {
	CACHEKEY := r.Method + ":" + r.URL.String()

	if _, ok := p.Cache[CACHEKEY]; !ok {
		fmt.Println("No Cache key present for : ", CACHEKEY)
		request, err := http.NewRequest(r.Method, p.Origin, nil)
		if err != nil {
			w.Write([]byte("Invalid Url"))
			return
		}

		request.Header.Set("Content-Type", "application/json")

		client := &http.Client{
			Timeout: 10 * time.Second,
		}

		// 5. Execute the request
		resp, err := client.Do(request)

		if err != nil {
			fmt.Printf("Failed to read response body: %v\n", err)
			return
		}

		defer resp.Body.Close()

		// 7. Read and process the response
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Printf("Failed to read response body: %v\n", err)
			return
		}

		p.Cache[CACHEKEY] = Cache{
			Response:     *resp,
			ResponseBody: body,
			time:         time.Now(),
		}

		p.ResponseWithHeader(w, resp, body, r, "Miss")
		return
	} else {
		cache := p.Cache[CACHEKEY]

		fmt.Println("Cache key present for : ", CACHEKEY)

		p.ResponseWithHeader(w, &cache.Response, cache.ResponseBody, r, "Hit")

	}

}

func (p *ProxyObject) ResponseWithHeader(w http.ResponseWriter, resp *http.Response, body []byte, r *http.Request, cacheHitOrMiss string) {
	w.Header().Set("X-Cache", cacheHitOrMiss)
	w.WriteHeader(resp.StatusCode)

	for k, v := range resp.Header {
		w.Header()[k] = v
	}

	w.Write(body)
}
