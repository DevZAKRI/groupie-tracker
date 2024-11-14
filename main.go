package main

import (
	"fmt"
	"groupie/backend"
	"net/http"
)

func main() {
	http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))
	http.HandleFunc("/", backend.IndexHandler)
	http.HandleFunc("/artist/", backend.ArtistHandler) // Dynamic artist page route
	fmt.Println("Server Started: http://localhost:8080")
	err := http.ListenAndServe(":8080", nil)
	if err != nil {
		fmt.Println(err)
		fmt.Println("Server Failed")
		return
	}

}
