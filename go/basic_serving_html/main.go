package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, "WEB SERVICES WITH GO.")
	})
	http.HandleFunc("/homepage", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./hello.html")
	})

	http.ListenAndServe(":3000", nil)

}
