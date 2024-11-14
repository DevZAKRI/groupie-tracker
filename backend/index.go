package backend

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strconv"
)

var artists Artists

type artist struct {
	Id              int      `json:"id"`
	ImageURL        string   `json:"image"`
	Name            string   `json:"name"`
	Members         []string `json:"members"`
	CreationDate    int      `json:"creationDate"`
	FirstAlbum      string   `json:"firstAlbum"`
	LocationURL     string   `json:"location"`
	ConcertDatesURL string   `json:"concertDates"`
	RelationsURL    string   `json:"relations"`
}

func IndexHandler(w http.ResponseWriter, r *http.Request) {
	bands, err := http.Get("https://groupietrackers.herokuapp.com/api/artists")
	if err != nil {
		fmt.Println(err)
		return
	}
	defer bands.Body.Close()

	//var artists Artists
	err = json.NewDecoder(bands.Body).Decode(&artists)
	if err != nil {
		fmt.Println(err)
		return
	}
	template, err := template.ParseFiles("./templates/index.html")
	if err != nil {
		fmt.Println(err)
		return
	}
	template.Execute(w, artists)
}

func ArtistHandler(w http.ResponseWriter, r *http.Request) {
	var templates = template.Must(template.ParseGlob("templates/artist.html"))
	idStr := r.URL.Path[len("/artist/"):]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	// Find the artist by ID
	var artist artist
	found := false
	for _, a := range artists {
		if a.Id == id {
			artist = a
			found = true
			break
		}
	}
	
	if !found {
		http.NotFound(w, r)
		return
	}

	templates.ExecuteTemplate(w, "artist.html", artist)
}
