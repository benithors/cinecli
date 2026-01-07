package api

import (
	"fmt"

	"github.com/benithors/cinecli/internal/models"
)

func (c *Client) GetMovies(date string) ([]models.Movie, error) {
	var movies []models.Movie
	err := c.Get(fmt.Sprintf("/api/v2/movies?date=%s&location=all", date), &movies)
	return movies, err
}

func (c *Client) GetMovie(slug string) (*models.Movie, error) {
	var movie models.Movie
	err := c.Get(fmt.Sprintf("/api/v1/movies/%s", slug), &movie)
	return &movie, err
}

func (c *Client) GetAvailableDates() ([]string, error) {
	var dates []string
	err := c.Get("/api/v2/movies/filters/dates/list?location=all", &dates)
	return dates, err
}

func (c *Client) GetUpcomingMovies() ([]models.Movie, error) {
	var movies []models.Movie
	err := c.Get("/api/v2/movies/coming-soon?location=all", &movies)
	return movies, err
}
