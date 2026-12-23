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
	maxGPXInputPoints  = 250000
	earthRadiusKm      = 6371.0088
)

var unsafeFilenameChars = regexp.MustCompile(`[^a-zA-Z0-9._-]+`)

// ParsedGPX conté el track validat, simplificat i les mètriques calculades.
type ParsedGPX struct {
	Track StoredGPXTrack
}

type rawPoint struct {
	lat    float64
	lon    float64
	ele    *float64
	newSeg bool
}

// ParseAndValidateGPX valida estrictament un fitxer XML GPX en streaming (anti-XXE i baixa memòria) i n'extreu geometria i perfil.
func ParseAndValidateGPX(data []byte, maxBytes int) (*ParsedGPX, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: empty file", ErrInvalidGPX)
	}
	if len(data) > maxBytes {
		return nil, ErrFileTooLarge
	}

	decoder := xml.NewDecoder(bytes.NewReader(data))
	decoder.Strict = true
	decoder.Entity = map[string]string{}

	var (
		rootSeen    bool
		rootClosed  bool
		depth       int
		inTrk       bool
		inTrkSeg    bool
		inRte       bool
		trkSegStart bool
		rteSegStart bool
		trkPoints   []rawPoint
		rtePoints   []rawPoint
	)

	for {
		tok, err := decoder.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("%w: invalid xml: %v", ErrInvalidGPX, err)
		}

		switch t := tok.(type) {
		case xml.Directive:
			// Protecció estricta anti-XXE / DTD: rebutgem declaracions DOCTYPE i ENTITY sense copiar tot el buffer.
			return nil, fmt.Errorf("%w: doctype/entity declarations are forbidden", ErrInvalidGPX)
		case xml.ProcInst, xml.Comment:
			continue
		case xml.CharData:
			if rootClosed && len(bytes.TrimSpace(t)) > 0 {
				return nil, fmt.Errorf("%w: unexpected trailing content", ErrInvalidGPX)
			}
		case xml.StartElement:
			if rootClosed {
				return nil, fmt.Errorf("%w: unexpected trailing content", ErrInvalidGPX)
			}
			if !rootSeen {
				if t.Name.Local != "gpx" {
					return nil, fmt.Errorf("%w: root element must be <gpx>", ErrInvalidGPX)
				}
				rootSeen = true
				depth = 1
				continue
			}
			depth++
			switch t.Name.Local {
			case "trk":
				if depth == 2 {
					inTrk = true
				}
			case "trkseg":
				if inTrk && depth == 3 {
					inTrkSeg = true
					trkSegStart = true
				}
			case "rte":
				if depth == 2 {
					inRte = true
					rteSegStart = true
				}
			case "trkpt":
				if inTrkSeg && depth == 4 {
					rp, err := decodeStreamGPXPoint(decoder, t, trkSegStart)
					if err != nil {
						return nil, err
					}
					depth-- // decodeStreamGPXPoint consumeix el </trkpt>
					trkSegStart = false
					if len(trkPoints) >= maxGPXInputPoints {
						return nil, fmt.Errorf("%w: too many track points", ErrInvalidGPX)
					}
					trkPoints = append(trkPoints, rp)
				}
			case "rtept":
				if inRte && depth == 3 {
					rp, err := decodeStreamGPXPoint(decoder, t, rteSegStart)
					if err != nil {
						return nil, err
					}
					depth-- // decodeStreamGPXPoint consumeix el </rtept>
					rteSegStart = false
					if len(rtePoints) >= maxGPXInputPoints {
						return nil, fmt.Errorf("%w: too many route points", ErrInvalidGPX)
					}
					rtePoints = append(rtePoints, rp)
				}
			}
		case xml.EndElement:
			if depth == 1 && t.Name.Local == "gpx" {
				rootClosed = true
			}
			if t.Name.Local == "trkseg" && depth == 3 {
				inTrkSeg = false
			} else if t.Name.Local == "trk" && depth == 2 {
				inTrk = false
			} else if t.Name.Local == "rte" && depth == 2 {
				inRte = false
			}
			if depth > 0 {
				depth--
			}
		}
	}

	if !rootSeen || !rootClosed {
		return nil, fmt.Errorf("%w: root element must be <gpx>", ErrInvalidGPX)
	}

	rawPoints := trkPoints
	if len(rawPoints) == 0 {
		rawPoints = rtePoints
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
		// No sumem salts en línia recta entre segments <trkseg> separats.
		if i > 0 && !rp.newSeg {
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
			if !rp.newSeg && prevEle != nil && v > *prevEle {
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

type gpxXMLPoint struct {
	Lat *float64 `xml:"lat,attr"`
	Lon *float64 `xml:"lon,attr"`
	Ele *float64 `xml:"ele"`
}

func decodeStreamGPXPoint(decoder *xml.Decoder, start xml.StartElement, newSeg bool) (rawPoint, error) {
	var p gpxXMLPoint
	if err := decoder.DecodeElement(&p, &start); err != nil {
		return rawPoint{}, fmt.Errorf("%w: invalid point xml: %v", ErrInvalidGPX, err)
	}
	rp, err := validateGPXPoint(p)
	if err != nil {
		return rawPoint{}, err
	}
	rp.newSeg = newSeg
	return rp, nil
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
