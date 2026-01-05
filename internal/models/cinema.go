package models

type Cinema struct {
	ID              string   `json:"id"`
	Name            string   `json:"name"`
	CinemaURLName   string   `json:"cinemaUrlName"`
	Image           string   `json:"image"`
	PhoneNumber     string   `json:"phoneNumber"`
	Address1        string   `json:"address1"`
	Address2        string   `json:"address2"`
	City            string   `json:"city"`
	ParkingInfo     string   `json:"parkingInfo"`
	PublicTransport string   `json:"publicTransport"`
	WorkingHours    string   `json:"workingHours"`
	Geo             GeoPoint `json:"geo"`
	Gallery         []string `json:"gallery"`
	Social          []Social `json:"social"`
	IsDriveInCinema bool     `json:"isDriveInCinema"`
}

type GeoPoint struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type Social struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type Location struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Items   []int  `json:"items"`
	StateID string `json:"stateId"`
}
