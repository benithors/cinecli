package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "cinecli",
	Short: "Browse Cineplexx cinemas, movies, and showtimes",
	Long: `Cinecli is a CLI tool for browsing Cineplexx Austria.

Browse movies, cinemas, and showtimes from your terminal.

Examples:
  cinecli movies              # List now playing movies
  cinecli cinemas             # List all cinemas
  cinecli showtimes -m sonic  # Showtimes for a movie`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(moviesCmd)
	rootCmd.AddCommand(cinemasCmd)
	rootCmd.AddCommand(showtimesCmd)
	rootCmd.AddCommand(configCmd)
	rootCmd.AddCommand(versionCmd)
}
