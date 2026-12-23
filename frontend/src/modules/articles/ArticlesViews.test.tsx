import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import '../../i18n'
import { articlesApi } from './api'
import { ArticlesListView } from './views/ArticlesListView'

vi.mock('./api', () => ({
  articlesApi: {
    list: vi.fn(),
    create: vi.fn(),
    update: vi.fn(),
    updateStatus: vi.fn(),
  },
}))

const sampleArticle = {
  id: '11111111-1111-1111-1111-111111111111',
  tenant_id: '22222222-2222-2222-2222-222222222222',
  codi: 'Q-MES',
  nom: 'Quota Trail Mensual',
  descripcio: 'Seguiment setmanal',
  categoria: 'quota_recurrent' as const,
  periodicitat_mesos: 1 as const,
  preu_base: 55,
  iva_percentatge: 21,
  preu_pvp: 66.55,
  actiu: true,
  active_athletes_count: 14,
  created_at: '2026-12-01T10:00:00Z',
  updated_at: '2026-12-01T10:00:00Z',
}

describe('ArticlesListView', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(articlesApi.list).mockResolvedValue({
      items: [sampleArticle],
      total: 1,
      page: 1,
      page_size: 20,
    })
  })

  it('renders articles list and warns about active athletes before deactivation', async () => {
    const user = userEvent.setup()
    vi.mocked(articlesApi.updateStatus).mockResolvedValue({ ...sampleArticle, actiu: false })
    render(<ArticlesListView />)

    expect(await screen.findByText('Quota Trail Mensual')).toBeInTheDocument()
    expect(screen.getByText('66,55 €')).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Desactivar' }))
    expect(await screen.findByText(/14 atletes actius/)).toBeInTheDocument()

    await user.click(screen.getByRole('button', { name: 'Confirmar desactivació' }))
    await waitFor(() => {
      expect(articlesApi.updateStatus).toHaveBeenCalledWith(sampleArticle.id, false, true)
    })
  })
})
