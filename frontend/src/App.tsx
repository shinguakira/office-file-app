import { useState, useCallback, useRef, useEffect } from 'react'
import './App.css'

type Status = 'idle' | 'loading' | 'done' | 'error'

interface SampleMeta {
  name: string
  label: string
  icon: string
}

const ICON_CHART = (
  <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
    <line x1="18" y1="20" x2="18" y2="10"/><line x1="12" y1="20" x2="12" y2="4"/>
    <line x1="6" y1="20" x2="6" y2="14"/><line x1="2" y1="20" x2="22" y2="20"/>
  </svg>
)
const ICON_USERS = (
  <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
    <path d="M17 21v-2a4 4 0 0 0-4-4H5a4 4 0 0 0-4 4v2"/>
    <circle cx="9" cy="7" r="4"/>
    <path d="M23 21v-2a4 4 0 0 0-3-3.87"/>
    <path d="M16 3.13a4 4 0 0 1 0 7.75"/>
  </svg>
)
const ICON_PERSON = (
  <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
    <path d="M20 21v-2a4 4 0 0 0-4-4H8a4 4 0 0 0-4 4v2"/>
    <circle cx="12" cy="7" r="4"/>
  </svg>
)

function sampleIcon(icon: string) {
  if (icon === 'chart') return ICON_CHART
  if (icon === 'users') return ICON_USERS
  return ICON_PERSON
}

export default function App() {
  const [status, setStatus] = useState<Status>('idle')
  const [html, setHtml] = useState('')
  const [errorMsg, setErrorMsg] = useState('')
  const [fileName, setFileName] = useState('')
  const [dragging, setDragging] = useState(false)
  const [samples, setSamples] = useState<SampleMeta[]>([])
  const [activeSample, setActiveSample] = useState<string | null>(null)
  const inputRef = useRef<HTMLInputElement>(null)

  useEffect(() => {
    fetch('/api/samples')
      .then(r => r.json())
      .then((list: SampleMeta[]) => {
        setSamples(list)
        if (list.length > 0) loadSample(list[0])
      })
      .catch(() => {/* backend not ready yet, ignore */})
  }, [])

  const loadSample = useCallback(async (sample: SampleMeta) => {
    setActiveSample(sample.name)
    setFileName(sample.label)
    setStatus('loading')
    setHtml('')
    setErrorMsg('')
    try {
      const res = await fetch(`/api/samples/${sample.name}`)
      const data = await res.json()
      if (!res.ok) throw new Error(data.error ?? 'Failed to load sample')
      setHtml(data.html)
      setStatus('done')
    } catch (e) {
      setErrorMsg(e instanceof Error ? e.message : String(e))
      setStatus('error')
    }
  }, [])

  const convert = useCallback(async (file: File) => {
    if (!file.name.endsWith('.docx')) {
      setErrorMsg('Only .docx files are supported.')
      setStatus('error')
      return
    }
    setActiveSample(null)
    setFileName(file.name)
    setStatus('loading')
    setHtml('')
    setErrorMsg('')
    const form = new FormData()
    form.append('file', file)
    try {
      const res = await fetch('/api/convert', { method: 'POST', body: form })
      const data = await res.json()
      if (!res.ok) throw new Error(data.error ?? 'Conversion failed')
      setHtml(data.html)
      setStatus('done')
    } catch (e) {
      setErrorMsg(e instanceof Error ? e.message : String(e))
      setStatus('error')
    }
  }, [])

  const onFileChange = (e: React.ChangeEvent<HTMLInputElement>) => {
    const file = e.target.files?.[0]
    if (file) convert(file)
    e.target.value = ''
  }

  const onDrop = (e: React.DragEvent) => {
    e.preventDefault()
    setDragging(false)
    const file = e.dataTransfer.files[0]
    if (file) convert(file)
  }

  return (
    <div className="layout">
      <aside className="sidebar">
        <div className="logo">
          <svg width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
            <polyline points="14 2 14 8 20 8"/>
          </svg>
          <span>DocPreview</span>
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
            <p>Drop a <strong>.docx</strong> here</p>
            <p className="sub">or click to browse</p>
            <input ref={inputRef} type="file" accept=".docx" style={{ display: 'none' }} onChange={onFileChange}/>
          </div>
        </div>

        {fileName && activeSample === null && (
          <div className="file-info">
            <svg width="14" height="14" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
              <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
              <polyline points="14 2 14 8 20 8"/>
            </svg>
            <span>{fileName}</span>
          </div>
        )}
      </aside>

      <main className="preview-area">
        {status === 'idle' && (
          <div className="empty-state">
            <svg width="56" height="56" viewBox="0 0 24 24" fill="none" stroke="#cbd5e1" strokeWidth="1">
              <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
              <polyline points="14 2 14 8 20 8"/>
              <line x1="16" y1="13" x2="8" y2="13"/>
              <line x1="16" y1="17" x2="8" y2="17"/>
            </svg>
            <p>Select a sample or upload a Word document</p>
          </div>
        )}

        {status === 'loading' && (
          <div className="empty-state">
            <div className="spinner" />
            <p>Converting document…</p>
          </div>
        )}

        {status === 'error' && (
          <div className="empty-state error">
            <svg width="44" height="44" viewBox="0 0 24 24" fill="none" stroke="#ef4444" strokeWidth="1.5">
              <circle cx="12" cy="12" r="10"/>
              <line x1="12" y1="8" x2="12" y2="12"/>
              <line x1="12" y1="16" x2="12.01" y2="16"/>
            </svg>
            <p>{errorMsg}</p>
          </div>
        )}

        {status === 'done' && (
          <div className="doc-page">
            <div className="doc-content" dangerouslySetInnerHTML={{ __html: html }} />
          </div>
        )}
      </main>
    </div>
  )
}
