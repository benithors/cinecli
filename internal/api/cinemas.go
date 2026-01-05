package api

import (
	"fmt"

	"github.com/benithors/cinecli/internal/models"
)

func (c *Client) GetCinemas() ([]models.Cinema, error) {
	var cinemas []models.Cinema
	err := c.Get("/api/v1/cinemas", &cinemas)
	return cinemas, err
}

func (c *Client) GetCinema(id string) (*models.Cinema, error) {
	var cinema models.Cinema
	err := c.Get(fmt.Sprintf("/api/v1/cinemas/%s", id), &cinema)
	return &cinema, err
}

func (c *Client) GetLocations() ([]models.Location, error) {
	var locations []models.Location
	err := c.Get("/api/v1/locations", &locations)
	return locations, err
}

func (c *Client) GetCinemaMovies(cinemaID, date string) ([]models.Movie, error) {
	var movies []models.Movie
	err := c.Get(fmt.Sprintf("/api/v1/cinemasweb/%s/movies?date=%s", cinemaID, date), &movies)
	return movies, err
}
