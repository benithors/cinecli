package cmd

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/benithors/cinecli/internal/api"
	"github.com/benithors/cinecli/internal/config"
	"github.com/benithors/cinecli/internal/models"
	"github.com/benithors/cinecli/internal/ui"
	"github.com/spf13/cobra"
)

var showtimesMovie string
var showtimesCinema string
var showtimesDate string
var showtimesAll bool

var showtimesCmd = &cobra.Command{
	Use:   "showtimes",
	Short: "Show movie showtimes",
	Long: `Show showtimes for a movie or cinema.

When showing movie showtimes, results are filtered to your favorite cinemas.
Use --all to show all cinemas.

Examples:
  cinecli showtimes -m anaconda              # Showtimes at favorite cinemas
  cinecli showtimes -m anaconda --all        # Showtimes at all cinemas
  cinecli showtimes -c 1003                  # Showtimes at Donau Zentrum
  cinecli showtimes -m anaconda -d 2026-01-06 # Specific date`,
	RunE: runShowtimes,
}

func init() {
	showtimesCmd.Flags().StringVarP(&showtimesMovie, "movie", "m", "", "Movie slug or ID")
	showtimesCmd.Flags().StringVarP(&showtimesCinema, "cinema", "c", "", "Cinema ID")
	showtimesCmd.Flags().StringVarP(&showtimesDate, "date", "d", "", "Date (YYYY-MM-DD)")
	showtimesCmd.Flags().BoolVarP(&showtimesAll, "all", "a", false, "Show all cinemas (ignore favorites)")
}

func runShowtimes(cmd *cobra.Command, args []string) error {
	if showtimesMovie == "" && showtimesCinema == "" {
		return fmt.Errorf("please specify --movie or --cinema")
	}

	client := api.NewClient()
	date := showtimesDate
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	if showtimesMovie != "" {
		return showMovieShowtimes(client, showtimesMovie, date)
	}

	return showCinemaShowtimes(client, showtimesCinema, date)
}

func showMovieShowtimes(client *api.Client, movieSlug, date string) error {
	// First get movie details
	movie, err := client.GetMovie(movieSlug)
	if err != nil {
		return fmt.Errorf("fetching movie: %w", err)
	}

	// Get sessions
	sessions, err := client.GetMovieSessions(movie.ID, date)
	if err != nil {
		return fmt.Errorf("fetching sessions: %w", err)
	}

	if len(sessions) == 0 {
		fmt.Println()
		fmt.Printf("No showtimes found for %s on %s\n", movie.DisplayTitle(), date)
		fmt.Println()
		return nil
	}

	// Load config for favorites filtering
	cfg, _ := config.Load()
	filterByFavorites := !showtimesAll && cfg.HasFavorites()

	// Filter sessions by favorites if applicable
	if filterByFavorites {
		var filtered []models.Session
		for _, s := range sessions {
			if cfg.IsFavorite(s.CinemaID) {
				filtered = append(filtered, s)
			}
		}
		sessions = filtered

		if len(sessions) == 0 {
			fmt.Println()
			fmt.Printf("No showtimes at your favorite cinemas for %s on %s\n", movie.DisplayTitle(), date)
			fmt.Println(ui.SubtleStyle.Render("Use --all to see all cinemas"))
			fmt.Println()
			return nil
		}
	}

	// Sort by showtime
	sort.Slice(sessions, func(i, j int) bool {
		return sessions[i].Showtime < sessions[j].Showtime
	})

	// Group by cinema
	byCinema := make(map[string][]models.Session)
	cinemaOrder := []string{}
	for _, s := range sessions {
		if _, exists := byCinema[s.CinemaName]; !exists {
			cinemaOrder = append(cinemaOrder, s.CinemaName)
		}
		byCinema[s.CinemaName] = append(byCinema[s.CinemaName], s)
	}

	headerSuffix := ""
	if filterByFavorites {
		headerSuffix = " (favorites)"
	}
	ui.PrintHeader(fmt.Sprintf("%s - %s%s", strings.ToUpper(movie.DisplayTitle()), date, headerSuffix))

	for _, cinemaName := range cinemaOrder {
		cinemaSessions := byCinema[cinemaName]
		fmt.Println()
		fmt.Println(ui.HeaderStyle.Render(cinemaName))
		fmt.Println(ui.SubtleStyle.Render(strings.Repeat("─", 50)))

		fmt.Printf("%-8s %-12s %-10s %s\n",
			ui.SubtleStyle.Render("Time"),
			ui.SubtleStyle.Render("Screen"),
			ui.SubtleStyle.Render("Tech"),
			ui.SubtleStyle.Render("Status"))

		for _, s := range cinemaSessions {
			fmt.Printf("%-8s %-12s %-10s %s\n",
				s.ShowtimeFormatted(),
				s.ScreenName,
				s.TechFormatted(),
				s.StatusSymbol())
		}
	}

	fmt.Println()
	return nil
}

func showCinemaShowtimes(client *api.Client, cinemaID, date string) error {
	// Get cinema details
	cinema, err := client.GetCinema(cinemaID)
	if err != nil {
		return fmt.Errorf("fetching cinema: %w", err)
	}

	// Get movies with sessions
	movies, err := client.GetCinemaMovies(cinemaID, date)
	if err != nil {
		return fmt.Errorf("fetching movies: %w", err)
	}

	ui.PrintHeader(fmt.Sprintf("%s - %s", strings.ToUpper(cinema.Name), date))

	for _, m := range movies {
		if len(m.Sessions) == 0 {
			continue
		}

		fmt.Println()
		fmt.Printf("%s (%s, %s)\n",
			ui.HeaderStyle.Render(m.DisplayTitle()),
			m.Rating,
			m.RuntimeFormatted())
		fmt.Println(ui.SubtleStyle.Render(strings.Repeat("─", 50)))

		// Sort sessions by time
		sort.Slice(m.Sessions, func(i, j int) bool {
			return m.Sessions[i].Showtime < m.Sessions[j].Showtime
		})

		fmt.Printf("%-8s %-12s %-10s %s\n",
			ui.SubtleStyle.Render("Time"),
			ui.SubtleStyle.Render("Screen"),
			ui.SubtleStyle.Render("Tech"),
			ui.SubtleStyle.Render("Status"))

		for _, s := range m.Sessions {
			fmt.Printf("%-8s %-12s %-10s %s\n",
				s.ShowtimeFormatted(),
				s.ScreenName,
				s.TechFormatted(),
				s.StatusSymbol())
		}
	}

	fmt.Println()
	return nil
}
