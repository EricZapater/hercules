import {
  Alert,
  Button,
  Dialog,
  DialogActions,
  DialogContent,
  DialogTitle,
  FormControl,
  FormHelperText,
  InputLabel,
  MenuItem,
  Select,
  Stack,
  TextField,
} from '@mui/material'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { DeactivationReason } from '../api'

const REASONS: DeactivationReason[] = ['baixa_voluntaria', 'lesio', 'impagament', 'altres']

interface DeactivateAthleteDialogProps {
  open: boolean
  athleteName: string
  submitting: boolean
  onClose: () => void
  onConfirm: (motiu: DeactivationReason, observacions: string) => Promise<void>
}

export function DeactivateAthleteDialog({
  open,
  athleteName,
  submitting,
  onClose,
  onConfirm,
}: DeactivateAthleteDialogProps) {
  const { t } = useTranslation()
  const [motiu, setMotiu] = useState<DeactivationReason | ''>('')
  const [observacions, setObservacions] = useState('')
  const [reasonError, setReasonError] = useState(false)

  useEffect(() => {
    if (open) {
      setMotiu('')
      setObservacions('')
      setReasonError(false)
    }
  }, [open])

  const handleConfirm = async () => {
    if (!motiu) {
      setReasonError(true)
      return
    }
    setReasonError(false)
    await onConfirm(motiu, observacions.trim())
  }

  return (
    <Dialog open={open} onClose={submitting ? undefined : onClose} fullWidth maxWidth="xs">
      <DialogTitle>{t('athletes.deactivateDialog.title', { name: athleteName })}</DialogTitle>
      <DialogContent>
        <Stack spacing={2} sx={{ mt: 1 }}>
          <Alert severity="warning">{t('athletes.deactivateDialog.warning')}</Alert>
          <FormControl fullWidth required error={reasonError}>
            <InputLabel id="deactivate-reason-label">
              {t('athletes.deactivateDialog.reasonLabel')}
            </InputLabel>
            <Select
              labelId="deactivate-reason-label"
              label={t('athletes.deactivateDialog.reasonLabel')}
              value={motiu}
              onChange={(e) => {
                setMotiu(e.target.value as DeactivationReason)
                setReasonError(false)
              }}
            >
              {REASONS.map((r) => (
                <MenuItem key={r} value={r}>
                  {t(`athletes.reasons.${r}`)}
                </MenuItem>
              ))}
            </Select>
            {reasonError && (
              <FormHelperText>{t('athletes.deactivateDialog.reasonRequired')}</FormHelperText>
            )}
          </FormControl>
          <TextField
            label={t('athletes.deactivateDialog.observationsLabel')}
            multiline
            minRows={2}
            value={observacions}
            onChange={(e) => setObservacions(e.target.value)}
            inputProps={{ maxLength: 500 }}
          />
        </Stack>
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose} disabled={submitting}>
          {t('common.cancel')}
        </Button>
        <Button
          color="error"
          variant="contained"
          disabled={submitting}
          onClick={() => void handleConfirm()}
        >
          {t('athletes.deactivateDialog.confirmAction')}
        </Button>
      </DialogActions>
    </Dialog>
  )
}
