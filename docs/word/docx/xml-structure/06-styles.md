# 06. スタイル（styles.xml）

`w:pStyle` / `w:rStyle` が指す先が `styles.xml` です。**見出し判定や「直接書式が無いのに装飾されている」
現象の答え**がここにあります。

## なぜスタイルが要るのか

段落ごとに毎回「フォント Cambria・14pt・青・太字・前後余白…」と書くのは冗長。
そこで「見出し1」のような**名前付きの書式セット**を `styles.xml` に定義し、
本文からは `<w:pStyle w:val="Heading1"/>` と ID 参照するだけにします。

## styles.xml の構造

```xml
<w:styles xmlns:w="...">

  <!-- 文書全体の既定値 -->
  <w:docDefaults>
    <w:rPrDefault>
      <w:rPr>
        <w:rFonts w:ascii="Calibri" w:hAnsi="Calibri" w:eastAsia="Yu Gothic"/>
        <w:sz w:val="22"/>          <!-- 既定 11pt -->
      </w:rPr>
    </w:rPrDefault>
    <w:pPrDefault>
      <w:pPr><w:spacing w:after="160" w:line="259" w:lineRule="auto"/></w:pPr>
    </w:pPrDefault>
  </w:docDefaults>

  <!-- 個別スタイル定義 -->
  <w:style w:type="paragraph" w:default="1" w:styleId="Normal">
    <w:name w:val="Normal"/>
  </w:style>

  <w:style w:type="paragraph" w:styleId="Heading1">
    <w:name w:val="heading 1"/>
    <w:basedOn w:val="Normal"/>            <!-- 親スタイル -->
    <w:next w:val="Normal"/>               <!-- 次段落に適用されるスタイル -->
    <w:pPr>
      <w:keepNext/>
      <w:outlineLvl w:val="0"/>            <!-- アウトラインレベル 0 = 見出し1 -->
      <w:spacing w:before="240" w:after="0"/>
    </w:pPr>
    <w:rPr>
      <w:rFonts w:asciiTheme="majorHAnsi"/>
      <w:b/>
      <w:color w:val="2F5496"/>
      <w:sz w:val="32"/>                   <!-- 16pt -->
    </w:rPr>
  </w:style>

  <w:style w:type="character" w:styleId="Hyperlink">
    <w:name w:val="Hyperlink"/>
    <w:rPr>
      <w:color w:val="0563C1"/>
      <w:u w:val="single"/>
    </w:rPr>
  </w:style>
</w:styles>
```

## スタイルの種類 (w:type)

| type | 対象 | 参照元 |
|---|---|---|
| `paragraph` | 段落スタイル（見出し・標準・箇条書き段落） | `w:pStyle` |
| `character` | 文字スタイル（ハイパーリンク・強調） | `w:rStyle` |
| `table` | 表スタイル | `w:tblStyle` |
| `numbering` | 番号スタイル | numbering 経由 |

## styleId と name の違い（重要）

| 属性 | 例 | 性質 |
|---|---|---|
| `w:styleId` | `Heading1` | **プログラムが参照する内部 ID**。言語非依存で比較的安定 |
| `w:name` | `heading 1` / `見出し 1` | **UI 表示名**。言語・ロケールで変わる |

本文の `<w:pStyle w:val="...">` が指すのは **styleId**。
見出し判定は原則 styleId（や `outlineLvl`）で行い、表示名 `name` に依存しないのが安全です。

> ⚠️ ただし styleId も生成ツールで揺れます（`Heading1` / `Heading10`〜、`1` 等）。
> 最も堅牢なのは「styleId → その style の `w:outlineLvl` を解決して見出しレベルを得る」方法。

## 継承: basedOn による連鎖

`w:basedOn` で親スタイルを指定でき、書式は**親から継承 → 自分で上書き**されます。

```
Normal（docDefaults 由来の基本）
  └─ Heading1 (basedOn=Normal)  … Normal を継承しつつ太字・青・16pt を追加
       └─ Heading1Char 等
```

最終的な段落の書式は次の解決順（カスケード）で決まります。

```
1. docDefaults（rPrDefault / pPrDefault）
2. スタイル階層（basedOn を親→子へ適用、table/条件付き書式含む）
3. 段落/ランの直接書式（pPr / rPr）        ← 最優先
```

**「rPr に何も無い＝装飾なし」ではない**理由がこれ。`pStyle="Heading1"` だけの段落は、
直接書式ゼロでも styles.xml 経由で太字・青・大サイズになります。

## 簡易実装はどこまでやるか

`styles.xml` を完全にカスケード解決するのはフル実装に近い作業です。プレビュー用途では次が現実的:

| レベル | 方針 |
|---|---|
| フル | styles.xml を読み、docDefaults + basedOn 連鎖を解決して最終書式を算出 |
| **簡易（実用的）** | `pStyle` の値だけ見て `Heading1..6` を `<h1>..<h6>` に、それ以外は `<p>` にマップ。見た目は変換先 CSS の既定に任せる |
| 最小 | pStyle を無視して全部 `<p>` |

> 💡 本実装 (`backend/converter/docx.go` の `styleToTag`) は**簡易**。
> `pStyle` を styles.xml と突き合わせず、文字列 `Heading1..6`/`1..6` を直接タグにマップし、
> 見出しの色・サイズは変換先の CSS (`docStyles`) で定義しています。
> つまり「Word 側で定義した見出しの正確な色・フォント」は再現せず、
> **こちらで用意した見出しスタイル**で描画します。厳密な書式再現が必要なら styles.xml 解決が要ります。

## 次に読むべきもの

- 画像・図形 → [`07-images-and-drawingml.md`](./07-images-and-drawingml.md)
