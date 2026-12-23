import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { AxiosError, AxiosHeaders } from 'axios'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import '../../i18n'
import { useAuthStore } from '../auth/store'
import { academyApi } from './api'
import { SafeMarkdown } from './components/SafeMarkdown'
import { useAcademyStore } from './store'
import { AcademyCatalogView } from './views/AcademyCatalogView'
import { AcademyLessonDetailView } from './views/AcademyLessonDetailView'
import { AcademyLessonEditorView } from './views/AcademyLessonEditorView'
import { AcademyLessonProgressView } from './views/AcademyLessonProgressView'
import { AcademyManageListView } from './views/AcademyManageListView'

vi.mock('./api', () => ({
  academyApi: {
    listCategories: vi.fn(),
    createCategory: vi.fn(),
    updateCategory: vi.fn(),
    reorderCategories: vi.fn(),
    deleteCategory: vi.fn(),
    listFilterCoaches: vi.fn(),
    listTags: vi.fn(),
    listManageLessons: vi.fn(),
    getManageLesson: vi.fn(),
    createLesson: vi.fn(),
    updateLesson: vi.fn(),
    updateLessonPublish: vi.fn(),
    reorderLessons: vi.fn(),
    deleteLesson: vi.fn(),
    uploadCover: vi.fn(),
    deleteCover: vi.fn(),
    uploadImage: vi.fn(),
    updateImage: vi.fn(),
    reorderImages: vi.fn(),
    deleteImage: vi.fn(),
    uploadDocument: vi.fn(),
    reorderDocuments: vi.fn(),
    deleteDocument: vi.fn(),
    addExternalVideo: vi.fn(),
    presignVideoUpload: vi.fn(),
    uploadPresignedVideo: vi.fn(),
    confirmVideoUpload: vi.fn(),
    updateVideo: vi.fn(),
    reorderVideos: vi.fn(),
    deleteVideo: vi.fn(),
    getLessonProgress: vi.fn(),
    listAthleteCatalog: vi.fn(),
    getAthleteLessonDetail: vi.fn(),
    setAthleteLessonCompletion: vi.fn(),
    setAthleteChecklistItem: vi.fn(),
  },
}))

const CAT_ID = '11111111-1111-1111-1111-111111111111'
const LESSON_ID = '22222222-2222-2222-2222-222222222222'
const ITEM_ID = '33333333-3333-3333-3333-333333333333'

const sampleCategory = {
  id: CAT_ID,
  nom: 'Tècnica',
  ordre: 0,
  lessons_count: 1,
  created_at: '2026-12-23T10:00:00Z',
  updated_at: '2026-12-23T10:00:00Z',
}

const sampleSummary = {
  id: LESSON_ID,
  titol: 'Respiració trail',
  categoria_id: CAT_ID,
  categoria_nom: 'Tècnica',
  portada_url: null,
  tags: ['trail'],
  ordre: 0,
  publicada: true,
  videos_count: 1,
  images_count: 0,
  documents_count: 1,
  checklist_count: 1,
  progress: { active_athletes_count: 2, viewed_count: 1, completed_count: 1, pending_count: 1 },
  created_at: '2026-12-23T10:00:00Z',
  updated_at: '2026-12-23T10:00:00Z',
}

const sampleAthleteDetail = {
  id: LESSON_ID,
  titol: 'Respiració trail',
  descripcio: '## Guia\nText de prova <script>window.__xss=1</script>',
  categoria_id: CAT_ID,
  categoria_nom: 'Tècnica',
  portada_url: null,
  tags: ['trail'],
  videos: [
    {
      id: 'v1',
      titol: 'Vídeo YT',
      source: 'youtube' as const,
      external_url: 'https://www.youtube.com/watch?v=dQw4w9WgXcQ',
      embed_url: 'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ',
      playback_url: 'https://www.youtube-nocookie.com/embed/dQw4w9WgXcQ',
      mime_type: null,
      mida_bytes: null,
      ordre: 0,
      created_at: '2026-12-23T10:00:00Z',
    },
  ],
  images: [],
  documents: [],
  checklist_items: [{ id: ITEM_ID, text: 'Practicar 10 min', ordre: 0, completed: false }],
  progress: {
    estat: 'vista' as const,
    first_viewed_at: '2026-12-23T10:00:00Z',
    last_viewed_at: '2026-12-23T10:00:00Z',
    completed: false,
    completed_at: null,
    checklist_completed_count: 0,
    checklist_total_count: 1,
  },
}

