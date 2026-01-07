package cmd

import (
	"fmt"
	"strings"
	"time"

	"github.com/benithors/cinecli/internal/api"
	"github.com/benithors/cinecli/internal/ui"
	"github.com/spf13/cobra"
)

var moviesUpcoming bool
var moviesDate string

var moviesCmd = &cobra.Command{
	Use:   "movies [slug]",
	Short: "List movies or show movie details",
	Long: `List currently playing movies or show details for a specific movie.

Examples:
  cinecli movies              # List now playing
  cinecli movies --upcoming   # Coming soon
  cinecli movies anaconda     # Show details for Anaconda`,
	Args: cobra.MaximumNArgs(1),
	RunE: runMovies,
}

func init() {
	moviesCmd.Flags().BoolVarP(&moviesUpcoming, "upcoming", "u", false, "Show upcoming movies")
	moviesCmd.Flags().StringVarP(&moviesDate, "date", "d", "", "Filter by date (YYYY-MM-DD)")
}

func runMovies(cmd *cobra.Command, args []string) error {
	client := api.NewClient()

	// If slug provided, show movie details
	if len(args) > 0 {
		return showMovieDetails(client, args[0])
	}

	// Otherwise list movies
	return listMovies(client)
}

func listMovies(client *api.Client) error {
	if moviesUpcoming {
		return listUpcomingMovies(client)
	}

	date := moviesDate
	if date == "" {
		date = time.Now().Format("2006-01-02")
	}

	movies, err := client.GetMovies(date)
	if err != nil {
		return fmt.Errorf("fetching movies: %w", err)
	}

	ui.PrintHeader(fmt.Sprintf("MOVIES - %s", date))

	fmt.Printf("%-30s %-10s %-10s %s\n",
		ui.HeaderStyle.Render("Title"),
		ui.HeaderStyle.Render("Rating"),
		ui.HeaderStyle.Render("Runtime"),
		ui.HeaderStyle.Render("Genres"))
	fmt.Println(ui.SubtleStyle.Render(strings.Repeat("─", 70)))

	for _, m := range movies {
		title := ui.Truncate(m.DisplayTitle(), 28)
		rating := m.Rating
		if rating == "" {
			rating = "-"
		}
		runtime := m.RuntimeFormatted()
		genres := m.GenresFormatted()

		fmt.Printf("%-30s %-10s %-10s %s\n",
			title, rating, runtime, genres)
	}

	fmt.Println()
	return nil
}

func listUpcomingMovies(client *api.Client) error {
	movies, err := client.GetUpcomingMovies()
	if err != nil {
		return fmt.Errorf("fetching upcoming movies: %w", err)
	}

	ui.PrintHeader("UPCOMING MOVIES")

	fmt.Printf("%-12s %-28s %-10s %s\n",
		ui.HeaderStyle.Render("Release"),
		ui.HeaderStyle.Render("Title"),
		ui.HeaderStyle.Render("Runtime"),
		ui.HeaderStyle.Render("Genres"))
	fmt.Println(ui.SubtleStyle.Render(strings.Repeat("─", 75)))

	for _, m := range movies {
		release := formatReleaseDate(m.StartDate)
		title := ui.Truncate(m.DisplayTitle(), 26)
		runtime := m.RuntimeFormatted()
		genres := m.GenresFormatted()

		fmt.Printf("%-12s %-28s %-10s %s\n",
			release, title, runtime, genres)
	}

	fmt.Println()
	return nil
}

func formatReleaseDate(dateStr string) string {
	t, err := time.Parse("2006-01-02", dateStr)
	if err != nil {
		return dateStr
	}
	return t.Format("02 Jan 2006")
}

func showMovieDetails(client *api.Client, slug string) error {
	movie, err := client.GetMovie(slug)
	if err != nil {
		return fmt.Errorf("fetching movie: %w", err)
	}

	ui.PrintHeader(strings.ToUpper(movie.DisplayTitle()))

	fmt.Println()
	fmt.Printf("%s %s\n", ui.HeaderStyle.Render("Rating:"), movie.Rating)
	fmt.Printf("%s %s\n", ui.HeaderStyle.Render("Runtime:"), movie.RuntimeFormatted())
	fmt.Printf("%s %s\n", ui.HeaderStyle.Render("Genres:"), movie.GenresFormatted())
	fmt.Printf("%s %s\n", ui.HeaderStyle.Render("Director:"), movie.Director)
	fmt.Printf("%s %s\n", ui.HeaderStyle.Render("Release:"), movie.StartDate)
	fmt.Printf("%s %s\n", ui.HeaderStyle.Render("Distributor:"), movie.DistributorName)

	if movie.ShortSynopsis != "" {
		fmt.Println()
		fmt.Println(ui.SubtleStyle.Render(movie.ShortSynopsis))
	}

	if len(movie.Trailers) > 0 {
		fmt.Println()
		fmt.Printf("%s %s\n", ui.HeaderStyle.Render("Trailer:"), movie.Trailers[0].VideoURL)
	}

	fmt.Println()
	return nil
}
