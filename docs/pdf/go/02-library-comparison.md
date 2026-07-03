# 02. Go PDF ライブラリ比較

> ⚠️ ライセンス・メンテ状況・機能は変化します。採用前に各リポジトリの `LICENSE` と
> 最新リリース・コミット履歴を**一次情報で確認**してください。以下は選定の出発点です。

## 比較表

| ライブラリ | 読み/抽出 | 加工 | 生成 | 描画(画像化) | ライセンス（要確認） | 依存 |
|---|:---:|:---:|:---:|:---:|---|---|
| **pdfcpu/pdfcpu** | ○ | ◎ | △ | ✕ | Apache-2.0 | 純 Go |
| **ledongthuc/pdf** | ○(テキスト) | ✕ | ✕ | ✕ | BSD-3 系 | 純 Go |
| **dslipak/pdf** | ○(テキスト・改良) | ✕ | ✕ | ✕ | 要確認 | 純 Go |
| **rsc.io/pdf** | △(最小) | ✕ | ✕ | ✕ | BSD | 純 Go |
| **unidoc/unipdf** | ◎ | ◎ | ◎ | ✕ | **AGPL / 商用** | 純 Go |
| **gen2brain/go-fitz** | ○ | △ | ✕ | ◎ | **AGPL/商用 (MuPDF)** | cgo (MuPDF) |
| **go-pdf/fpdf** | ✕ | ✕ | ◎ | — | MIT | 純 Go |
| **signintech/gopdf** | ✕ | ✕ | ○ | — | MIT | 純 Go |
| **johnfercher/maroto** | ✕ | ✕ | ◎(高レベル) | — | MIT | fpdf 系 |
| Poppler `pdftoppm`/`pdftotext`（外部） | ○ | ○ | ✕ | ◎ | GPL(ツール) | 外部バイナリ |

◎=得意 / ○=対応 / △=限定的 / ✕=非対応

## 用途別の選び方

### A. 見た目のプレビュー（このリポジトリの文脈）

→ **ライブラリ不要**。ブラウザのネイティブ PDF ビューア（`<iframe src="...">` / `<embed>`）に
バイトを渡すのが最も確実。凝るなら **PDF.js** を使い自前 UI で描画。
サーバ側は「ファイルを配信するだけ」で済む。

### B. ページを画像化（サムネイル・カルーセル）

→ **`gen2brain/go-fitz`**（MuPDF バインディング）。ページを `image.Image` に描画できる。
ただし **cgo + MuPDF が必要**で、MuPDF は **AGPL/商用**。
純 Go にこだわる・ライセンスを避けるなら、**Poppler の `pdftoppm` を `os/exec` で呼ぶ**方式も定番。

### C. テキスト抽出（検索・要約・インデックス）

→ 軽量なら **`ledongthuc/pdf`** か、その改良版 **`dslipak/pdf`**。
高機能・堅牢さ重視なら **`pdfcpu`** や **`unipdf`**（ライセンス注意）。
抽出品質は PDF 側の `ToUnicode` 有無に大きく依存する点は共通の限界
（[../structure/02](../structure/02-text-and-extraction.md)）。

### D. 加工（結合・分割・最適化・スタンプ・暗号化・フォーム）

→ **`pdfcpu/pdfcpu`** が第一候補。**純 Go・Apache-2.0** でライセンスが緩く、
CLI とライブラリ両方を提供。商用 SaaS でも使いやすい。
さらに高度（精密なフォーム・墨消し・PDF/A 変換等）が要るなら **`unipdf`**（AGPL/商用）。

### E. PDF をゼロから生成

→ 低レベルに描くなら **`go-pdf/fpdf`**（`jung-kurt/gofpdf` の後継）や **`signintech/gopdf`**。
帳票を宣言的に組むなら高レベルの **`johnfercher/maroto`**。いずれも MIT 系で生成専用。

## ライセンスの実務的まとめ

| 区分 | ライブラリ | 商用 SaaS で安全か |
|---|---|---|
| Apache/MIT/BSD | pdfcpu / fpdf / gopdf / maroto / ledongthuc / rsc.io/pdf | ✅ 一般に問題なし（要 LICENSE 確認） |
| **AGPL/商用** | **unipdf** | ⚠️ SaaS もソース開示義務。商用ライセンス検討 |
| **AGPL/商用 (C 依存)** | **go-fitz (MuPDF)** | ⚠️ MuPDF が AGPL/商用。cgo 前提 |
| 外部 GPL ツール | Poppler / Ghostscript | 🔍 バイナリを exec する分には利用形態次第。配布時に注意 |

> 最重要: **「加工なら pdfcpu（Apache, 純 Go）」「描画なら go-fitz か Poppler（ライセンス注意）」**
> をまず押さえる。unipdf は高機能だが AGPL/商用なので用途とライセンスを必ず突き合わせる。

## docx ライブラリとの対応（参考）

| 用途 | docx 側 | PDF 側 |
|---|---|---|
| フル操作・高機能 | `unidoc/unioffice`（AGPL/商用） | `unidoc/unipdf`（AGPL/商用） |
| 軽量・特定用途 | 標準ライブラリ自作 | `pdfcpu`(加工) / `ledongthuc`(抽出) |
| 生成 | `fumiama/go-docx` 等 | `go-pdf/fpdf` / `maroto` |

同じ UniDoc 社が docx(unioffice) と pdf(unipdf) を出しており、ライセンス体系も同様（AGPL/商用）。

## 次に読むべきもの

- 各ライブラリの個別解説 → [`03-library-catalog.md`](./03-library-catalog.md)
