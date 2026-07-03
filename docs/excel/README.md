# Excel

Microsoft Excel のファイル形式 `.xlsx` (Office Open XML / SpreadsheetML) に関するドキュメント置き場です。

> ⬜ **未整備**（プレビュー実装が Excel に着手した段階で詳細を追加します）

## 概要（先取りメモ）

`.xlsx` も `.docx` と同じ **OOXML** ファミリなので、ZIP + XML パートという基本構造は共通です。
[`../word/docx/format/`](../word/docx/format/) で解説する OPC / Content Types / Relationships の
知識はそのまま流用できます。

Word との主な違いは **メインパートの構成**（複数のパートに分かれる点）です。

```
sample.xlsx  (ZIP)
├── [Content_Types].xml
├── _rels/.rels
├── docProps/
│   ├── core.xml
│   └── app.xml
└── xl/
    ├── workbook.xml              ← ★ブック全体（シート一覧・定義名）
    ├── styles.xml                ← セル書式（数値フォーマット・フォント・罫線・塗り）
    ├── sharedStrings.xml         ← 文字列プール（セル値の文字列を集約）
    ├── worksheets/
    │   ├── sheet1.xml            ← ★各シートのセルデータ
    │   └── sheet2.xml
    ├── theme/theme1.xml
    └── _rels/
        └── workbook.xml.rels     ← workbook から各シートへの参照
```

### 押さえどころ

- **sharedStrings.xml**: 文字列セルは値を直接持たず、`sharedStrings.xml` のインデックスを参照する
  （同じ文字列の重複排除のため）。ここが Excel パース最大のハマりどころ。
- **セル参照**: `A1` 形式。`<c r="B2" t="s"><v>3</v></c>` の `t="s"` は「値は sharedStrings の 3 番」の意味。
- **数値フォーマット**: 日付もシリアル値（数値）として格納され、表示形式は `styles.xml` の numFmt が決める。

### Go ライブラリ

Excel は Word と違い、事実上の定番がある: **[`qax-os/excelize`](https://github.com/qax-os/excelize)**
（読み書き両対応・活発にメンテ・BSD-3）。詳細は Excel 着手時にこのフォルダへ追記します。
