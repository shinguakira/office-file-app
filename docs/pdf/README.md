# PDF (Portable Document Format)

`.pdf` ファイルの仕組みを、**説明しやすい単位** で分割してまとめたリファレンスです。
`docs/word/docx/` と同じ構成（format / structure / go の 3 系統）で並べています。

> ⚠️ **PDF は OOXML (docx/xlsx/pptx) とは全く別系統です。** ZIP でも XML でもありません。
> Adobe が策定した独自のオブジェクトモデル + 相互参照テーブルという構造で、現在は国際標準
> **ISO 32000** になっています。Word で得た「ZIP を開いて XML を読む」知識は **通用しません**。

## 1. PDF 自体の仕様 — [`format/`](./format/)

「PDF というファイルはそもそも何者か」。バイト列としての 4 部構成、オブジェクトモデル、
相互参照テーブル (xref)、文書のオブジェクト階層など、**中身の描画命令を読む前の土台**。

| ファイル | 内容 |
|---|---|
| [`01-pdf-overview.md`](./format/01-pdf-overview.md) | PDF とは / ISO 32000 / 歴史 / OOXML との根本的な違い / PDF/A・PDF/X 等の派生 |
| [`02-file-structure.md`](./format/02-file-structure.md) | 4 部構成（header / body / xref / trailer）/ `%PDF` / `%%EOF` / 最小の PDF |
| [`03-objects.md`](./format/03-objects.md) | 8 つの基本オブジェクト型 / 間接オブジェクト / 参照 `N G R` / ストリームと圧縮フィルタ |
| [`04-xref-and-trailer.md`](./format/04-xref-and-trailer.md) | 相互参照テーブル / trailer / `startxref` / 増分更新 / xref ストリーム・オブジェクトストリーム |
| [`05-document-structure.md`](./format/05-document-structure.md) | Catalog → Page Tree → Page / Resources / MediaBox |

## 2. PDF 内容・描画の仕様 — [`structure/`](./structure/)

ページの中身（コンテンツストリーム）がどう記述されるか。テキスト・フォント・グラフィックス・
注釈。**「なぜ PDF のテキスト抽出は難しいのか」** の答えがここにあります。

| ファイル | 内容 |
|---|---|
| [`01-content-streams.md`](./structure/01-content-streams.md) | コンテンツストリーム / 演算子（後置記法）/ グラフィックス状態 / `q` `Q` |
| [`02-text-and-extraction.md`](./structure/02-text-and-extraction.md) | `BT`/`ET` / `Tf` `Td` `Tj` `TJ` / 座標系 / テキスト抽出が難しい理由・読み順問題 |
| [`03-fonts-and-encoding.md`](./structure/03-fonts-and-encoding.md) | フォント種別 / エンコーディング / CID フォント / `ToUnicode` / 文字化けの原因 |
| [`04-graphics-and-images.md`](./structure/04-graphics-and-images.md) | パス / 色空間 / XObject（画像・フォーム）/ インライン画像 |
| [`05-annotations-and-forms.md`](./structure/05-annotations-and-forms.md) | 注釈 / リンク・ハイパーリンク / AcroForm / XFA |

## 3. Go での扱い方 — [`go/`](./go/)

Go で PDF を読み書き・描画する際のライブラリ選定。**docx と違い標準ライブラリだけでは扱えない**
理由から説明します。

| ファイル | 内容 |
|---|---|
| [`README.md`](./go/README.md) | ライブラリ選定の要点まとめ |
| [`01-why-not-stdlib.md`](./go/01-why-not-stdlib.md) | なぜ docx の「標準ライブラリ方式」が PDF では通用しないか |
| [`02-library-comparison.md`](./go/02-library-comparison.md) | 主要ライブラリの比較表 |
| [`03-library-catalog.md`](./go/03-library-catalog.md) | pdfcpu / ledongthuc / unipdf / go-fitz(MuPDF) / fpdf などの個別解説 |

---

## クイックリファレンス: 最小の PDF

PDF は（圧縮しなければ）テキストエディタで中身が読める形式です。最小構成はこうなります。

```
%PDF-1.7                              ← ① ヘッダ（バージョン）
                                        ② ボディ: 番号付き「間接オブジェクト」群
1 0 obj                                 (obj番号 世代番号 obj … endobj)
  << /Type /Catalog /Pages 2 0 R >>     カタログ（文書のルート）
endobj
2 0 obj
  << /Type /Pages /Kids [3 0 R] /Count 1 >>   ページツリー
endobj
3 0 obj
  << /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792]
     /Contents 4 0 R /Resources << /Font << /F1 5 0 R >> >> >>
endobj
4 0 obj
  << /Length 44 >>
stream
BT /F1 24 Tf 72 700 Td (Hello, World!) Tj ET   ← ページの描画命令
endstream
endobj
5 0 obj
  << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >>
endobj
xref                                  ← ③ 相互参照テーブル（各objのバイト位置）
0 6
0000000000 65535 f 
0000000009 00000 n 
0000000058 00000 n 
0000000115 00000 n 
0000000241 00000 n 
0000000335 00000 n 
trailer                               ← ④ トレーラ
  << /Size 6 /Root 1 0 R >>
startxref
409                                     xref の開始バイト位置
%%EOF
```

### docx との対比（要点）

| 観点 | docx (OOXML) | PDF |
|---|---|---|
| コンテナ | ZIP | 独自バイナリ（テキスト+バイナリ混在） |
| 内容記述 | XML（意味構造: 見出し・段落・表） | オブジェクト + **描画命令**（座標へ文字を配置） |
| 志向 | **編集** 可能な論理構造 | **表示** 固定のレイアウト |
| 「3 番目の段落」 | `w:p` の並びで判る | 存在しない。座標から推測するしかない |
| テキスト取得 | `w:t` を拾うだけ | フォント・エンコーディング・配置の解決が必要 |
| Go で読む | 標準ライブラリで可能 | **専用ライブラリがほぼ必須**（[go/](./go/) 参照） |

この「表示固定・描画命令ベース」という性質が、PDF のあらゆる扱いにくさ（テキスト抽出の難しさ、
再編集の困難さ、Go 実装のハードルの高さ）の根本原因です。詳細は各ファイルへ。
