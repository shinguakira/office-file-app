# 01. OOXML とは何か — docx の正体

## 一言でいうと

`.docx` は **Office Open XML (OOXML)** という仕様で定義された、
**ZIP アーカイブの中に複数の XML ファイルを詰めたもの** です。

```
.docx = ZIP コンテナ + XML パート群 + メディア（画像など）
```

拡張子を `.zip` に変えれば、どんな解凍ソフトでも中身を展開できます。これは仕様上の建前ではなく、
実際に PowerShell の `System.IO.Compression.ZipFile` や Go の `archive/zip` でそのまま開けます。

## 名称の整理（よく混同される）

| 用語 | 意味 |
|---|---|
| **OOXML** / **Office Open XML** | Word/Excel/PowerPoint 2007 以降の XML ベース形式の総称 |
| **WordprocessingML** | OOXML のうち **Word 文書本文** を記述する XML 語彙（`w:` 名前空間）。docx の主役 |
| SpreadsheetML | Excel 用の XML 語彙（xlsx） |
| PresentationML | PowerPoint 用の XML 語彙（pptx） |
| **OPC** (Open Packaging Conventions) | 「ZIP + パーツ + リレーションシップ」というパッケージング規約。3 形式共通の土台 |
| **DrawingML** | 図形・画像・グラフを記述する共通 XML 語彙（`a:` 名前空間） |

> ⚠️ 紛らわしい注意: 「OpenDocument (ODF / `.odt`)」は LibreOffice 系の**別**フォーマットです。
> OOXML とは無関係。名前が似ているだけなので混同しないこと。

## 標準規格としての位置づけ

OOXML は複数の標準化を経ています。

| 規格 | 版 | 備考 |
|---|---|---|
| **ECMA-376** | 1st edition (2006) | Ecma International による最初の標準化 |
| **ISO/IEC 29500** | :2008 以降 | 国際標準化。以後 ECMA-376 と歩調を合わせて改訂 |

さらに ISO/IEC 29500 には **2 つの適合レベル** があります。ここは実装上重要なので節を分けます。

## Transitional と Strict

| 適合レベル | 位置づけ | 名前空間 URI |
|---|---|---|
| **Transitional** | 旧バイナリ (.doc) 由来の互換機能を含む「移行用」。**実際に出回る docx のほぼ全て** | `.../wordprocessingml/2006/main` |
| **Strict** | レガシー機能を排した「純正」版。普及は限定的 | `.../wordprocessingml/2006/main` とは**異なる** Strict 用 URI |

- Word が既定で保存する `.docx` は **Transitional** です。
- パーサを書くときは基本的に Transitional を対象にすれば実務上は足ります。
- ただし Strict 文書も受け取る可能性があるなら、名前空間 URI の違いを吸収する必要があります。

> 💡 本実装 (`backend/converter/docx.go`) は `encoding/xml` の `Decoder` を使い、
> **要素の LocalName（`p`, `r`, `t` など）だけで分岐**して名前空間 URI を厳密にチェックしていません。
> これは「Transitional でも Strict でも要素名は同じ」という性質を利用した割り切りで、
> 名前空間の細かな差異を無視できるという実用上の利点があります。

## なぜ ZIP + XML なのか（設計思想）

旧 `.doc`（バイナリ）と比べた OOXML の狙い:

1. **可読性・可検査性**: XML なのでテキストエディタで中身が読める。壊れた箇所も特定しやすい。
2. **部分アクセス**: ZIP なので必要なパート（例: 本文だけ）を取り出せる。全体を舐めなくてよい。
3. **圧縮**: XML は冗長だが ZIP 圧縮で実サイズは小さくなる。
4. **相互運用**: 公開仕様に基づくので、Microsoft 以外の実装（LibreOffice, Google Docs, 各種ライブラリ）が可能。
5. **拡張性**: パートを追加する形で機能拡張でき、未知のパートは無視すれば後方互換を保てる。

## 次に読むべきもの

- ZIP の中に具体的に何が入っているか → [`02-opc-package-structure.md`](./02-opc-package-structure.md)
- パーツ同士がどう繋がるか → [`03-relationships.md`](./03-relationships.md)
- 本文 XML の構造 → [`../xml-structure/01-wordprocessingml-overview.md`](../xml-structure/01-wordprocessingml-overview.md)
