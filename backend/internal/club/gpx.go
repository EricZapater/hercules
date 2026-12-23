package club

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"math"
	"path/filepath"
	"regexp"
	"strings"
)

const (
	MaxGPXPointsStored = 500
	earthRadiusKm      = 6371.0088
)

var unsafeFilenameChars = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

// ParsedGPX conté el track validat, simplificat i les mètriques calculades.
type ParsedGPX struct {
	Track StoredGPXTrack
}

type rawPoint struct {
	lat float64
	lon float64
	ele *float64
}

type gpxXMLPoint struct {
	Lat *float64 `xml:"lat,attr"`
	Lon *float64 `xml:"lon,attr"`
	Ele *float64 `xml:"ele"`
}

type gpxXMLTrackSeg struct {
	Points []gpxXMLPoint `xml:"trkpt"`
}

type gpxXMLTrack struct {
	Segments []gpxXMLTrackSeg `xml:"trkseg"`
}

type gpxXMLRoute struct {
	Points []gpxXMLPoint `xml:"rtept"`
}

type gpxXMLRoot struct {
	XMLName xml.Name      `xml:"gpx"`
	Tracks  []gpxXMLTrack `xml:"trk"`
	Routes  []gpxXMLRoute `xml:"rte"`
}

// ParseAndValidateGPX valida estrictament un fitxer XML GPX (anti-XXE) i n'extreu geometria i perfil.
func ParseAndValidateGPX(data []byte, maxBytes int) (*ParsedGPX, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty file", ErrInvalidGPX)
	}
	if len(data) > maxBytes {
		return nil, ErrFileTooLarge
	}

	// Protecció estricta anti-XXE / DTD: rebutgem declaracions DOCTYPE i ENTITY.
	upperSample := strings.ToUpper(string(data))
	if strings.Contains(upperSample, "<!DOCTYPE") || strings.Contains(upperSample, "<!ENTITY") {
		return nil, fmt.Errorf("%w: doctype/entity declarations are forbidden", ErrInvalidGPX)
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true
	decoder.Entity = map[string]string{}

	var root gpxXMLRoot
	if err := decoder.Decode(&root); err != nil {
		return nil, fmt.Errorf("%w: invalid xml: %v", ErrInvalidGPX, err)
	}
	if root.XMLName.Local != "gpx" {
		return nil, fmt.Errorf("%w: root element must be <gpx>", ErrInvalidGPX)
	}
	// Ens assegurem que no hi hagi tokens invàlids al final del fitxer.
	for {
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: trailing xml error: %v", ErrInvalidGPX, err)
		}
		if cd, ok := tok.(xml.CharData); ok && len(bytes.TrimSpace(cd)) == 0 {
			continue
		}
		if _, ok := tok.(xml.Comment); ok {
			continue
		}
		return nil, fmt.Errorf("%w: unexpected trailing content", ErrInvalidGPX)
	}

	rawPoints := make([]rawPoint, 0)
	for _, trk := range root.Tracks {
		for _, seg := range trk.Segments {
			for _, p := range seg.Points {
				rp, err := validateGPXPoint(p)
				if err != nil {
					return nil, err
				}
				rawPoints = append(rawPoints, rp)
			}
		}
	}
	// Fallback a <rte><rtept> si no hi ha punts de track.
	if len(rawPoints) == 0 {
		for _, rte := range root.Routes {
			for _, p := range rte.Points {
				rp, err := validateGPXPoint(p)
				if err != nil {
					return nil, err
				}
				rawPoints = append(rawPoints, rp)
			}
		}
	}

	if len(rawPoints) == 0 {
		return nil, fmt.Errorf("%w: no track or route points found", ErrInvalidGPX)
	}

	fullPoints := make([]GpxTrackPoint, len(rawPoints))
	bounds := GpxBounds{
		MinLat: rawPoints[0].lat,
		MaxLat: rawPoints[0].lat,
		MinLon: rawPoints[0].lon,
		MaxLon: rawPoints[0].lon,
	}

	var (
		totalDistKm float64
		elevCount   int
		gainM       float64
		prevEle     *float64
		minEle      float64
		maxEle      float64
	)

	for i, rp := range rawPoints {
		if i > 0 {
			totalDistKm += haversineKm(rawPoints[i-1].lat, rawPoints[i-1].lon, rp.lat, rp.lon)
		}
		if rp.lat < bounds.MinLat {
			bounds.MinLat = rp.lat
		}
		if rp.lat > bounds.MaxLat {
			bounds.MaxLat = rp.lat
		}
		if rp.lon < bounds.MinLon {
			bounds.MinLon = rp.lon
		}
		if rp.lon > bounds.MaxLon {
			bounds.MaxLon = rp.lon
		}

		var eleCopy *float64
		if rp.ele != nil {
			v := math.Round(*rp.ele*10) / 10
			eleCopy = &v
			if elevCount == 0 {
				minEle = v
				maxEle = v
			} else {
				if v < minEle {
					minEle = v
				}
				if v > maxEle {
					maxEle = v
				}
			}
			elevCount++
			if prevEle != nil && v > *prevEle {
				gainM += v - *prevEle
			}
			prevEle = &v
		}

		fullPoints[i] = GpxTrackPoint{
			Lat:    rp.lat,
			Lon:    rp.lon,
			Ele:    eleCopy,
			DistKm: math.Round(totalDistKm*100) / 100,
		}
	}

	hasElevation := elevCount >= 2
	summary := GpxTrackSummary{
		DistanceKm:   math.Round(totalDistKm*100) / 100,
		HasElevation: hasElevation,
		PointsCount:  len(fullPoints),
	}
	if hasElevation {
		gainInt := int(math.Round(gainM))
		minRounded := math.Round(minEle*10) / 10
		maxRounded := math.Round(maxEle*10) / 10
		summary.ElevationGainM = &gainInt
		summary.MinElevationM = &minRounded
		summary.MaxElevationM = &maxRounded
	}

	return &ParsedGPX{
		Track: StoredGPXTrack{
			Summary: summary,
			Bounds:  bounds,
			Points:  simplifyTrackPoints(fullPoints, MaxGPXPointsStored),
		},
	}, nil
}

