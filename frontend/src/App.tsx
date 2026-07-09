import { useState, useEffect } from 'react'
import './App.css'
import WordPage from './features/word/WordPage'
import PdfPage from './features/pdf/PdfPage'

type Tab = 'word' | 'pdf'

function tabFromHash(): Tab {
  return window.location.hash.replace(/^#\/?/, '') === 'pdf' ? 'pdf' : 'word'
}

export default function App() {
  const [tab, setTab] = useState<Tab>(tabFromHash())

  useEffect(() => {
    const onHash = () => setTab(tabFromHash())
    window.addEventListener('hashchange', onHash)
    return () => window.removeEventListener('hashchange', onHash)
  }, [])

  return (
    <div className="app-shell">
      <nav className="app-nav">
        <div className="app-brand">
          <svg width="22" height="22" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
            <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
            <polyline points="14 2 14 8 20 8"/>
          </svg>
          <span>Office Preview</span>
        </div>
        <div className="app-tabs">
          <a href="#/word" className={`app-tab ${tab === 'word' ? 'active' : ''}`}>
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
              <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
              <polyline points="14 2 14 8 20 8"/>
            </svg>
            Word
          </a>
          <a href="#/pdf" className={`app-tab ${tab === 'pdf' ? 'active' : ''}`}>
            <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2">
              <path d="M14 2H6a2 2 0 0 0-2 2v16a2 2 0 0 0 2 2h12a2 2 0 0 0 2-2V8z"/>
              <polyline points="14 2 14 8 20 8"/>
            </svg>
            PDF
          </a>
        </div>
      </nav>

      <div className="app-body">
        {tab === 'pdf' ? <PdfPage /> : <WordPage />}
      </div>
    </div>
  )
}
