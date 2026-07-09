# office-file-app

Office ファイル（現状 **Word / PDF**）をブラウザでプレビューする PoC。
フロントは **React + Vite**、バックエンドは **Go**。1 つのアプリ内で Word ページと
PDF ページをナビゲーションで切り替えます。

- **Word (.docx)**: Go が OOXML を解析して HTML に変換し、フロントで描画
- **PDF (.pdf)**: ブラウザのネイティブビューアで描画し、Go は best-effort でメタデータ抽出

> なぜ Word は変換・PDF はネイティブ描画なのか、といった各フォーマットの内部仕様・設計判断は
> [`docs/`](./docs/) に詳細をまとめています。

## ディレクトリ構成

```
office-file-app/
├── backend/                     Go バックエンド (module office-preview) — :8080
│   ├── main.go                  HTTP ルーティング（/api/docx/*, /api/pdf/*）+ サンプル埋め込み
│   ├── go.mod
│   ├── converter/
│   │   └── docx.go              .docx (OOXML) → HTML 変換（標準ライブラリのみ）
│   ├── pdfinfo/
│   │   └── pdfinfo.go           .pdf メタデータ抽出（純 Go・best-effort）
│   └── samples/                 コンパイル時に go:embed で埋め込むサンプル
│       ├── docx/                report / minutes / resume .docx
│       ├── pdf/                 report / whitepaper / letter .pdf
│       └── gen/
│           └── main.go          PDF サンプル生成器（//go:build ignore・手動実行）
│
├── frontend/                    React + Vite — :5173
│   ├── vite.config.ts           dev プロキシ /api → :8080
│   ├── index.html
│   └── src/
│       ├── main.tsx
│       ├── App.tsx              シェル: トップナビ + ハッシュルーティング（#/word, #/pdf）
│       ├── App.css              シェル/ナビのスタイル
│       ├── word/                Word プレビューページ（機能フォルダ）
│       │   ├── WordPage.tsx      docx → HTML 表示・サンプル一覧・アップロード
│       │   └── word.css         .word-page スコープの CSS
│       └── pdf/                 PDF プレビューページ（機能フォルダ）
│           ├── PdfPage.tsx       ネイティブ PDF 表示 + メタデータバー・アップロード
│           └── pdf.css          .pdf-page スコープの CSS
│
├── docs/                        各フォーマットの内部仕様・Go ライブラリ解説
│   ├── word/docx/               .docx: format / xml-structure / go
│   ├── pdf/                     .pdf : format / structure / go
│   ├── excel/                   （スタブ）
│   └── powerpoint/              （スタブ）
│
├── package.json                 ルートの dev スクリプト（frontend へ委譲）
└── .claude/launch.json          プレビュー用のサーバ定義
```

### 設計上のポイント

- **機能フォルダ分割**: フロントは `src/word/` と `src/pdf/`、バックは `converter/`(docx) と
  `pdfinfo/`(pdf) に分割。CSS は `.word-page` / `.pdf-page` でスコープを分離。
- **API 名前空間**: Word は `/api/docx/*`、PDF は `/api/pdf/*`。
- **サンプルは拡張子別**: `backend/samples/docx/` と `backend/samples/pdf/`。`go:embed` で同梱。
- **依存ゼロ志向**: docx 変換も PDF メタデータ抽出も Go 標準ライブラリのみ（外部依存なし）。

## 起動方法

2 つのプロセスを起動します。

```sh
# 1) バックエンド (:8080)
cd backend
go run .

# 2) フロントエンド (:5173) — 別ターミナルで、リポジトリのルートから
npm run dev
```

ブラウザで <http://localhost:5173> を開くと Word ページが表示されます。
上部ナビの「PDF」タブ（= `#/pdf`）で PDF ページに切り替わります。

> 初回は `cd frontend && npm install` が必要です。

### PDF サンプルの再生成

サンプル PDF は生成器から作られます（正しい xref オフセット・非圧縮）。

```sh
cd backend
go run samples/gen/main.go   # → samples/pdf/*.pdf を再生成
```

## API

| メソッド | パス | 説明 |
|---|---|---|
| GET  | `/api/docx/samples` | Word サンプル一覧 |
| GET  | `/api/docx/samples/{name}` | サンプル docx を HTML に変換して返す |
| POST | `/api/docx/convert` | アップロードされた docx を HTML に変換 |
| GET  | `/api/pdf/samples` | PDF サンプル一覧（メタデータ付き） |
| GET  | `/api/pdf/samples/{name}` | サンプル PDF のバイト列（`application/pdf`） |
| POST | `/api/pdf/info` | アップロードされた PDF のメタデータを返す |

## 技術スタック

| 層 | 技術 |
|---|---|
| フロントエンド | React 18, Vite 5, TypeScript |
| バックエンド | Go 1.21（標準ライブラリのみ） |
| Word 変換 | `archive/zip` + `encoding/xml` による OOXML ストリーミングパース |
| PDF 表示 | ブラウザのネイティブ PDF ビューア（`<iframe>`） |
| PDF メタデータ | 純 Go の best-effort 抽出（`pdfinfo`） |
