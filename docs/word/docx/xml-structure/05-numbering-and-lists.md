# 05. 箇条書き・番号（numbering.xml / w:numPr）

箇条書きは docx で**最も間接的で分かりにくい**機能です。段落自体には「レベル」と「番号定義ID」しか
書かれておらず、実際の記号（•, 1., a. など）は別ファイル `numbering.xml` にあります。

## 全体像: 3 段の間接参照

```
document.xml の段落
  <w:numPr>
    <w:ilvl w:val="0"/>       ← リストの階層レベル（0 始まり）
    <w:numId w:val="3"/>      ← 「番号定義インスタンス」の ID
  </w:numPr>
        │
        ↓ numId=3 を numbering.xml で引く
numbering.xml
  <w:num w:numId="3">
    <w:abstractNumId w:val="2"/>   ← 実体（抽象番号定義）への参照
  </w:num>
        │
        ↓ abstractNumId=2 を引く
  <w:abstractNum w:abstractNumId="2">
    <w:lvl w:ilvl="0">        ← レベル0 の定義
      <w:numFmt w:val="bullet"/>       記号の種類（bullet/decimal/...）
      <w:lvlText w:val="•"/>           表示する記号テンプレート
      <w:pPr><w:ind w:left="720" w:hanging="360"/></w:pPr>  インデント
    </w:lvl>
    <w:lvl w:ilvl="1">...</w:lvl>
  </w:abstractNum>
```

## document.xml 側: w:numPr

段落の `w:pPr` に置きます。これだけでは「箇条書きである」ことしか分かりません。

```xml
<w:p>
  <w:pPr>
    <w:pStyle w:val="ListParagraph"/>
    <w:numPr>
      <w:ilvl w:val="0"/>     <!-- 第1階層 -->
      <w:numId w:val="1"/>    <!-- 番号定義1 -->
    </w:numPr>
  </w:pPr>
  <w:r><w:t>箇条書き項目</w:t></w:r>
</w:p>
```

- **`w:ilvl`**: リストの入れ子レベル。`0` が最上位、`1`, `2`… とネスト
- **`w:numId`**: どの番号定義を使うか。`numbering.xml` の `w:num` を指す
- `numId="0"` は特殊で「番号なし」を意味する（継承打ち消し）

## numbering.xml 側: num と abstractNum の 2 段

なぜ 2 段になっているのか:

| 要素 | 役割 | たとえ |
|---|---|---|
| `w:abstractNum` | **番号定義の実体**（記号・書式・インデントの設計図） | クラス定義 |
| `w:num` | abstractNum を**参照するインスタンス** | インスタンス |

同じ見た目のリストを複数箇所で使いつつ、「あるリストだけ番号を途中から振り直す」といった
**インスタンスごとの上書き (`w:lvlOverride`)** を可能にするための 2 段構えです。

```xml
<w:numbering xmlns:w="...">
  <!-- 実体 -->
  <w:abstractNum w:abstractNumId="0">
    <w:lvl w:ilvl="0">
      <w:start w:val="1"/>
      <w:numFmt w:val="bullet"/>
      <w:lvlText w:val="&#61623;"/>     <!-- Wingdings の • -->
      <w:lvlJc w:val="left"/>
      <w:pPr><w:ind w:left="720" w:hanging="360"/></w:pPr>
      <w:rPr><w:rFonts w:ascii="Symbol" w:hAnsi="Symbol"/></w:rPr>
    </w:lvl>
    <w:lvl w:ilvl="1">
      <w:numFmt w:val="bullet"/>
      <w:lvlText w:val="o"/>            <!-- ◦ -->
      <w:pPr><w:ind w:left="1440" w:hanging="360"/></w:pPr>
    </w:lvl>
  </w:abstractNum>

  <!-- インスタンス -->
  <w:num w:numId="1">
    <w:abstractNumId w:val="0"/>
  </w:num>
</w:numbering>
```

## lvl の主なプロパティ

