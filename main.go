package main

import (
	"context"
	"io"
	"log"
	"net/http"
	"net/http/httputil" //reverse proxy
	"net/url"           //parsing url to *url.Url
	"sync"
	"time"
)

type Backend struct {
	Url            *url.URL
	Weight         int32
	BackendHandler func(w http.ResponseWriter, req *http.Request)
	CurrentWeight  int32
}
type backendURLKey struct{}

func main() {

	backendHandler := func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, "HelloWorld")
	}

	backendOne := Backend{
		Url:            makeUrl("http://localhost:9001"),
		Weight:         5,
		BackendHandler: backendHandler,
		CurrentWeight:  0,
	}
	backendTwo := Backend{
		Url:            makeUrl("http://localhost:9002"),
		Weight:         3,
		BackendHandler: backendHandler,
		CurrentWeight:  0,
	}
	backendThree := Backend{
		Url:            makeUrl("http://localhost:9003"),
		Weight:         4,
		BackendHandler: backendHandler,
		CurrentWeight:  0,
	}

	backends := []*Backend{&backendOne, &backendTwo, &backendThree}
	makeBackendServers(backends)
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

	proxy := &httputil.ReverseProxy{
		Rewrite: func(pr *httputil.ProxyRequest) {
			target := pr.In.Context().Value(backendURLKey{}).(*url.URL)
			pr.SetURL(target)
		},
	}

	proxyMux := http.NewServeMux()

	proxyMux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		// First: rate limit
		if !checkTokens(&bucket, &mu) {
			http.Error(w, "Rate limit exceeded", http.StatusTooManyRequests)
			return
		}

		// Second: select backend
		backend := loadBalancer(backends)

		if backend == nil {
			http.Error(w, "No available backend", http.StatusServiceUnavailable)
			return
		}

		// Third: attach selected backend URL to this request
		ctx := context.WithValue(r.Context(), backendURLKey{}, backend.Url)
		r = r.WithContext(ctx)

		// Fourth: forward through the SAME proxy
		proxy.ServeHTTP(w, r)
	})

	log.Fatal(http.ListenAndServe(":8080", proxyMux))

}

// checks tokens before each request or returns 429
func checkTokens(bucket *int, mu *sync.Mutex) bool {
	mu.Lock()
	defer mu.Unlock()

	if *bucket < 1 {
		return false
	}

	*bucket--
	return true
}

func makeUrl(rawUrl string) *url.URL {
	target, err := url.Parse(rawUrl)
	if err != nil {
		log.Fatal(err)
	}
	return target
}

func makeBackendServers(backends []*Backend) {

	for _, backend := range backends {
		backendMux := http.NewServeMux()
		backendMux.HandleFunc("/hello", backend.BackendHandler)
		//go because we want it to have a concurrent goroutine (since they are shaing http resources hehe)
		go func() {
			log.Fatal(http.ListenAndServe(backend.Url.Host, backendMux))
		}()
	}
	//printing the og helloworld

}

func loadBalancer(backends []*Backend) *Backend {
	for _, backend := range backends {
		backend.CurrentWeight += backend.Weight
	}
	var chosenBackend *Backend
	maxWeight := int32(0)

	for _, backend := range backends {

		if backend.CurrentWeight < maxWeight {
			continue
		} else {
			maxWeight = backend.CurrentWeight
			chosenBackend = backend
		}

	}
	chosenBackend.CurrentWeight = chosenBackend.CurrentWeight - chosenBackend.Weight
	return chosenBackend

}
