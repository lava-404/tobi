package main

import (
	"log"
	"net/http"
	"net/http/httputil" //reverse proxy
	"net/url"           //parsing url in *url.Url
)

func main() {
	target, err := url.Parse("http://localhost:9000")
	if err != nil {
		log.Fatal(err)
	}
	proxy := httputil.NewSingleHostReverseProxy(target)

	/*proxy_handler := func(w http.ResponseWriter, req *http.Request) {
		io.WriteString(w, "HelloWorld")

	}*/

	http.HandleFunc("/", proxy.ServeHTTP)
	log.Fatal(http.ListenAndServe(":8080", nil))

}
