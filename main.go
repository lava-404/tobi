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

	//refill bucket each second in a different go routine
	go func() {
		ticker := time.NewTicker(time.Second)
		//ticker stops after the loop has run faaah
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

	//printing the og helloworld
	backendHandler := func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, "HelloWorld")
	}
	backendMux := http.NewServeMux()
	backendMux.HandleFunc("/hello", backendHandler)
	//go because we want it to have a concurrent goroutine (since they are shaing http resources hehe)
	go func() {
		log.Fatal(http.ListenAndServe(":9000", backendMux))
	}()

	target, err := url.Parse("http://localhost:9000")
	if err != nil {
		log.Fatal(err)
	}
	//creates a reverse proxy listening to backend, hail package http
	proxy := httputil.NewSingleHostReverseProxy(target)
	proxyMux := http.NewServeMux()
	proxyMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		checkTokens(w, r, proxy, &bucket, &mu)
	})
	log.Fatal(http.ListenAndServe(":8080", proxyMux))

}

// checks tokens before each request or returns 429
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