func validateGPXPoint(p gpxXMLPoint) (rawPoint, error) {
	if p.Lat == nil || p.Lon == nil {
		return rawPoint{}, fmt.Errorf("%w: point missing lat or lon", ErrInvalidGPX)
	}
	if math.IsNaN(*p.Lat) || math.IsInf(*p.Lat, 0) || *p.Lat < -90 || *p.Lat > 90 {
		return rawPoint{}, fmt.Errorf("%w: invalid latitude", ErrInvalidGPX)
	}
	if math.IsNaN(*p.Lon) || math.IsInf(*p.Lon, 0) || *p.Lon < -180 || *p.Lon > 180 {
		return rawPoint{}, fmt.Errorf("%w: invalid longitude", ErrInvalidGPX)
	}
	var ele *float64
	if p.Ele != nil {
		if math.IsNaN(*p.Ele) || math.IsInf(*p.Ele, 0) {
			return rawPoint{}, fmt.Errorf("%w: invalid elevation", ErrInvalidGPX)
		}
		v := *p.Ele
		ele = &v
	}
	return rawPoint{lat: *p.Lat, lon: *p.Lon, ele: ele}, nil
}

func haversineKm(lat1, lon1, lat2, lon2 float64) float64 {
	toRad := math.Pi / 180
	dLat := (lat2 - lat1) * toRad
	dLon := (lon2 - lon1) * toRad
	a := math.Sin(dLat/2)*math.Sin(dLat/2) +
		math.Cos(lat1*toRad)*math.Cos(lat2*toRad)*math.Sin(dLon/2)*math.Sin(dLon/2)
	c := 2 * math.Atan2(math.Sqrt(a), math.Sqrt(1-a))
	return earthRadiusKm * c
}

func simplifyTrackPoints(points []GpxTrackPoint, maxPoints int) []GpxTrackPoint {
	if len(points) <= maxPoints || maxPoints < 2 {
		return points
	}
	out := make([]GpxTrackPoint, 0, maxPoints)
	step := float64(len(points)-1) / float64(maxPoints-1)
	for i := 0; i < maxPoints-1; i++ {
		idx := int(math.Round(float64(i) * step))
		if idx >= len(points) {
			idx = len(points) - 1
		}
		out = append(out, points[idx])
	}
	out = append(out, points[len(points)-1])
	return out
}

// SanitizeGPXFilename neteja el nom de fitxer per a Content-Disposition segur.
func SanitizeGPXFilename(name string) string {
	base := filepath.Base(strings.TrimSpace(name))
	if base == "" || base == "." || base == "/" {
		return "track.gpx"
	}
	base = unsafeFilenameChars.ReplaceAllString(base, "_")
	base = strings.Trim(base, "._-")
	if base == "" {
		return "track.gpx"
	}
	if !strings.HasSuffix(strings.ToLower(base), ".gpx") {
		base += ".gpx"
	}
	if len(base) > 120 {
		base = base[:116] + ".gpx"
	}
	return base
}
