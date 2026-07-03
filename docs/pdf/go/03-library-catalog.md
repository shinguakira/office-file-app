# 03. Go PDF ライブラリ カタログ

各ライブラリの個別メモ。**ライセンス・API・メンテ状況は執筆時点の理解**なので、
採用前に必ずリポジトリの一次情報を確認してください。

---

## pdfcpu/pdfcpu

- リポジトリ: `github.com/pdfcpu/pdfcpu`
- ライセンス: **Apache-2.0**（緩い・商用可）
- 形態: 純 Go・**CLI + ライブラリ**両対応

### 特徴

- **加工系の定番**。結合・分割・抽出（テキスト/画像/フォント/メタデータ）・最適化・
  暗号化/復号・スタンプ/ウォーターマーク・フォーム記入・PDF/A 検証など幅広い
- xref ストリーム・オブジェクトストリーム・各種フィルタに対応（現代の PDF を扱える）
- **描画（ラスタライズ）は非対応**（画像化はしない）

### 向き / 不向き

- ✅ サーバサイドで PDF を機械処理（結合・分割・情報抽出・最適化）。Apache でライセンス安心
- ✕ ページを画像にしたい（→ go-fitz / Poppler）

### イメージ

```go
// メタデータ・ページ数の取得
ctx, _ := api.ReadContextFile("in.pdf")
pageCount := ctx.PageCount
// 分割・結合・スタンプなどは api パッケージの関数で
api.MergeCreateFile([]string{"a.pdf", "b.pdf"}, "out.pdf", false, nil)
```

---

## ledongthuc/pdf

- リポジトリ: `github.com/ledongthuc/pdf`
- ライセンス: BSD-3 系（要確認）
- 形態: 純 Go・軽量

### 特徴

- **テキスト抽出に特化**した軽量ライブラリ。依存が少なく導入が容易
- ページ単位・行単位の簡易抽出 API

### 向き / 不向き

- ✅ 「本文テキストをざっくり取りたい」検索・インデックス用途
- ⚠️ 複雑なレイアウト・CID フォント・`ToUnicode` 欠落 PDF では抽出品質が落ちる
- ✕ 加工・生成・描画

### イメージ

```go
f, r, _ := pdf.Open("in.pdf")
defer f.Close()
var buf bytes.Buffer
b, _ := r.GetPlainText()
buf.ReadFrom(b)
text := buf.String()
```

---

## dslipak/pdf

- リポジトリ: `github.com/dslipak/pdf`
- ライセンス: 要確認
- 形態: `ledongthuc/pdf` のフォーク

### 特徴

- ledongthuc 版のテキスト抽出を**改良**したフォーク（レイアウト・スタイル対応の改善）
- API は概ね互換

### 向き / 不向き

- ✅ ledongthuc で抽出品質に不満があるときの乗り換え先
- ✕ 加工・生成・描画

---

## rsc.io/pdf

- リポジトリ: `rsc.io/pdf`（Russ Cox）
- ライセンス: BSD
- 形態: 純 Go・最小限

### 特徴

- **最小限のリーダー**。オブジェクトモデルへの低レベルアクセスと基本的なテキスト抽出
- 学習・小さなツール向け。フル機能は期待しない

---

## unidoc/unipdf

- リポジトリ: `github.com/unidoc/unipdf`
- ライセンス: **AGPL-3.0 または商用**（最重要チェックポイント）
- 形態: 純 Go・高機能

### 特徴

- Go 製 PDF ライブラリの中で**最も高機能**。抽出・生成・加工・フォーム・**墨消し(redaction)**・
  デジタル署名・最適化・PDF/A まで包括
- docx の `unioffice` と同じ UniDoc 社製で、ライセンス体系も同様

### 向き / 不向き

- ✅ 業務レベルの高度な PDF 処理を一括で
- ⚠️ **AGPL**。プロプライエタリ SaaS では商用ライセンスが必要になり得る。要ライセンス確認
- ✕ ページのラスタライズ（画像化）自体は範囲外

---

## gen2brain/go-fitz

- リポジトリ: `github.com/gen2brain/go-fitz`
- ライセンス: ライブラリの LICENSE と、背後の **MuPDF が AGPL/商用**である点の両方を確認
- 形態: **cgo**（MuPDF バインディング）

### 特徴

- **ページを画像 (`image.Image`) に描画できる**数少ない選択肢。サムネイル生成・プレビュー画像化に最適
- MuPDF の完成された描画エンジンを利用するので品質・互換性が高い
- テキスト抽出も可能

### 向き / 不向き

- ✅ PDF ページをラスタライズしたい（プレビュー画像・サムネイル）
- ⚠️ **cgo + MuPDF ライブラリ**が必要（ビルド環境・クロスコンパイルに注意）。MuPDF は AGPL/商用
- 代替: 純 Go/ライセンス回避なら Poppler の `pdftoppm` を `os/exec`

### イメージ

```go
doc, _ := fitz.New("in.pdf")
defer doc.Close()
img, _ := doc.Image(0) // 0 ページ目を image.Image に
// → PNG 等にエンコードして配信
```

---

## 生成系: go-pdf/fpdf / signintech/gopdf / maroto

| ライブラリ | 特徴 |
|---|---|
| **`go-pdf/fpdf`** | `jung-kurt/gofpdf`（アーカイブ済）の後継フォーク。低レベルに座標指定で描く定番。MIT |
| **`signintech/gopdf`** | 日本語・TrueType 埋め込みに強い生成ライブラリ。MIT |
| **`johnfercher/maroto`** | 高レベル・宣言的に帳票を組む（Grid/Row/Col）。内部で fpdf 系を利用。MIT |

いずれも**生成専用**（既存 PDF の読み取りは対象外。既存ページの取り込みは `phpdave11/gofpdi` 等を併用）。

### イメージ（fpdf）

```go
pdf := gofpdf.New("P", "mm", "A4", "")
pdf.AddPage()
pdf.SetFont("Arial", "B", 16)
pdf.Cell(40, 10, "Hello, World!")
pdf.OutputFileAndClose("out.pdf")
```

---

## 外部エンジンを exec する選択肢

純 Go/ライセンスの制約や、最高品質の描画が要るときは、確立された C/C++ ツールを
`os/exec` で呼ぶのが堅実。

| ツール | 用途 | 備考 |
|---|---|---|
| **Poppler** (`pdftoppm`, `pdftotext`, `pdfinfo`) | 画像化・テキスト抽出・情報取得 | Linux で定番。GPL |
| **Ghostscript** (`gs`) | 変換・ラスタライズ・PDF/A 化 | 高機能。AGPL/商用 |
| **MuPDF** (`mutool`) | 変換・描画・抽出 | 高速。AGPL/商用 |
| **Tesseract** (`tesseract`) | OCR（スキャン PDF の文字化） | 画像化と併用 |

デプロイ環境にバイナリを用意する必要がある点（コンテナに同梱等）と、ライセンス（GPL/AGPL の
配布条件）に注意。

---

## このリポジトリでの想定（再掲）

PDF プレビューを実装するなら、docx と戦略を変えて **描画はブラウザ/PDF.js に委ね**、
Go 側は **ファイル配信 + メタデータ抽出（pdfcpu 等）** に留めるのが低コストで確実。
ページ画像が要るなら go-fitz(MuPDF) か Poppler を追加する。
判断の背景は [`01-why-not-stdlib.md`](./01-why-not-stdlib.md) と
[../structure/02-text-and-extraction.md](../structure/02-text-and-extraction.md) を参照。
