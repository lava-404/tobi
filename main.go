package main

import (
	"io"
	"log"
	"net/http"
	"net/http/httputil" //reverse proxy
	"net/url"           //parsing url to *url.Url
)

func main() {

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
	proxyMux.Handle("/", proxy)
	log.Fatal(http.ListenAndServe(":8080", proxyMux))
}
