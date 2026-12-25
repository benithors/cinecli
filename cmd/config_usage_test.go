package cmd

import (
	"io"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/benithors/cinecli/internal/api"
	"github.com/benithors/cinecli/internal/config"
)

func TestCinemasUsesSavedLocationUnlessOverridden(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	cfg := config.Config{DefaultLocation: "wien"}
	if err := cfg.Save(); err != nil {
		t.Fatal(err)
	}
	flag := cinemasCmd.Flags().Lookup("location")
	original, changed := cinemasLocation, flag.Changed
	t.Cleanup(func() { cinemasLocation, flag.Changed = original, changed })
	for _, want := range []string{"wien", "tirol", ""} {
		if want != "wien" {
			if err := cinemasCmd.Flags().Set("location", want); err != nil {
				t.Fatal(err)
			}
		}
		if got, err := selectedLocation(cinemasCmd); err != nil || got != want {
			t.Fatalf("got %q, %v; want %q", got, err, want)
		}
	}
}

type showtimeTransport struct{}

func (showtimeTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	body := "{\"id\":\"1\"}"
	if strings.HasSuffix(req.URL.Path, "/sessions") {
		body = "[{\"sessions\":[{\"cinemaName\":\"Test\"}]}]"
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
}

func TestShowtimesInvalidConfig(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	if err := (&config.Config{}).Save(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(config.ConfigPath(), []byte("["), 0600); err != nil {
		t.Fatal(err)
	}
	old, all := http.DefaultTransport, showtimesAll
	t.Cleanup(func() { http.DefaultTransport, showtimesAll = old, all })
	http.DefaultTransport = showtimeTransport{}
	showtimesAll = false
	if err := showMovieShowtimes(api.NewClient(), "test", "2026-01-02"); err == nil || !strings.Contains(err.Error(), "loading config") {
		t.Fatalf("got %v, want config error", err)
	}
	showtimesAll = true
	if err := showMovieShowtimes(api.NewClient(), "test", "2026-01-02"); err != nil {
		t.Fatal(err)
	}
}
