package cmd

import (
	"fmt"
	"strings"

	"github.com/benithors/cinecli/internal/api"
	"github.com/benithors/cinecli/internal/config"
	"github.com/benithors/cinecli/internal/ui"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:   "config",
	Short: "Manage cinecli configuration",
	Long: `Manage cinecli configuration including favorite cinemas.

Examples:
  cinecli config show              # Show current config
  cinecli config add 1003 1004     # Add favorite cinemas
  cinecli config remove 1003       # Remove favorite cinema
  cinecli config set-location wien # Set default location`,
}

var configShowCmd = &cobra.Command{
	Use:   "show",
	Short: "Show current configuration",
	RunE:  runConfigShow,
}

var configAddCmd = &cobra.Command{
	Use:   "add [cinema-ids...]",
	Short: "Add favorite cinemas",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runConfigAdd,
}

var configRemoveCmd = &cobra.Command{
	Use:   "remove [cinema-ids...]",
	Short: "Remove favorite cinemas",
	Args:  cobra.MinimumNArgs(1),
	RunE:  runConfigRemove,
}

var configLocationCmd = &cobra.Command{
	Use:   "set-location [location]",
	Short: "Set default location filter",
	Args:  cobra.ExactArgs(1),
	RunE:  runConfigLocation,
}

func init() {
	configCmd.AddCommand(configShowCmd)
	configCmd.AddCommand(configAddCmd)
	configCmd.AddCommand(configRemoveCmd)
	configCmd.AddCommand(configLocationCmd)
}

func runConfigShow(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	ui.PrintHeader("CONFIGURATION")
	fmt.Printf("Config file: %s\n\n", config.ConfigPath())

	if cfg.DefaultLocation != "" {
		fmt.Printf("%s %s\n", ui.HeaderStyle.Render("Default Location:"), cfg.DefaultLocation)
	} else {
		fmt.Printf("%s %s\n", ui.HeaderStyle.Render("Default Location:"), ui.SubtleStyle.Render("(not set)"))
	}

	fmt.Println()
	fmt.Println(ui.HeaderStyle.Render("Favorite Cinemas:"))

	if len(cfg.FavoriteCinemas) == 0 {
		fmt.Println(ui.SubtleStyle.Render("  (none)"))
		fmt.Println()
		fmt.Println("Add favorites with: cinecli config add <cinema-id>")
	} else {
		client := api.NewClient()
		cinemas, _ := client.GetCinemas()

		cinemaMap := make(map[string]string)
		for _, c := range cinemas {
			cinemaMap[c.ID] = c.Name
		}

		for _, id := range cfg.FavoriteCinemas {
			name := cinemaMap[id]
			if name == "" {
				name = "(unknown)"
			}
			fmt.Printf("  %s - %s\n", id, name)
		}
	}

	fmt.Println()
	return nil
}

func runConfigAdd(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	client := api.NewClient()
	cinemas, err := client.GetCinemas()
	if err != nil {
		return fmt.Errorf("fetching cinemas: %w", err)
	}

	cinemaMap := make(map[string]string)
	for _, c := range cinemas {
		cinemaMap[c.ID] = c.Name
	}

	for _, id := range args {
		name := cinemaMap[id]
		if name == "" {
			fmt.Printf("Unknown cinema ID: %s\n", id)
			continue
		}
		cfg.AddFavorite(id)
		fmt.Printf("Added: %s - %s\n", id, name)
	}

	if err := cfg.Save(); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	return nil
}

func runConfigRemove(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	for _, id := range args {
		cfg.RemoveFavorite(id)
		fmt.Printf("Removed: %s\n", id)
	}

	if err := cfg.Save(); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	return nil
}

func runConfigLocation(cmd *cobra.Command, args []string) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("loading config: %w", err)
	}

	cfg.DefaultLocation = strings.ToLower(args[0])

	if err := cfg.Save(); err != nil {
		return fmt.Errorf("saving config: %w", err)
	}

	fmt.Printf("Default location set to: %s\n", cfg.DefaultLocation)
	return nil
}
