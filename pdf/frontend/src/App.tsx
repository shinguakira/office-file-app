import { useState, useCallback, useRef, useEffect } from 'react'
import './App.css'

type Status = 'idle' | 'loading' | 'ready' | 'error'

interface PdfInfo {
  version: string
  pages: number
  title: string
  author: string
  subject: string
  creator: string
  producer: string
  created: string
  sizeBytes: number
}

interface SampleMeta {
  name: string
  label: string
  icon: string
  info: PdfInfo
}

const ICON_CHART = (
  <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
    <line x1="18" y1="20" x2="18" y2="10"/><line x1="12" y1="20" x2="12" y2="4"/>
    <line x1="6" y1="20" x2="6" y2="14"/><line x1="2" y1="20" x2="22" y2="20"/>
  </svg>
)
const ICON_DOC = (
  <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
    <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
    <polyline points="14 2 14 8 20 8"/><line x1="16" y1="13" x2="8" y2="13"/><line x1="16" y1="17" x2="8" y2="17"/>
  </svg>
)
const ICON_MAIL = (
  <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
    <path d="M4 4h16a2 2 0 0 1 2 2v12a2 2 0 0 1-2 2H4a2 2 0 0 1-2-2V6a2 2 0 0 1 2-2z"/>
    <polyline points="22,6 12,13 2,6"/>
  </svg>
)

function sampleIcon(icon: string) {
  if (icon === 'chart') return ICON_CHART
  if (icon === 'mail') return ICON_MAIL
  return ICON_DOC
}

