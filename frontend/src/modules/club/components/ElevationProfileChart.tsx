import { Alert, Box, Paper, Stack, Typography } from '@mui/material'
import { useTranslation } from 'react-i18next'

import type { ClubModalityGpxTrackResponse } from '../api'

interface ElevationProfileChartProps {
  track: ClubModalityGpxTrackResponse
}

export function ElevationProfileChart({ track }: ElevationProfileChartProps) {
  const { t } = useTranslation()

  if (!track.summary.has_elevation) {
    return (
      <Alert severity="info" data-testid="elevation-no-data">
        <Typography variant="subtitle2" fontWeight={700}>
          {t('club.detail.noElevationTitle')}
        </Typography>
        <Typography variant="body2">{t('club.detail.noElevationBody')}</Typography>
      </Alert>
    )
  }

  const elevPoints = track.points.filter((p): p is typeof p & { ele: number } => p.ele !== null)
  if (elevPoints.length < 2) {
    return null
  }

  const width = 640
  const height = 130
  const padL = 44
  const padR = 16
  const padT = 16
  const padB = 26
  const chartW = width - padL - padR
  const chartH = height - padT - padB

  const maxDist = Math.max(elevPoints[elevPoints.length - 1].dist_km, 0.01)
  const minEle = track.summary.min_elevation_m ?? Math.min(...elevPoints.map((p) => p.ele))
  const maxEle = track.summary.max_elevation_m ?? Math.max(...elevPoints.map((p) => p.ele))
  const eleSpan = Math.max(maxEle - minEle, 10)

  const xOf = (d: number) => padL + (d / maxDist) * chartW
  const yOf = (e: number) => padT + chartH - ((e - minEle) / eleSpan) * chartH

  const linePath = elevPoints
    .map(
      (p, idx) => `${idx === 0 ? 'M' : 'L'}${xOf(p.dist_km).toFixed(1)} ${yOf(p.ele).toFixed(1)}`,
    )
    .join(' ')
  const areaPath = `${linePath} L${xOf(maxDist).toFixed(1)} ${(padT + chartH).toFixed(1)} L${padL} ${(padT + chartH).toFixed(1)} Z`

  const midEle = Math.round((minEle + maxEle) / 2)

  return (
    <Paper variant="outlined" sx={{ p: 1.5, borderRadius: 2 }} data-testid="elevation-profile">
      <Stack direction="row" justifyContent="space-between" flexWrap="wrap" gap={1} sx={{ mb: 1 }}>
        <Typography variant="caption" fontWeight={700}>
          {t('club.detail.elevationProfile')} · {track.nom}
        </Typography>
        <Typography variant="caption" color="text.secondary">
          {t('club.detail.minEle')}: <strong>{Math.round(minEle)} m</strong> ·{' '}
          {t('club.detail.maxEle')}: <strong>{Math.round(maxEle)} m</strong>
          {track.summary.elevation_gain_m !== null && track.summary.elevation_gain_m !== undefined
            ? ` · ${t('club.detail.gainEle')}: +${track.summary.elevation_gain_m} m`
            : ''}
        </Typography>
      </Stack>

      <Box
        component="svg"
        viewBox={`0 0 ${width} ${height}`}
        sx={{ width: '100%', height: 130, display: 'block' }}
        role="img"
        aria-label={t('club.detail.elevationProfile')}
      >
        <line
          x1={padL}
          y1={padT}
          x2={width - padR}
          y2={padT}
          stroke="#e2e8f0"
          strokeDasharray="3 3"
        />
        <line
          x1={padL}
          y1={padT + chartH / 2}
          x2={width - padR}
          y2={padT + chartH / 2}
          stroke="#e2e8f0"
          strokeDasharray="3 3"
        />
        <line x1={padL} y1={padT + chartH} x2={width - padR} y2={padT + chartH} stroke="#cbd5e1" />
        <text x={2} y={padT + 4} fontSize="10" fill="#64748b">
          {Math.round(maxEle)}m
        </text>
        <text x={2} y={padT + chartH / 2 + 4} fontSize="10" fill="#64748b">
          {midEle}m
        </text>
        <text x={2} y={padT + chartH + 4} fontSize="10" fill="#64748b">
          {Math.round(minEle)}m
        </text>
        <path d={areaPath} fill={track.color_hex} opacity={0.18} />
        <path
          d={linePath}
          fill="none"
          stroke={track.color_hex}
          strokeWidth={2.5}
          strokeLinejoin="round"
        />
        <text x={padL} y={height - 6} fontSize="10" fill="#64748b">
          0 km
        </text>
        <text x={padL + chartW / 2 - 14} y={height - 6} fontSize="10" fill="#64748b">
          {(maxDist / 2).toFixed(1)} km
        </text>
        <text x={width - padR - 36} y={height - 6} fontSize="10" fill="#64748b">
          {maxDist.toFixed(1)} km
        </text>
      </Box>
    </Paper>
  )
}
