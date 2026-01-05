package models

import "fmt"

type Movie struct {
	ID                      string    `json:"id"`
	HOFilmCode              string    `json:"HOFilmCode"`
	CorporateFilmID         string    `json:"corporateFilmId"`
	PosterImage             string    `json:"posterImage"`
	Title                   string    `json:"title"`
	TitleCalculated         string    `json:"titleCalculated"`
	TitleOriginalCalculated string    `json:"titleOriginalCalculated"`
	Trailers                []Trailer `json:"trailers"`
	Director                string    `json:"director"`
	Directors               []string  `json:"directors"`
	StartDate               string    `json:"startDate"`
	OpeningDate             string    `json:"openingDate"`
	Genres                  []string  `json:"genres"`
	ComingSoon              bool      `json:"comingSoon"`
	Rating                  string    `json:"rating"`
	RatingDescription       string    `json:"ratingDescription"`
	RunTime                 int       `json:"runTime"`
	Gallery                 []string  `json:"gallery"`
	CinemaIDs               []string  `json:"cinemaIds"`
	OriginLangCMS           string    `json:"originLangCMS"`
	DistributorName         string    `json:"distributorName"`
	ShortURL                string    `json:"shortURL"`
	ShortSynopsis           string    `json:"shortSynopsis"`
	DescriptionCalculated   string    `json:"descriptionCalculated"`
	Sessions                []Session `json:"sessions"`
}

type Trailer struct {
	TrailerKey         string `json:"trailerKey"`
	KeyframeURL        string `json:"keyframeUrl"`
	VideoURL           string `json:"videoUrl"`
	UniversalPlayerURL string `json:"universalPlayerUrl"`
}

func (m *Movie) DisplayTitle() string {
	if m.TitleCalculated != "" {
		return m.TitleCalculated
	}
	return m.Title
}

func (m *Movie) RuntimeFormatted() string {
	hours := m.RunTime / 60
	mins := m.RunTime % 60
	if hours > 0 {
		return fmt.Sprintf("%dh %dm", hours, mins)
	}
	return fmt.Sprintf("%dm", mins)
}

func (m *Movie) GenresFormatted() string {
	if len(m.Genres) == 0 {
		return "-"
	}
	result := m.Genres[0]
	for i := 1; i < len(m.Genres) && i < 3; i++ {
		result += ", " + m.Genres[i]
	}
	return result
}
