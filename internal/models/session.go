package models

import (
	"fmt"
	"time"
)

type Session struct {
	ID                     string       `json:"id"`
	SalesChannels          string       `json:"salesChannels"`
	CinemaID               string       `json:"cinemaId"`
	MovieID                string       `json:"movieId"`
	SessionID              string       `json:"sessionId"`
	CinemaName             string       `json:"cinemaName"`
	ScreenName             string       `json:"screenName"`
	ScreenNumber           int          `json:"screenNumber"`
	Technologies           [][]string   `json:"technologies"`
	Showtime               string       `json:"showtime"`
	IsAllocatedSeating     bool         `json:"isAllocatedSeating"`
	Status                 string       `json:"status"`
	Restrictions           Restrictions `json:"restrictions"`
	ConceptAttributesNames []string     `json:"conceptAttributesNames"`
}

type Restrictions struct {
	MaxTickets         int `json:"maxTickets"`
	MaxReservedTickets int `json:"maxReservedTickets"`
}

func (s *Session) ShowtimeFormatted() string {
	t, err := time.Parse(time.RFC3339, s.Showtime)
	if err != nil {
		return s.Showtime
	}
	return t.Format("15:04")
}

func (s *Session) DateFormatted() string {
	t, err := time.Parse(time.RFC3339, s.Showtime)
	if err != nil {
		return ""
	}
	return t.Format("Mon, Jan 2")
}

func (s *Session) TechFormatted() string {
	if len(s.Technologies) == 0 || len(s.Technologies[0]) == 0 {
		return "2D"
	}
	result := s.Technologies[0][0]
	for i := 1; i < len(s.Technologies[0]) && i < 2; i++ {
		result += ", " + s.Technologies[0][i]
	}
	return result
}

func (s *Session) StatusSymbol() string {
	switch s.Status {
	case "green":
		return fmt.Sprintf("\033[32m●\033[0m Available")
	case "yellow":
		return fmt.Sprintf("\033[33m●\033[0m Limited")
	case "red":
		return fmt.Sprintf("\033[31m●\033[0m Sold Out")
	default:
		return fmt.Sprintf("\033[90m●\033[0m %s", s.Status)
	}
}
