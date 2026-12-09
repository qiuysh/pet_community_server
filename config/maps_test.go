package config

import (
	"strings"
	"testing"
)

func TestNormalizeMapsConfig(t *testing.T) {
	tests := []struct {
		name      string
		input     MapsConfig
		wantURL   string
		wantAttri string
	}{
		{
			name:      "empty falls back to OSM defaults",
			input:     MapsConfig{},
			wantURL:   DefaultMapTileURL,
			wantAttri: DefaultMapAttribution,
		},
		{
			name: "valid custom HTTPS source",
			input: MapsConfig{
				TileURL:     "https://tiles.example.com/{z}/{x}/{y}.png",
				Attribution: "Example Tiles",
			},
			wantURL:   "https://tiles.example.com/{z}/{x}/{y}.png",
			wantAttri: "Example Tiles",
		},
		{
			name: "localhost HTTP allowed for development",
			input: MapsConfig{
				TileURL:     "http://localhost:8080/tiles/{z}/{x}/{y}.png",
				Attribution: "Local",
			},
			wantURL:   "http://localhost:8080/tiles/{z}/{x}/{y}.png",
			wantAttri: "Local",
		},
		{
			name: "missing placeholders falls back",
			input: MapsConfig{
				TileURL:     "https://tiles.example.com/static.png",
				Attribution: "X",
			},
			wantURL:   DefaultMapTileURL,
			wantAttri: "X",
		},
		{
			name: "non-local HTTP falls back",
			input: MapsConfig{
				TileURL:     "http://tiles.example.com/{z}/{x}/{y}.png",
				Attribution: "X",
			},
			wantURL:   DefaultMapTileURL,
			wantAttri: "X",
		},
		{
			name: "secret query param falls back",
			input: MapsConfig{
				TileURL:     "https://tiles.example.com/{z}/{x}/{y}.png?access_key=demo",
				Attribution: "X",
			},
			wantURL:   DefaultMapTileURL,
			wantAttri: "X",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.input
			NormalizeMapsConfig(&got)
			if got.TileURL != tt.wantURL {
				t.Errorf("tile url: got %q, want %q", got.TileURL, tt.wantURL)
			}
			if got.Attribution != tt.wantAttri {
				t.Errorf("attribution: got %q, want %q", got.Attribution, tt.wantAttri)
			}
		})
	}
}

func TestNormalizeMapsConfigLongAttribution(t *testing.T) {
	got := MapsConfig{TileURL: DefaultMapTileURL, Attribution: strings.Repeat("a", 201)}
	NormalizeMapsConfig(&got)
	if got.Attribution != DefaultMapAttribution {
		t.Errorf("long attribution should fall back, got %q", got.Attribution)
	}
}
