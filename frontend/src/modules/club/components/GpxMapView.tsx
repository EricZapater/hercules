import { Box } from '@mui/material'
import L from 'leaflet'
import 'leaflet/dist/leaflet.css'
import { useEffect, useRef } from 'react'

import type { ClubModalityGpxTrackResponse } from '../api'

interface GpxMapViewProps {
  tracks: ClubModalityGpxTrackResponse[]
  activeModalityId: string
  startEndLabel: string
}

export function GpxMapView({ tracks, activeModalityId, startEndLabel }: GpxMapViewProps) {
  const containerRef = useRef<HTMLDivElement | null>(null)
  const mapRef = useRef<L.Map | null>(null)
  const layerGroupRef = useRef<L.LayerGroup | null>(null)

  useEffect(() => {
    if (!containerRef.current || mapRef.current) return

    const map = L.map(containerRef.current, {
      zoomControl: true,
      scrollWheelZoom: false,
    }).setView([41.8, 1.5], 9)

    L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '&copy; OpenStreetMap contributors',
      maxZoom: 18,
    }).addTo(map)

    layerGroupRef.current = L.layerGroup().addTo(map)
    mapRef.current = map

    return () => {
      map.remove()
      mapRef.current = null
      layerGroupRef.current = null
    }
  }, [])

  useEffect(() => {
    const map = mapRef.current
    const group = layerGroupRef.current
    if (!map || !group) return

    group.clearLayers()
    const allLatLngs: L.LatLngTuple[] = []

    tracks.forEach((track) => {
      if (track.points.length === 0) return
      const latlngs: L.LatLngTuple[] = track.points.map((p) => [p.lat, p.lon])
      allLatLngs.push(...latlngs)

      const isActive = track.modality_id === activeModalityId
      const line = L.polyline(latlngs, {
        color: track.color_hex,
        weight: isActive ? 4.5 : 3,
        opacity: isActive ? 0.95 : 0.65,
        dashArray: isActive ? undefined : '6 5',
      }).addTo(group)

      if (isActive) {
        line.bringToFront()
        const start = latlngs[0]
        const end = latlngs[latlngs.length - 1]
        L.circleMarker(start, {
          radius: 7,
          fillColor: '#047857',
          color: '#ffffff',
          weight: 2,
          fillOpacity: 1,
        })
          .bindTooltip(startEndLabel)
          .addTo(group)
        if (latlngs.length > 1) {
          L.circleMarker(end, {
            radius: 6,
            fillColor: '#b91c1c',
            color: '#ffffff',
            weight: 2,
            fillOpacity: 1,
          }).addTo(group)
        }
      }
    })

    if (allLatLngs.length > 0) {
      map.fitBounds(L.latLngBounds(allLatLngs), { padding: [24, 24] })
    }
  }, [tracks, activeModalityId, startEndLabel])

  return (
    <Box
      ref={containerRef}
      data-testid="club-gpx-map"
      sx={{
        width: '100%',
        height: 300,
        borderRadius: 2,
        overflow: 'hidden',
        border: '1px solid',
        borderColor: 'divider',
        bgcolor: 'grey.100',
      }}
    />
  )
}
