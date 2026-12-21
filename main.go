package main

import (
	"io"
	"log"
	"net/http"
	"net/http/httputil" //reverse proxy
	"net/url"           //parsing url to *url.Url
	"sync"
	"time"
)

func main() {

	bucket := 0
	var mu sync.Mutex

	//refill bucket each second
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()

		for range ticker.C {
			mu.Lock()
			bucket += 2
			if bucket > 10 {
				bucket = 10
			}
			mu.Unlock()
		}
	}()
	backendHandler := func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, "HelloWorld")
	}
	backendMux := http.NewServeMux()
	backendMux.HandleFunc("/hello", backendHandler)
	go func() {
		log.Fatal(http.ListenAndServe(":9000", backendMux))
	}()

	target, err := url.Parse("http://localhost:9000")
	if err != nil {
		log.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxyMux := http.NewServeMux()
	proxyMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		checkTokens(w, r, proxy, &bucket, &mu)
	})
	log.Fatal(http.ListenAndServe(":8080", proxyMux))

}

func checkTokens(w http.ResponseWriter, r *http.Request, proxy *httputil.ReverseProxy, bucket *int, mu *sync.Mutex) {
	mu.Lock()
	if *bucket >= 1 {
		*bucket--
		mu.Unlock()

		proxy.ServeHTTP(w, r)
		return
	}
	mu.Unlock()
	http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)

}
