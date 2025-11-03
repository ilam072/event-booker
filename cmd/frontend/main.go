package main

import (
	"log"
	"net/http"
)

func main() {
	fs := http.FileServer(http.Dir("./cmd/frontend"))
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.ServeFile(w, r, "./cmd/frontend/admin.html")
			return
		}
		fs.ServeHTTP(w, r)
	})

	log.Println("Сервер запущен на http://localhost:5500")
	log.Fatal(http.ListenAndServe(":5500", nil))
}
