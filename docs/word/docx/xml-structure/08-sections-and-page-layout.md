# 08. セクションとページ設定（w:sectPr）

`w:sectPr`（section properties）は**ページの物理設定**を担います。用紙サイズ・余白・向き・
段組み・ヘッダー/フッターの割り当てなど。「1 枚の紙」としての体裁を決める部分です。

## セクションとは

Word の「セクション」は、ページ設定を切り替えられる区間のこと。1 つの文書は 1 個以上の
セクションからなり、各セクションが独自の用紙サイズ・余白・段組みを持てます
（例: 途中から横向き、途中から 2 段組み）。

## 2 つの置き場所

`w:sectPr` は 2 か所に現れます。

### (1) body 末尾 — 最終セクション

```xml
<w:body>
  <w:p>...</w:p>
  <w:p>...</w:p>
  <w:sectPr>          <!-- ★ body 直下・末尾。文書最後のセクション設定 -->
    <w:pgSz w:w="11906" w:h="16838"/>
    <w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440"
             w:header="720" w:footer="720" w:gutter="0"/>
  </w:sectPr>
</w:body>
```

### (2) 段落の pPr 内 — セクション区切り

セクションを途中で切り替えるときは、**区切り位置の段落の `w:pPr` の中**に `w:sectPr` を置きます。
この段落が「前のセクションの終わり」を表します。

```xml
<w:p>
  <w:pPr>
    <w:sectPr>        <!-- ここまでが前セクション。ここで用紙設定が切り替わる -->
      <w:pgSz w:w="16838" w:h="11906" w:orient="landscape"/>  <!-- 横向き -->
    </w:sectPr>
  </w:pPr>
</w:p>
```

## 主なプロパティ

### pgSz — 用紙サイズ

```xml
<w:pgSz w:w="11906" w:h="16838"/>                 <!-- A4 縦（twip） -->
<w:pgSz w:w="16838" w:h="11906" w:orient="landscape"/>  <!-- A4 横 -->
```

| 用紙 | 幅 (twip) | 高さ (twip) |
|---|---|---|
| A4 | 11906 | 16838 |
| Letter | 12240 | 15840 |
| A3 | 16838 | 23811 |
| Legal | 12240 | 20160 |

単位は twip（[`../format/04-units-and-measurements.md`](../format/04-units-and-measurements.md)）。

### pgMar — 余白

```xml
<w:pgMar w:top="1440" w:right="1440" w:bottom="1440" w:left="1440"
         w:header="720" w:footer="720" w:gutter="0"/>
```

| 属性 | 意味 |
|---|---|
| `top/right/bottom/left` | 本文の上下左右余白（twip） |
| `header` | 用紙上端からヘッダーまでの距離 |
| `footer` | 用紙下端からフッターまでの距離 |
| `gutter` | 綴じしろ |

### cols — 段組み

```xml
<w:cols w:num="2" w:space="720"/>   <!-- 2段組み、段間 0.5inch -->
```

### ヘッダー・フッターの割り当て

`w:sectPr` はヘッダー/フッターパートを rId で参照します。

```xml
<w:headerReference w:type="default" r:id="rId6"/>   <!-- 通常ページ -->
<w:headerReference w:type="first"   r:id="rId7"/>   <!-- 先頭ページ用 -->
<w:footerReference w:type="default" r:id="rId8"/>
```

- `type="default"` / `first`（1 ページ目）/ `even`（偶数ページ）
- 参照先は `word/header1.xml` などの別パート。中身はまた `w:p` / `w:r` の段落構造
- rId → 実パートの解決は rels 経由

## 簡易プレビューでの扱い

Web プレビューは「連続スクロールの 1 枚」で見せることが多く、物理ページの概念は薄くなります。
そのため sectPr は多くの場合、次の程度の扱いで足ります。

| 情報 | プレビューでの使い道 |
|---|---|
| 余白 (`pgMar`) | ドキュメント枠の `padding` に反映すると Word らしく見える |
| 用紙幅 (`pgSz`) | プレビュー幅の目安（`max-width`） |
| 向き (`orient`) | 横向きページの幅調整（凝るなら） |
| ヘッダー/フッター | 簡易では省略することが多い |
| 改ページ (`w:br type="page"`) | 視覚的な区切り線を入れる程度 |

> 💡 本実装 (`backend/converter/docx.go`) は sectPr を**解釈していません**。
> ページ余白は Word の設定ではなく、変換先の「ドキュメントページ」CSS
> (`.doc-page` の `padding`) で固定的に与えています。
> 改ページ (`<w:br w:type="page">`) だけは区切り用の要素として拾っています。
> Word の実際の用紙設定を反映したいなら sectPr の `pgSz`/`pgMar` を読む拡張が要ります。

## これで xml-structure は一巡

- 全体像 → [`01`](./01-wordprocessingml-overview.md)
- 段落/ラン/テキスト → [`02`](./02-paragraphs-runs-text.md)
- 書式 → [`03`](./03-run-and-paragraph-formatting.md)
- 表 → [`04`](./04-tables.md)
- 箇条書き → [`05`](./05-numbering-and-lists.md)
- スタイル → [`06`](./06-styles.md)
- 画像 → [`07`](./07-images-and-drawingml.md)
- ページ設定 → 本ファイル

Go での実装・ライブラリ選定は → [`../go/`](../go/)
