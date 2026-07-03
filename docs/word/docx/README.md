# .docx (Office Open XML / WordprocessingML)

`.docx` ファイルの仕組みを、**説明しやすい単位** で分割してまとめたリファレンスです。

大きく次の 3 つに分かれます。

## 1. docx 自体の仕様 — [`format/`](./format/)

「docx というファイルはそもそも何者か」を扱います。ZIP コンテナ、パッケージ規約 (OPC)、
パーツ同士の関係 (Relationships)、単位系など、**中身の XML を読む前に知っておくべき土台** です。

| ファイル | 内容 |
|---|---|
| [`01-ooxml-overview.md`](./format/01-ooxml-overview.md) | OOXML とは何か / 標準規格 (ECMA-376, ISO/IEC 29500) / Transitional と Strict |
| [`02-opc-package-structure.md`](./format/02-opc-package-structure.md) | ZIP の中身 / `[Content_Types].xml` / 主要パーツ一覧 / `docProps` |
| [`03-relationships.md`](./format/03-relationships.md) | `_rels` とリレーションシップモデル / r:id による参照の仕組み |
| [`04-units-and-measurements.md`](./format/04-units-and-measurements.md) | twip / half-point / EMU / パーセント表現などの単位系 |

## 2. docx XML 構造の仕様 — [`xml-structure/`](./xml-structure/)

メインパート `word/document.xml` を中心とした **WordprocessingML** の要素構造を扱います。
段落・ラン・テキストの階層から、表・箇条書き・スタイル・画像・ページ設定まで。

| ファイル | 内容 |
|---|---|
| [`01-wordprocessingml-overview.md`](./xml-structure/01-wordprocessingml-overview.md) | `w:document` → `w:body` の全体像 / 名前空間 / ブロック要素とインライン要素 |
| [`02-paragraphs-runs-text.md`](./xml-structure/02-paragraphs-runs-text.md) | `w:p` / `w:r` / `w:t` の階層 / 空白保持 / 改行・タブ |
| [`03-run-and-paragraph-formatting.md`](./xml-structure/03-run-and-paragraph-formatting.md) | `w:rPr` / `w:pPr` の書式プロパティ一覧（太字・色・サイズ・配置など） |
| [`04-tables.md`](./xml-structure/04-tables.md) | `w:tbl` / `w:tr` / `w:tc` / 結合セル (gridSpan, vMerge) |
| [`05-numbering-and-lists.md`](./xml-structure/05-numbering-and-lists.md) | `numbering.xml` / `w:numPr` / abstractNum と num の関係 |
| [`06-styles.md`](./xml-structure/06-styles.md) | `styles.xml` / スタイルの継承 / docDefaults |
| [`07-images-and-drawingml.md`](./xml-structure/07-images-and-drawingml.md) | `w:drawing` / DrawingML / メディアの埋め込みと参照 |
| [`08-sections-and-page-layout.md`](./xml-structure/08-sections-and-page-layout.md) | `w:sectPr` / ページサイズ・余白・向き / ヘッダー・フッター |

## 3. Go での扱い方 — [`go/`](./go/)

Go で docx を読み書きする際のライブラリ選定と実装方針。

| ファイル | 内容 |
|---|---|
| [`README.md`](./go/README.md) | ライブラリ選定の要点まとめ |
| [`01-standard-library-approach.md`](./go/01-standard-library-approach.md) | 標準ライブラリ (`archive/zip` + `encoding/xml`) だけで扱う方式（本実装の方式） |
| [`02-library-comparison.md`](./go/02-library-comparison.md) | 主要ライブラリの比較表 |
| [`03-library-catalog.md`](./go/03-library-catalog.md) | 各ライブラリの個別解説 |

---

## クイックリファレンス: 最小の docx

`.docx` を理解する最短経路は「拡張子を `.zip` にして展開してみる」ことです。
最小構成の docx は次のようなファイル群からなります。

```
sample.docx  (これは ZIP アーカイブ)
│
├── [Content_Types].xml        ← 各パーツの MIME タイプ定義（必須・ルート直下）
├── _rels/
│   └── .rels                  ← パッケージ起点のリレーションシップ
├── docProps/
│   ├── core.xml               ← タイトル・作成者などのメタデータ
│   └── app.xml                ← アプリ情報・ページ数など
└── word/
    ├── document.xml           ← ★本文（メインパート）
    ├── styles.xml             ← スタイル定義
    ├── numbering.xml          ← 箇条書き・番号定義
    ├── settings.xml           ← 文書設定
    ├── fontTable.xml          ← 使用フォント
    ├── theme/theme1.xml       ← テーマ
    ├── media/                 ← 埋め込み画像など
    └── _rels/
        └── document.xml.rels  ← document.xml からの参照定義
```

本文だけを最小限で表すと `word/document.xml` はこうなります。

```xml
<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>
    <w:p>
      <w:r>
        <w:t>Hello, World!</w:t>
      </w:r>
    </w:p>
    <w:sectPr>
      <w:pgSz w:w="11906" w:h="16838"/>
      <w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440"/>
    </w:sectPr>
  </w:body>
</w:document>
```

- `w:document` → `w:body` が文書のルート
- `w:p` = paragraph（段落）
- `w:r` = run（同じ書式のテキストのまとまり）
- `w:t` = text（実際の文字列）
- `w:sectPr` = section properties（ページサイズ・余白など、`body` の末尾に置く）

この階層の詳細は [`xml-structure/02-paragraphs-runs-text.md`](./xml-structure/02-paragraphs-runs-text.md) を参照。
