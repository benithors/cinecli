package api

import (
	"fmt"

	"github.com/benithors/cinecli/internal/models"
)

type SessionGroup struct {
	Sessions []models.Session `json:"sessions"`
}

func (c *Client) GetMovieSessions(movieID, date string) ([]models.Session, error) {
	var groups []SessionGroup
	endpoint := fmt.Sprintf("/api/v2/moviesweb/%s/sessions?date=%s&location=all", movieID, date)
	err := c.Get(endpoint, &groups)
	if err != nil {
		return nil, err
	}

	var sessions []models.Session
	for _, g := range groups {
		sessions = append(sessions, g.Sessions...)
	}
	return sessions, nil
}

func (c *Client) GetAllMovieSessions(movieID string) ([]models.Session, error) {
	var groups []SessionGroup
	endpoint := fmt.Sprintf("/api/v3/moviesweb/%s/sessions?location=all", movieID)
	err := c.Get(endpoint, &groups)
	if err != nil {
		return nil, err
	}

	var sessions []models.Session
	for _, g := range groups {
		sessions = append(sessions, g.Sessions...)
	}
	return sessions, nil
}
