package cmd

import (
	"fmt"
	"github.com/benithors/cinecli/internal/config"
	"strings"

	"github.com/benithors/cinecli/internal/api"
	"github.com/benithors/cinecli/internal/ui"
	"github.com/spf13/cobra"
)

var cinemasLocation string

var cinemasCmd = &cobra.Command{
	Use:   "cinemas [id]",
	Short: "List cinemas or show cinema details",
	Long: `List all Cineplexx cinemas or show details for a specific cinema.

Examples:
  cinecli cinemas                # List cinemas in the configured location
  cinecli cinemas --location wien # Filter by state
  cinecli cinemas 1003           # Show details for cinema ID 1003`,
	Args: cobra.MaximumNArgs(1),
	RunE: runCinemas,
}

func init() {
	cinemasCmd.Flags().StringVarP(&cinemasLocation, "location", "l", "", "Filter by location (e.g., wien, tirol)")
}

func runCinemas(cmd *cobra.Command, args []string) error {
	client := api.NewClient()

	if len(args) > 0 {
		return showCinemaDetails(client, args[0])
	}

	location, err := selectedLocation(cmd)
	if err != nil {
		return err
	}
	return listCinemas(client, strings.ToLower(location))
}

func selectedLocation(cmd *cobra.Command) (string, error) {
	if cmd.Flags().Changed("location") {
		return cinemasLocation, nil
	}
	cfg, err := config.Load()
	if err != nil {
		return "", fmt.Errorf("loading config: %w", err)
	}
	return cfg.DefaultLocation, nil
}

func listCinemas(client *api.Client, location string) error {
	cinemas, err := client.GetCinemas()
	if err != nil {
		return fmt.Errorf("fetching cinemas: %w", err)
	}

	locations, err := client.GetLocations()
	if err != nil {
		return fmt.Errorf("fetching locations: %w", err)
	}

	cinemaLocation := make(map[string]string)
	for _, loc := range locations {
		for _, id := range loc.Items {
			cinemaLocation[fmt.Sprintf("%d", id)] = loc.Name
		}
	}

	ui.PrintHeader("CINEPLEXX CINEMAS")

	fmt.Printf("%-6s %-35s %-20s %s\n",
		ui.HeaderStyle.Render("ID"),
		ui.HeaderStyle.Render("Name"),
		ui.HeaderStyle.Render("Location"),
		ui.HeaderStyle.Render("Address"))
	fmt.Println(ui.SubtleStyle.Render(strings.Repeat("─", 90)))

	for _, c := range cinemas {
		loc := cinemaLocation[c.ID]

		if !strings.Contains(strings.ToLower(loc), location) {
			continue
		}

		name := ui.Truncate(c.Name, 33)
		address := ui.Truncate(c.Address1+", "+c.Address2, 30)

		fmt.Printf("%-6s %-35s %-20s %s\n",
			c.ID, name, loc, address)
	}

	fmt.Println()
	return nil
}

func showCinemaDetails(client *api.Client, id string) error {
	cinema, err := client.GetCinema(id)
	if err != nil {
		return fmt.Errorf("fetching cinema: %w", err)
	}

	ui.PrintHeader(strings.ToUpper(cinema.Name))

	fmt.Println()
	fmt.Printf("%s %s\n", ui.HeaderStyle.Render("Address:"), cinema.Address1)
	fmt.Printf("%s %s\n", ui.HeaderStyle.Render("City:"), cinema.Address2)
	fmt.Printf("%s %s\n", ui.HeaderStyle.Render("Phone:"), cinema.PhoneNumber)
	fmt.Printf("%s %s\n", ui.HeaderStyle.Render("Hours:"), cinema.WorkingHours)

	if cinema.PublicTransport != "" {
		fmt.Println()
		fmt.Printf("%s\n", ui.HeaderStyle.Render("Public Transport:"))
		fmt.Println(ui.SubtleStyle.Render(cinema.PublicTransport))
	}

	if cinema.ParkingInfo != "" {
		fmt.Println()
		fmt.Printf("%s\n", ui.HeaderStyle.Render("Parking:"))
		fmt.Println(ui.SubtleStyle.Render(cinema.ParkingInfo))
	}

	fmt.Println()
	return nil
}
