package backend

type Artists []struct {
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

type Locations struct {
	Id       int      `json:"id"`
	Location []string `json:"location"`
	DatesURL string
}
type Dates struct {
	Id   int      `json:"id"`
	Date []string `json:"date"`
}
type ConcertDates struct {
	ArtistID int    `json:"id"`
	Date     string `json:"date"`
}
