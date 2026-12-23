package club

import (
	"errors"
	"strings"
	"testing"

	"hercules/backend/internal/shared/storage"
)

func TestParseAndValidateGPXValidTrack(t *testing.T) {
	xmlData := []byte(`<?xml version="1.0" encoding="UTF-8"?>
<gpx version="1.1" creator="HerculesTest">
  <trk>
    <name>Busa</name>
    <trkseg>
      <trkpt lat="42.1000" lon="1.6000"><ele>1000</ele></trkpt>
      <trkpt lat="42.1050" lon="1.6050"><ele>1150</ele></trkpt>
      <trkpt lat="42.1100" lon="1.6100"><ele>1120</ele></trkpt>
      <trkpt lat="42.1150" lon="1.6150"><ele>1270</ele></trkpt>
    </trkseg>
  </trk>
</gpx>`)

	parsed, err := ParseAndValidateGPX(xmlData, storage.MaxClubGpxSizeBytes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !parsed.Track.Summary.HasElevation {
		t.Fatal("expected has_elevation=true")
	}
	if parsed.Track.Summary.PointsCount != 4 {
		t.Fatalf("expected 4 points, got %d", parsed.Track.Summary.PointsCount)
	}
	if parsed.Track.Summary.DistanceKm <= 1.0 {
		t.Fatalf("expected positive distance > 1 km, got %v", parsed.Track.Summary.DistanceKm)
	}
	if parsed.Track.Summary.ElevationGainM == nil || *parsed.Track.Summary.ElevationGainM != 300 {
		t.Fatalf("expected elevation gain 300m, got %v", parsed.Track.Summary.ElevationGainM)
	}
	if parsed.Track.Summary.MinElevationM == nil || *parsed.Track.Summary.MinElevationM != 1000 {
		t.Fatalf("expected min elevation 1000, got %v", parsed.Track.Summary.MinElevationM)
	}
	if parsed.Track.Summary.MaxElevationM == nil || *parsed.Track.Summary.MaxElevationM != 1270 {
		t.Fatalf("expected max elevation 1270, got %v", parsed.Track.Summary.MaxElevationM)
	}
}

func TestParseAndValidateGPXRouteFallbackWithoutElevation(t *testing.T) {
	xmlData := []byte(`<?xml version="1.0"?>
<gpx version="1.1">
  <rte>
    <rtept lat="41.40" lon="2.17"></rtept>
    <rtept lat="41.41" lon="2.18"></rtept>
  </rte>
</gpx>`)

	parsed, err := ParseAndValidateGPX(xmlData, storage.MaxClubGpxSizeBytes)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if parsed.Track.Summary.HasElevation {
		t.Fatal("expected has_elevation=false")
	}
	if parsed.Track.Summary.ElevationGainM != nil {
		t.Fatalf("expected nil elevation gain, got %v", *parsed.Track.Summary.ElevationGainM)
	}
}

func TestParseAndValidateGPXRejectsXXEAndInvalid(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want error
	}{
		{
			name: "empty",
			data: nil,
			want: ErrInvalidGPX,
		},
		{
			name: "doctype xxe",
			data: []byte(`<?xml version="1.0"?><!DOCTYPE gpx [<!ENTITY xxe SYSTEM "file:///etc/passwd">]><gpx><trk><trkseg><trkpt lat="42" lon="1"></trkpt></trkseg></trk></gpx>`),
			want: ErrInvalidGPX,
		},
		{
			name: "not gpx root",
			data: []byte(`<?xml version="1.0"?><svg></svg>`),
			want: ErrInvalidGPX,
		},
		{
			name: "no points",
			data: []byte(`<?xml version="1.0"?><gpx version="1.1"></gpx>`),
			want: ErrInvalidGPX,
		},
		{
			name: "invalid lat",
			data: []byte(`<?xml version="1.0"?><gpx><trk><trkseg><trkpt lat="99" lon="1"></trkpt></trkseg></trk></gpx>`),
			want: ErrInvalidGPX,
		},
		{
			name: "oversized",
			data: []byte(strings.Repeat("a", storage.MaxClubGpxSizeBytes+1)),
			want: ErrFileTooLarge,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := ParseAndValidateGPX(tc.data, storage.MaxClubGpxSizeBytes); !errors.Is(err, tc.want) {
				t.Fatalf("expected %v, got %v", tc.want, err)
			}
		})
	}
}

func TestSanitizeGPXFilename(t *testing.T) {
	if got := SanitizeGPXFilename("../../evil path/serra busa.gpx"); got != "serra_busa.gpx" {
		t.Fatalf("unexpected sanitized filename: %q", got)
	}
	if got := SanitizeGPXFilename("route"); got != "route.gpx" {
		t.Fatalf("expected .gpx extension appended, got %q", got)
	}
	if got := SanitizeGPXFilename(""); got != "track.gpx" {
		t.Fatalf("expected default track.gpx, got %q", got)
	}
}
