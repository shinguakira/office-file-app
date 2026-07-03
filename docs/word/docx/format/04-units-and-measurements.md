# 04. 単位系 — twip / half-point / EMU

docx の XML には生の数値がたくさん出てきますが、**単位が要素ごとに違います**。
ここを取り違えると「余白が 20 倍おかしい」「画像が画面外に飛ぶ」といったバグになります。

## 主要な単位 早見表

| 単位 | 定義 | 1 単位 = | 使われる場所 |
|---|---|---|---|
| **twip** (twentieth of a point) | 1/20 pt = 1/1440 inch | 約 0.0176 mm | 余白・インデント・行間・ページサイズ・タブ位置 |
| **half-point** | 1/2 pt | — | **フォントサイズ** (`w:sz`) |
| **EMU** (English Metric Unit) | 1/914400 inch | — | DrawingML の図形・画像サイズ |
| **eighth-of-a-point** | 1/8 pt | — | 罫線の太さ (`w:sz` in `w:tblBorders`) |
| **fiftieth-of-a-percent** | 1/50 % | — | 一部の割合（`w:tblW` の pct 等、50 = 1%） |
| 生パーセント (`%` 表記) | — | — | 一部の新しい割合属性（`50%` のように文字列） |

## twip（最頻出）

**1 inch = 1440 twip、1 pt = 20 twip、1 cm ≈ 567 twip。**

ページサイズ・余白の例（A4 縦・上下左右 1 inch 余白）:

```xml
<w:sectPr>
  <w:pgSz w:w="11906" w:h="16838"/>   <!-- 11906 twip = 210mm, 16838 twip = 297mm (A4) -->
  <w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440"/>  <!-- 1440 twip = 1 inch -->
</w:sectPr>
```

インデントの例:

```xml
<w:pPr>
  <w:ind w:left="720" w:firstLine="360"/>  <!-- 左 0.5 inch、字下げ 0.25 inch -->
</w:pPr>
```

### twip 換算

| twip | pt | inch | mm |
|---|---|---|---|
| 20 | 1 | 1/72 | 0.353 |
| 720 | 36 | 0.5 | 12.7 |
| 1440 | 72 | 1 | 25.4 |
| 11906 | 595.3 | 8.27 | 210 (A4 幅) |
| 16838 | 841.9 | 11.69 | 297 (A4 高さ) |

## half-point（フォントサイズ専用）

**`w:sz` の値は「ポイント × 2」です。** 12pt なら `24`、10.5pt なら `21`。

```xml
<w:rPr>
  <w:sz w:val="24"/>       <!-- 本文 = 12pt -->
  <w:szCs w:val="24"/>     <!-- 複雑テキスト(CJK等)用サイズも同様に half-point -->
</w:rPr>
```

> なぜ half-point かというと、10.5pt のような 0.5 刻みを整数で表すため。
> `21` なら 10.5pt。CSS に変換するときは `val / 2` して `pt` を付ければよい。

## EMU（DrawingML の画像・図形）

**1 inch = 914400 EMU、1 cm = 360000 EMU、1 pt = 12700 EMU。**

画像の表示サイズはこの EMU 指定です。

```xml
<wp:extent cx="5486400" cy="3200400"/>
<!-- cx = 5486400 EMU = 6 inch 幅、cy = 3200400 EMU = 3.5 inch 高さ -->
```

> EMU (English **Metric** Unit) という名前だがインチ基準でも割り切れる巧妙な設計:
> 914400 = 2^5 × 3^2 × 5^2 × 127 で、inch(914400)・cm(360000)・pt(12700)・pica いずれとも
> 整数で相互変換できるよう選ばれた「最小公倍数的」な単位。

## 罫線の太さ（eighth-of-a-point）

表やテキストの罫線太さ `w:sz` は **1/8 pt 単位**（フォントの half-point とは別！同じ `w:sz` 名でも文脈で違う）。

```xml
<w:tblBorders>
  <w:top w:val="single" w:sz="4" w:space="0" w:color="auto"/>  <!-- 4/8 = 0.5pt -->
</w:tblBorders>
```

| `w:sz` | 実寸 |
|---|---|
| 4 | 0.5 pt |
| 8 | 1.0 pt |
| 24 | 3.0 pt |

## 色

色は `#` なしの **6 桁 16 進 RRGGBB**、または `auto`。

```xml
<w:color w:val="FF0000"/>   <!-- 赤 -->
<w:color w:val="auto"/>     <!-- 自動（通常は黒。背景により反転しうる） -->
```

CSS へは `#` を前置するだけ（`FF0000` → `#FF0000`）。

## ブール型プロパティの罠

`w:b`（太字）のようなトグル系プロパティは **存在＝ON** が基本ですが、`w:val` で明示的に
OFF にできます。

```xml
<w:b/>              <!-- 太字 ON -->
<w:b w:val="true"/> <!-- 太字 ON（明示） -->
<w:b w:val="false"/><!-- 太字 OFF（スタイル継承を打ち消す） -->
<w:b w:val="0"/>    <!-- 太字 OFF（0/false/off はいずれも OFF） -->
```

`val` が `0` / `false` / `off` のときは **OFF** と解釈する必要があります。
「要素があるから太字」と単純化すると、スタイルを打ち消す `w:val="false"` を誤検出します。

> 💡 本実装 (`backend/converter/docx.go`) の `w:b` / `w:i` / `w:strike` 判定でも、
> `attrVal(t, "val") != "0"` の形で「明示 OFF」を除外しています。

## CSS 変換チートシート

| docx | 変換式 | CSS |
|---|---|---|
| `w:sz w:val="24"` | 24 / 2 | `font-size: 12pt` |
| `w:ind w:left="720"` | 720 / 1440 | `margin-left: 0.5in`（または 720/20 で `36pt`） |
| `w:pgMar top="1440"` | 1440 / 1440 | `padding-top: 1in` |
| `wp:extent cx="5486400"` | 5486400 / 914400 | `width: 6in`（または /9525 で `576px` @96dpi） |
| `w:color w:val="FF0000"` | `#` 前置 | `color: #FF0000` |
| `w:tblBorders sz="4"` | 4 / 8 | `border-width: 0.5pt` |

> px 換算は 96dpi 前提: 1 inch = 96px なので EMU→px は `/9525`（914400/96）、twip→px は `/15`（1440/96）。

## 次に読むべきもの

- 本文 XML の全体像 → [`../xml-structure/01-wordprocessingml-overview.md`](../xml-structure/01-wordprocessingml-overview.md)