function formatSize(bytes: number): string {
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`
}

export default function App() {
  const [status, setStatus] = useState<Status>('idle')
  const [samples, setSamples] = useState<SampleMeta[]>([])
  const [activeSample, setActiveSample] = useState<string | null>(null)
  const [pdfUrl, setPdfUrl] = useState('')
  const [info, setInfo] = useState<PdfInfo | null>(null)
  const [fileName, setFileName] = useState('')
  const [errorMsg, setErrorMsg] = useState('')
  const [dragging, setDragging] = useState(false)
  const inputRef = useRef<HTMLInputElement>(null)
  const objectUrlRef = useRef<string | null>(null)

  // Revoke any previously created object URL to avoid leaks.
  const setObjectUrl = useCallback((url: string | null) => {
    if (objectUrlRef.current) URL.revokeObjectURL(objectUrlRef.current)
    objectUrlRef.current = url
  }, [])

  useEffect(() => {
    fetch('/api/samples')
      .then(r => r.json())
      .then((list: SampleMeta[]) => {
        setSamples(list)
        if (list.length > 0) loadSample(list[0])
      })
      .catch(() => {/* backend not ready yet */})
    return () => setObjectUrl(null)
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [])

  const loadSample = useCallback((sample: SampleMeta) => {
    setObjectUrl(null)
    setActiveSample(sample.name)
    setFileName(sample.label)
    setInfo(sample.info)
    setErrorMsg('')
    setPdfUrl(`/api/samples/${sample.name}#toolbar=1&view=FitH`)
    setStatus('ready')
  }, [setObjectUrl])

  const openUpload = useCallback(async (file: File) => {
    if (!file.name.toLowerCase().endsWith('.pdf')) {
      setErrorMsg('Only .pdf files are supported.')
      setStatus('error')
      return
    }
    setActiveSample(null)
    setFileName(file.name)
    setErrorMsg('')

    // Render immediately from a local object URL — no round trip needed.
    const url = URL.createObjectURL(file)
    setObjectUrl(url)
    setPdfUrl(`${url}#toolbar=1&view=FitH`)
    setInfo(null)
    setStatus('ready')

    // Fetch best-effort metadata from the backend in the background.
    const form = new FormData()
    form.append('file', file)
    try {
      const res = await fetch('/api/info', { method: 'POST', body: form })
      const data = await res.json()
      if (res.ok) setInfo(data as PdfInfo)
    } catch {/* metadata is optional; preview already works */}
  }, [setObjectUrl])

  const onFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (file) openUpload(file)
    e.target.value = ''
  }

  const onDrop = (e: React.DragEvent) => {
    e.preventDefault()
    setDragging(false)
    const file = e.dataTransfer.files[0]
    if (file) openUpload(file)
  }

  const metaRows: [string, string][] = info
    ? [
        ['Title', info.title || '—'],
        ['Author', info.author || '—'],
        ['Pages', info.pages ? String(info.pages) : '—'],
        ['PDF version', info.version || '—'],
        ['Size', formatSize(info.sizeBytes)],
        ['Created', info.created || '—'],
      ]
    : []

  return (
    <div className="layout">
      <aside className="sidebar">
        <div className="logo">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
            <polyline points="14 2 14 8 20 8"/>
            <text x="7" y="19" fontSize="7" fill="currentColor" stroke="none" fontWeight="700">PDF</text>
          </svg>
          <span>PDF&nbsp;Preview</span>
        </div>

        {samples.length > 0 && (
          <div className="section">
            <p className="section-label">Sample Documents</p>
            {samples.map(s => (
              <button
                key={s.name}
                className={`sample-btn ${activeSample === s.name ? 'active' : ''}`}
                onClick={() => loadSample(s)}
              >
                {sampleIcon(s.icon)}
                <span>{s.label}</span>
              </button>
            ))}
          </div>
        )}

        <div className="section">
          <p className="section-label">Upload</p>
          <div
            className={`drop-zone ${dragging ? 'dragging' : ''}`}
            onClick={() => inputRef.current?.click()}
            onDragOver={(e) => { e.preventDefault(); setDragging(true) }}
            onDragLeave={() => setDragging(false)}
            onDrop={onDrop}
          >
            <svg width="28" height="28" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="1.5">
              <path d="M21 15v4a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2v-4"/>
              <polyline points="17 8 12 3 7 8"/>
              <line x1="12" y1="3" x2="12" y2="15"/>
            </svg>
            <p>Drop a <strong>.pdf</strong> here</p>
            <p className="sub">or click to browse</p>
            <input ref={inputRef} type="file" accept=".pdf,application/pdf" style={{ display: 'none' }} onChange={onFileChange}/>
          </div>
          <p className="hint">Rendering uses your browser's native PDF viewer. Metadata is extracted server-side (best-effort).</p>
        </div>
      </aside>

      <main className="preview-area">
        {status === 'idle' && (
          <div className="empty-state">
            <div className="spinner" />
            <p>Loading…</p>
          </div>
        )}

        {status === 'error' && (
          <div className="empty-state error">
            <svg width="44" height="44" viewBox="0 0 24 24" fill="none" stroke="#ef4444" strokeWidth="1.5">
              <circle cx="12" cy="12" r="10"/><line x1="12" y1="8" x2="12" y2="12"/><line x1="12" y1="16" x2="12.01" y2="16"/>
            </svg>
            <p>{errorMsg}</p>
          </div>
        )}

        {status === 'ready' && (
          <>
            <div className="info-bar">
              <div className="info-title">
                <svg width="18" height="18" viewBox="0 0 24 24" fill="none" stroke="#b91c1c" strokeWidth="2">
                  <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
                  <polyline points="14 2 14 8 20 8"/>
                </svg>
                <span>{fileName}</span>
              </div>
              <div className="meta-grid">
                {metaRows.length > 0 ? (
                  metaRows.map(([k, v]) => (
                    <div className="meta-cell" key={k}>
                      <span className="meta-key">{k}</span>
                      <span className="meta-val" title={v}>{v}</span>
                    </div>
                  ))
                ) : (
                  <span className="meta-pending">Extracting metadata…</span>
                )}
              </div>
            </div>
            <div className="pdf-stage">
              <iframe className="pdf-frame" src={pdfUrl} title="PDF preview" />
            </div>
          </>
        )}
      </main>
    </div>
  )
}
