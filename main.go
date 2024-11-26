package main

import (
	"encoding/json"
	"fmt"
	"groupie/server"
	"net/http"
)

func main() {
	http.HandleFunc("/assets/", server.AssetsHandler)
	//http.Handle("/assets/", http.StripPrefix("/assets/", http.FileServer(http.Dir("assets"))))
	http.HandleFunc("/artist/", server.ArtistHandler)
	http.HandleFunc("/", server.HomeHandler)
	http.HandleFunc("/about/", server.AboutHandler)
	fmt.Print("http://localhost:8080")
	err := http.ListenAndServe("localhost:8080", nil)
	if err != nil {
		fmt.Println("Server Failed!!")
	}

}