| 要素 | 意味 |
|---|---|
| `w:start` | 開始番号（1 から / 5 から 等） |
| `w:numFmt` | 番号形式。`bullet`（記号）/ `decimal`（1,2,3）/ `lowerLetter`（a,b,c）/ `upperRoman`（I,II）等 |
| `w:lvlText` | 表示テンプレート。`%1.` なら「レベル1の番号 + ドット」。`1.1` 形式は `%1.%2` |
| `w:lvlJc` | 番号の配置 |
| `w:pPr` | そのレベルのインデント（`ind left`/`hanging`） |
| `w:rPr` | 番号記号自体のフォント（bullet の字形はフォント依存） |

### numFmt の主な値

| `w:val` | 表示 |
|---|---|
| `bullet` | •（記号。lvlText が実際の文字） |
| `decimal` | 1, 2, 3 |
| `decimalZero` | 01, 02, 03 |
| `lowerLetter` | a, b, c |
| `upperLetter` | A, B, C |
| `lowerRoman` | i, ii, iii |
| `upperRoman` | I, II, III |
| `none` | 番号なし |

### lvlText の番号テンプレート

`w:lvlText` の `%n` は「レベル n の現在番号」に置換されます。

```xml
<w:lvlText w:val="%1."/>       →  "1."  "2."  "3."
<w:lvlText w:val="%1.%2."/>    →  "1.1."  "1.2."  "2.1."   （見出し番号でよく使う）
<w:lvlText w:val="(%1)"/>      →  "(a)"  "(b)"          （numFmt=lowerLetter のとき）
```

## 番号付きリストの「連番」は誰が数えるのか

重要な事実: **docx 本文には「この項目は 3 番目」という番号が書かれていません。**
各段落は「numId と ilvl」しか持たず、実際の 1, 2, 3… は
**表示側（Word やレンダラ）が numFmt と start から計算**します。

つまり「同じ numId の decimal リストが何個目か」を数えるのはレンダラの仕事。
HTML に変換して `<ol>` に任せるなら連番はブラウザが振ってくれますが、
テキストとして番号を出したいなら自前でカウンタを回す必要があります。

## 実装の割り切り方（現実解）

`numbering.xml` を完全に解決するのは重いので、簡易プレビューではよく次のように割り切ります。

| レベル | 方針 |
|---|---|
| 完全対応 | numbering.xml を読み、abstractNum を解決し、numFmt/lvlText/start から記号や連番を正確に再現 |
| **簡易対応（実用的）** | numbering.xml は読まず、`w:numPr` の有無で「箇条書きである」ことだけ検出。`ilvl` でインデントし、記号は CSS の `::before` で付ける |
| 最小 | 箇条書きも普通の段落として出す |

> 💡 本実装 (`backend/converter/docx.go`) は**簡易対応**。
> `w:numPr` を持つ段落を `<p class="list-item" data-level="N">` として出力し、
> レベルごとの記号（•, ◦, ▪）とインデントは CSS 側 (`docStyles` / `App.css`) で付けています。
> numbering.xml は読んでいません。番号付き（decimal）と箇条書き（bullet）の区別もしていないため、
> 厳密な番号再現が要るなら numbering.xml の解決が必要になります。

## HTML 変換の選択肢

| docx | HTML 案A（構造的） | HTML 案B（本実装） |
|---|---|---|
| bullet リスト | `<ul><li>` | `<p class="list-item">` + CSS `::before` |
| decimal リスト | `<ol><li>` | 同上（記号だけ変える or 未区別） |
| ネスト | `<ul>` の入れ子 | `data-level` 属性 + CSS でインデント |

案 A は意味的に正しいが、ストリーミングで `<ul>`/`<ol>` の開閉を正しく管理するのは
（連続する list-item をグループ化する必要があり）状態管理が増えます。
案 B は各段落を独立に変換でき実装が単純、というトレードオフです。

## 次に読むべきもの

- スタイル（pStyle の解決先） → [`06-styles.md`](./06-styles.md)
