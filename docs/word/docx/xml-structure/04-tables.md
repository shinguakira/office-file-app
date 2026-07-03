# 04. 表（w:tbl / w:tr / w:tc）

表は 3 階層です。**表 → 行 → セル**、そしてセルの中は**また段落 (`w:p`)**。
「セルの中身は文字列ではなく段落」という点が最大のポイントです。

## 階層構造

```
w:tbl              (table / 表)
├─ w:tblPr         表プロパティ（スタイル・幅・罫線）
├─ w:tblGrid       列定義（各列の幅）
├─ w:tr            (row / 行)
│  ├─ w:trPr       行プロパティ（高さ等・任意）
│  ├─ w:tc         (cell / セル)
│  │  ├─ w:tcPr    セルプロパティ（幅・結合・背景）
│  │  └─ w:p       ★セルの中身は段落（1 個以上）
│  └─ w:tc ...
└─ w:tr ...
```

## 最小の表

```xml
<w:tbl>
  <w:tblPr>
    <w:tblW w:w="0" w:type="auto"/>
    <w:tblBorders>
      <w:top    w:val="single" w:sz="4" w:space="0" w:color="auto"/>
      <w:left   w:val="single" w:sz="4" w:space="0" w:color="auto"/>
      <w:bottom w:val="single" w:sz="4" w:space="0" w:color="auto"/>
      <w:right  w:val="single" w:sz="4" w:space="0" w:color="auto"/>
      <w:insideH w:val="single" w:sz="4" w:space="0" w:color="auto"/>
      <w:insideV w:val="single" w:sz="4" w:space="0" w:color="auto"/>
    </w:tblBorders>
  </w:tblPr>
  <w:tblGrid>
    <w:gridCol w:w="4788"/>
    <w:gridCol w:w="4788"/>
  </w:tblGrid>

  <w:tr>
    <w:tc>
      <w:tcPr><w:tcW w:w="4788" w:type="dxa"/></w:tcPr>
      <w:p><w:r><w:rPr><w:b/></w:rPr><w:t>見出しA</w:t></w:r></w:p>
    </w:tc>
    <w:tc>
      <w:tcPr><w:tcW w:w="4788" w:type="dxa"/></w:tcPr>
      <w:p><w:r><w:rPr><w:b/></w:rPr><w:t>見出しB</w:t></w:r></w:p>
    </w:tc>
  </w:tr>

  <w:tr>
    <w:tc><w:p><w:r><w:t>A1</w:t></w:r></w:p></w:tc>
    <w:tc><w:p><w:r><w:t>B1</w:t></w:r></w:p></w:tc>
  </w:tr>
</w:tbl>
```

→ HTML では:

```html
<table>
  <tr><td><strong>見出しA</strong></td><td><strong>見出しB</strong></td></tr>
  <tr><td>A1</td><td>B1</td></tr>
</table>
```

**docx に「ヘッダー行 (`<th>/<thead>`)」という明示概念は基本的にありません。** 1 行目を見出しに
したいだけなら中の文字を太字にする、あるいは `w:tblHeader`（行を各ページ先頭で繰り返す設定）を
使う程度。HTML 変換時に「1 行目＝ヘッダー」とみなすかは実装判断です。

## tblGrid — 列の幅定義

`w:tblGrid` は表全体の**列テンプレート**。`w:gridCol w:w="..."`（twip）が各列の基準幅を定めます。
セル側の `w:tcW` と併せて最終幅が決まります。

## セル幅とテーブル幅

| 要素 | 場所 | 意味 |
|---|---|---|
| `w:tblW` | tblPr | 表全体の幅。`type="auto"`（内容依存）/ `dxa`（twip 固定）/ `pct`（%×50） |
| `w:tcW` | tcPr | 個別セル幅。`type="dxa"`（twip）/ `pct` / `auto` |
| `w:gridCol` | tblGrid | 列の基準幅（twip） |

`type="pct"` の値は **1/50 %**（`5000` = 100%）。単位系は
[`../format/04-units-and-measurements.md`](../format/04-units-and-measurements.md) 参照。

## セルの結合

### 横方向の結合: gridSpan

```xml
<w:tc>
  <w:tcPr>
    <w:gridSpan w:val="3"/>   <!-- 3 列ぶんを結合（HTML の colspan="3"） -->
  </w:tcPr>
  <w:p><w:r><w:t>3列分の見出し</w:t></w:r></w:p>
</w:tc>
```

### 縦方向の結合: vMerge

縦結合は「開始セルで `restart`、継続セルで `continue`」の 2 段階で表します。

```xml
<!-- 上のセル: 結合開始 -->
<w:tc>
  <w:tcPr><w:vMerge w:val="restart"/></w:tcPr>
  <w:p><w:r><w:t>縦に2行結合</w:t></w:r></w:p>
</w:tc>

<!-- 下のセル: 継続（中身は空でも tc は必要） -->
<w:tc>
  <w:tcPr><w:vMerge w:val="continue"/></w:tcPr>
  <w:p/>
</w:tc>
```

HTML の `rowspan` に相当。`continue` のセルは HTML では**出力しない**（上のセルの rowspan に畳む）
という変換が必要で、ここが表変換の一番の難所です。

> ⚠️ **単純変換の割り切り**: 結合を無視して `continue` セルも普通の `<td>` として出すと、
> 列数が合わずに崩れます。結合が重要でないプレビューなら
> 「gridSpan だけ colspan に反映、vMerge は無視」など段階的に対応するのが現実的。
> 本実装 (`backend/converter/docx.go`) は現状 `gridSpan`/`vMerge` 未対応で、
> 各 `w:tc` を素直に 1 つの `<td>` にしています（PoC としての割り切り）。

## セルの背景・配置

```xml
<w:tcPr>
  <w:shd w:val="clear" w:color="auto" w:fill="D9E2F3"/>  <!-- 背景色 -->
  <w:vAlign w:val="center"/>                              <!-- 垂直配置 top/center/bottom -->
</w:tcPr>
```

## ネスト（表の中の表）

セルの中は段落だけでなく**表も置ける**ため、表は入れ子になり得ます。

```
w:tc
 └─ w:tbl        ← セル内にさらに表
     └─ w:tr ...
```

ストリーミングパースでは `w:tbl` のネスト深度をカウントして扱う必要があります。

## パース時の状態管理

ストリーミングで表を扱うときの典型的な状態:

```
w:tbl 開始 → <table><tbody> を出力、tbl 深度++
w:tr  開始 → <tr> を出力
w:tc  開始 → <td> を出力
  （この中で通常の w:p / w:r / w:t 処理が走る）
w:tc  終了 → </td>
w:tr  終了 → </tr>
w:tbl 終了 → </tbody></table>、tbl 深度--
```

セル内は「通常の段落処理」がそのまま再帰的に効くので、
**段落・ラン処理を表用に書き直す必要はない**のが利点です。

## 次に読むべきもの

- 箇条書き・番号 → [`05-numbering-and-lists.md`](./05-numbering-and-lists.md)
