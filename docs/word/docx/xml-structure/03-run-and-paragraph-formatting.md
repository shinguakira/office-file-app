# 03. 書式プロパティ（w:rPr / w:pPr）

書式は 2 種類に分かれます。**ラン書式 (`w:rPr`)** = 文字の見た目、**段落書式 (`w:pPr`)** = 段落の配置。

## ラン書式: w:rPr（文字レベル）

`w:r` の先頭に置く。文字の太字・斜体・色・サイズなどを指定します。

```xml
<w:r>
  <w:rPr>
    <w:b/>                        <!-- 太字 -->
    <w:i/>                        <!-- 斜体 -->
    <w:u w:val="single"/>         <!-- 下線 -->
    <w:strike/>                   <!-- 取り消し線 -->
    <w:color w:val="C00000"/>     <!-- 文字色 -->
    <w:sz w:val="28"/>            <!-- サイズ 14pt (half-point) -->
    <w:highlight w:val="yellow"/> <!-- 蛍光ペン -->
    <w:rFonts w:ascii="Arial" w:hAnsi="Arial"/>  <!-- フォント -->
  </w:rPr>
  <w:t>装飾されたテキスト</w:t>
</w:r>
```

### rPr プロパティ一覧（頻出）

| 要素 | 意味 | 値・備考 | 相当 CSS |
|---|---|---|---|
| `w:b` | 太字 | 存在で ON、`val="0"` で OFF | `font-weight: bold` |
| `w:bCs` | 太字（複雑文字用） | CJK 等 | — |
| `w:i` | 斜体 | 同上 | `font-style: italic` |
| `w:u` | 下線 | `val="single/double/dotted/wave/none"` | `text-decoration: underline` |
| `w:strike` | 取り消し線 | | `text-decoration: line-through` |
| `w:dstrike` | 二重取り消し線 | | `text-decoration: line-through` |
| `w:color` | 文字色 | `RRGGBB` / `auto` | `color: #RRGGBB` |
| `w:sz` | サイズ | half-point（28 = 14pt） | `font-size` |
| `w:highlight` | 蛍光ペン | 色名（`yellow` 等） | `background-color` |
| `w:shd` | 網掛け | `fill="RRGGBB"` | `background-color` |
| `w:rFonts` | フォント | `ascii/hAnsi/eastAsia/cs` | `font-family` |
| `w:vertAlign` | 上付き/下付き | `superscript/subscript` | `vertical-align` |
| `w:caps` | 全大文字化 | | `text-transform: uppercase` |
| `w:smallCaps` | スモールキャップ | | `font-variant: small-caps` |
| `w:spacing` | 字間 | twip | `letter-spacing` |
| `w:rStyle` | 文字スタイル参照 | styles.xml の styleId | （スタイル解決が必要） |
| `w:vanish` | 隠し文字 | | `display: none` |

### u（下線）の値

```xml
<w:u w:val="single"/>   <!-- 一重 -->
<w:u w:val="double"/>   <!-- 二重 -->
<w:u w:val="thick"/>    <!-- 太線 -->
<w:u w:val="dotted"/>   <!-- 点線 -->
<w:u w:val="wave"/>     <!-- 波線 -->
<w:u w:val="none"/>     <!-- 下線なし（継承打ち消し） -->
```

`val="none"` は「下線を消す」意味なので、`none` は下線 ON にカウントしないこと。

## 段落書式: w:pPr（段落レベル）

`w:p` の先頭に置く。配置・インデント・行間・スタイル・箇条書きなどを指定します。

```xml
<w:p>
  <w:pPr>
    <w:pStyle w:val="Heading1"/>              <!-- 段落スタイル -->
    <w:jc w:val="center"/>                    <!-- 配置: 中央 -->
    <w:ind w:left="720" w:firstLine="360"/>   <!-- インデント -->
    <w:spacing w:before="240" w:after="120" w:line="360" w:lineRule="auto"/>  <!-- 前後余白・行間 -->
    <w:numPr>                                 <!-- 箇条書き -->
      <w:ilvl w:val="0"/>
      <w:numId w:val="1"/>
    </w:numPr>
  </w:pPr>
  ...
</w:p>
```

### pPr プロパティ一覧（頻出）

| 要素 | 意味 | 値・備考 |
|---|---|---|
| `w:pStyle` | 段落スタイル参照 | styles.xml の styleId（`Heading1` 等）。**見出し判定の主役** |
| `w:jc` | 配置（両端揃え含む） | `left/center/right/both/distribute` |
| `w:ind` | インデント | `left/right/firstLine/hanging`（twip） |
| `w:spacing` | 行間・段落前後余白 | `before/after`（twip）、`line`+`lineRule` |
| `w:numPr` | 箇条書き・番号 | `ilvl`（レベル）+ `numId`（番号定義参照） |
| `w:outlineLvl` | アウトラインレベル | 0–8。見出しの階層 |
| `w:shd` | 段落網掛け | `fill="RRGGBB"` |
| `w:pBdr` | 段落罫線 | 段落の囲み線 |
| `w:keepNext` | 次段落と分離禁止 | 見出しでよく使う |
| `w:tabs` | タブ位置定義 | |

### jc（配置）

| `w:val` | 意味 | CSS |
|---|---|---|
| `left` / `start` | 左揃え | `text-align: left` |
| `center` | 中央 | `text-align: center` |
| `right` / `end` | 右揃え | `text-align: right` |
| `both` | 両端揃え（均等割付） | `text-align: justify` |

### 見出しの判定（重要）

Word の「見出し 1〜9」は **段落スタイル `pStyle`** で表現されます。**タグ名で見出しになるのではありません。**

```xml
<w:p>
  <w:pPr><w:pStyle w:val="Heading1"/></w:pPr>
  <w:r><w:t>第1章</w:t></w:r>
</w:p>
```

- `w:val="Heading1"` → HTML の `<h1>` に対応させる、というマッピングを実装側で持つ
- スタイル名は言語・生成ツールで揺れる（`Heading1` / `heading 1` / `1` など）。
  正確には `styles.xml` を読んで styleId とその `w:outlineLvl` を解決すべきだが、
  簡易実装では `Heading1..6` の文字列マッチで足りることが多い

> 💡 本実装 (`backend/converter/docx.go` の `styleToTag`) は
> `Heading1..6`（および `1`..`6`）を `<h1>`..`<h6>` にマップし、それ以外は `<p>` にしています。

## 継承の全体像（先取り）

実際の見た目は次の優先順で決まります（下ほど強い＝上書きする）。

```
docDefaults（文書既定）
  → styles.xml の該当スタイル（+ basedOn による親スタイル継承）
    → テーブルスタイル / 条件付き書式
      → 段落の直接書式 (pPr / rPr)   ← 最も強い
```

つまり `w:rPr` に何も無くても、`pStyle` 経由でスタイル由来の書式が効いていることがあります。
**「直接書式が無い＝装飾なし」ではない**点に注意。詳細は [`06-styles.md`](./06-styles.md)。

## 次に読むべきもの

- 表 → [`04-tables.md`](./04-tables.md)