describe('academy module views & security', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    useAcademyStore.setState({
      categories: [],
      tags: [],
      coaches: [],
      manageList: null,
      currentLesson: null,
      progressReport: null,
      catalog: null,
      athleteLesson: null,
      loading: false,
      error: null,
    })
    useAuthStore.setState({
      user: {
        id: 'u-coach',
        nom: 'Marc',
        cognoms: 'Soler',
        email: 'marc@club.cat',
        role: 'coach',
        is_tenant_admin: false,
        idioma: 'ca',
        must_change_password: false,
        tenant: null,
      },
      isInitialized: true,
    })
  })

  it('SafeMarkdown never renders raw HTML scripts or dangerous javascript URLs', () => {
    const { container } = render(
      <SafeMarkdown content={'**Segur** <script>alert(1)</script> [click](javascript:alert(2))'} />,
    )
    expect(container.querySelector('script')).toBeNull()
    expect(container.textContent).toContain('Segur')
    const anchor = container.querySelector('a')
    expect(anchor?.getAttribute('href') ?? '').not.toContain('javascript:')
  })

  it('AcademyManageListView lists lessons, shows Q1-A scope and handles 409 CATEGORY_HAS_LESSONS', async () => {
    vi.mocked(academyApi.listCategories).mockResolvedValue([sampleCategory])
    vi.mocked(academyApi.listTags).mockResolvedValue(['trail'])
    vi.mocked(academyApi.listManageLessons).mockResolvedValue({
      scope: 'assigned_only',
      items: [sampleSummary],
      total: 1,
      page: 1,
      page_size: 20,
    })
    const err409 = new AxiosError('Conflict', '409', undefined, undefined, {
      status: 409,
      statusText: 'Conflict',
      headers: {},
      config: { headers: new AxiosHeaders() },
      data: { error: { code: 'CATEGORY_HAS_LESSONS', message: 'Category has lessons' } },
    })
    vi.mocked(academyApi.deleteCategory).mockRejectedValue(err409)

    const user = userEvent.setup()
    render(
      <MemoryRouter>
        <AcademyManageListView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Respiració trail')).toBeInTheDocument()
    await user.click(screen.getByRole('tab', { name: /Categories/i }))
    expect(await screen.findByText('Tècnica')).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /Esborrar/i }))
    expect(await screen.findByText(/té lliçons assignades/i)).toBeInTheDocument()
  })

  it('AcademyLessonEditorView validates required category (Q2-C)', async () => {
    vi.mocked(academyApi.listCategories).mockResolvedValue([sampleCategory])
    const user = userEvent.setup()
    render(
      <MemoryRouter initialEntries={['/academy/manage/new']}>
        <Routes>
          <Route path="/academy/manage/new" element={<AcademyLessonEditorView />} />
        </Routes>
      </MemoryRouter>,
    )

    await user.type(await screen.findByLabelText(/Títol de la lliçó/i), 'Nova lliçó')
    await user.click(screen.getByRole('button', { name: /^Desar$/i }))
    expect(await screen.findByText(/La categoria és obligatòria/i)).toBeInTheDocument()
    expect(academyApi.createLesson).not.toHaveBeenCalled()
  })

  it('AcademyLessonProgressView shows KPIs and hides coach filter for standard coach (Q1-A)', async () => {
    vi.mocked(academyApi.getLessonProgress).mockResolvedValue({
      lesson: {
        id: LESSON_ID,
        titol: 'Respiració trail',
        categoria_nom: 'Tècnica',
        publicada: true,
        checklist_total: 1,
      },
      scope: 'assigned_only',
      kpis: { active_athletes_count: 1, viewed_count: 1, completed_count: 1, pending_count: 0 },
      items: [
        {
          athlete_id: 'a1',
          nom: 'Anna',
          cognoms: 'Ribas',
          email: 'anna@club.cat',
          coach_id: 'u-coach',
          coach_nom: 'Marc Soler',
          estat: 'completada',
          first_viewed_at: '2026-12-23T10:00:00Z',
          last_viewed_at: '2026-12-23T10:00:00Z',
          completed_at: '2026-12-23T11:00:00Z',
          checklist_completed_count: 1,
          checklist_total_count: 1,
        },
      ],
      total: 1,
      page: 1,
      page_size: 20,
    })

    render(
      <MemoryRouter initialEntries={[`/academy/manage/${LESSON_ID}/progress`]}>
        <Routes>
          <Route
            path="/academy/manage/:lessonId/progress"
            element={<AcademyLessonProgressView />}
          />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText(/Anna Ribas/)).toBeInTheDocument()
    expect(academyApi.listFilterCoaches).not.toHaveBeenCalled()
  })

  it('AcademyCatalogView renders published lessons and summary', async () => {
    vi.mocked(academyApi.listCategories).mockResolvedValue([sampleCategory])
    vi.mocked(academyApi.listTags).mockResolvedValue(['trail'])
    vi.mocked(academyApi.listAthleteCatalog).mockResolvedValue({
      summary: { total_published: 2, viewed_count: 1, completed_count: 1 },
      items: [
        {
          id: LESSON_ID,
          titol: 'Respiració trail',
          excerpt: 'Guia pràctica',
          categoria_id: CAT_ID,
          categoria_nom: 'Tècnica',
          portada_url: null,
          tags: ['trail'],
          videos_count: 1,
          documents_count: 0,
          checklist_total_count: 1,
          checklist_completed_count: 1,
          estat: 'completada',
          ordre: 0,
        },
      ],
      total: 1,
      page: 1,
      page_size: 10,
    })

    render(
      <MemoryRouter>
        <AcademyCatalogView />
      </MemoryRouter>,
    )

    expect(await screen.findByText('Respiració trail')).toBeInTheDocument()
    expect(screen.getByText(/1 \/ 2 \(50%\)/)).toBeInTheDocument()
  })

  it('AcademyLessonDetailView supports manual completion and independent checklist (Q4-A)', async () => {
    vi.mocked(academyApi.getAthleteLessonDetail).mockResolvedValue(sampleAthleteDetail)
    vi.mocked(academyApi.setAthleteChecklistItem).mockResolvedValue({
      item_id: ITEM_ID,
      completed: true,
      checklist_completed_count: 1,
      checklist_total_count: 1,
    })
    vi.mocked(academyApi.setAthleteLessonCompletion).mockResolvedValue({
      ...sampleAthleteDetail.progress,
      estat: 'completada',
      completed: true,
      completed_at: '2026-12-23T12:00:00Z',
      checklist_completed_count: 1,
    })

    const user = userEvent.setup()
    render(
      <MemoryRouter initialEntries={[`/academy/lessons/${LESSON_ID}`]}>
        <Routes>
          <Route path="/academy/lessons/:lessonId" element={<AcademyLessonDetailView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText('Respiració trail')).toBeInTheDocument()
    await user.click(screen.getByRole('checkbox', { name: /Practicar 10 min/i }))
    await waitFor(() =>
      expect(academyApi.setAthleteChecklistItem).toHaveBeenCalledWith(LESSON_ID, ITEM_ID, true),
    )
    // El checklist no autocompleta la lliçó (Q4-A)
    expect(screen.getByRole('button', { name: /Marcar com a completada/i })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /Marcar com a completada/i }))
    await waitFor(() =>
      expect(academyApi.setAthleteLessonCompletion).toHaveBeenCalledWith(LESSON_ID, true),
    )
    expect(await screen.findByText(/Has completat aquesta lliçó/i)).toBeInTheDocument()
  })

  it('AcademyLessonDetailView shows 404 state for unpublished/missing lesson', async () => {
    const err404 = new AxiosError('Not Found', '404', undefined, undefined, {
      status: 404,
      statusText: 'Not Found',
      headers: {},
      config: { headers: new AxiosHeaders() },
      data: { error: { code: 'NOT_FOUND', message: 'Not found' } },
    })
    vi.mocked(academyApi.getAthleteLessonDetail).mockRejectedValue(err404)

    render(
      <MemoryRouter initialEntries={[`/academy/lessons/${LESSON_ID}`]}>
        <Routes>
          <Route path="/academy/lessons/:lessonId" element={<AcademyLessonDetailView />} />
        </Routes>
      </MemoryRouter>,
    )

    expect(await screen.findByText(/Lliçó no disponible/i)).toBeInTheDocument()
  })
})
