package tests

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExamples(t *testing.T) {
	cases := []struct{ file, want string }{
		{"greenhouse.conf", `temperature = { night = 18.5, day = 23.5 }
liters_per_bed = [0.25, 0.5, 0.25]
beds = 3`},
		{"audio.conf", `sample_rate_hz = 48000.0
channels = [{ input = 1.0, gain_db = -6.0 }, { input = 2.0, gain_db = 3.5 }]
channel_count = 2`},
		{"transit.conf", `headway_minutes = { weekday = 8.0, weekend = 12.0 }
departures_before_noon = [6.0, 8.0, 10.0]`},
	}
	for _, tt := range cases {
		t.Run(tt.file, func(t *testing.T) {
			source, err := os.ReadFile(filepath.Join("..", "examples", tt.file))
			if err != nil {
				t.Fatal(err)
			}
			checkTranslation(t, string(source), tt.want)
		})
	}
}
