# 01. WordprocessingML 全体像

`word/document.xml` の中身を記述する XML 語彙が **WordprocessingML** です。ここからは
「docx 自体の仕様（パッケージ）」ではなく「本文 XML の中身」の話になります。

## ルート構造

```xml
<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main">
  <w:body>
    <!-- ここに段落・表が並ぶ -->
    <w:p>...</w:p>
    <w:tbl>...</w:tbl>
    <w:p>...</w:p>
    <w:sectPr>...</w:sectPr>   <!-- 末尾にセクションプロパティ -->
  </w:body>
</w:document>
```

- **`w:document`** — ルート要素。必ず 1 つ
- **`w:body`** — 本文コンテナ。文書の可視内容はすべてこの中
- `w:body` の**末尾**に **`w:sectPr`**（最終セクションのページ設定）が置かれる

## 3 階層モデル: block → run → text

WordprocessingML の本文は基本的に **3 段の入れ子**で理解できます。

```
w:body
 └─ w:p        (paragraph / 段落)     ← ブロックレベル
     └─ w:r    (run / ラン)           ← インラインレベル（同一書式のまとまり）
         └─ w:t (text / テキスト)      ← 実際の文字列
```

例:

```xml
<w:p>                        <!-- 段落 -->
  <w:r>                      <!-- ラン1: 通常 -->
    <w:t xml:space="preserve">これは </w:t>
  </w:r>
  <w:r>                      <!-- ラン2: 太字 -->
    <w:rPr><w:b/></w:rPr>
    <w:t>太字</w:t>
  </w:r>
  <w:r>                      <!-- ラン3: 通常 -->
    <w:t> の例です。</w:t>
  </w:r>
</w:p>
```

→ レンダリング結果: これは **太字** の例です。

**ポイント: 書式が変わるたびにランが分かれる。** 「これは 太字 の例です」という 1 文でも、
太字部分だけ別ランになるため 3 つの `w:r` に割れます。これが docx パースの基本感覚です。

## ブロックレベル要素（body / セル直下に置けるもの）

| 要素 | 意味 |
|---|---|
| `w:p` | 段落。テキストの基本ブロック |
| `w:tbl` | 表 |
| `w:sectPr` | セクションプロパティ（body 末尾、または段落 pPr 内） |
| `w:sdt` | 構造化文書タグ（コンテンツコントロール） |

## インラインレベル要素（ラン内 / 段落内）

| 要素 | 意味 |
|---|---|
| `w:r` | ラン（同一書式のインライン内容の入れ物） |
| `w:t` | テキスト |
| `w:br` | 改行（`type="page"` でページ区切り） |
| `w:tab` | タブ文字 |
| `w:drawing` | 画像・図形（DrawingML） |
| `w:hyperlink` | ハイパーリンク（中に `w:r` を含む） |
| `w:bookmarkStart` / `w:bookmarkEnd` | ブックマーク範囲 |

## プロパティ要素の命名規則: 〜Pr

WordprocessingML では **プロパティをまとめる要素は `Pr` で終わる**という一貫した命名です。
しかも **対象要素の先頭の子**として置きます。

| プロパティ要素 | 対象 | 中身の例 |
|---|---|---|
| `w:pPr` | 段落 (`w:p`) | 配置・インデント・スタイル・箇条書き |
| `w:rPr` | ラン (`w:r`) | 太字・斜体・色・サイズ |
| `w:tblPr` | 表 (`w:tbl`) | 表スタイル・幅・罫線 |
| `w:trPr` | 行 (`w:tr`) | 行の高さ |
| `w:tcPr` | セル (`w:tc`) | セル幅・結合・背景 |
| `w:sectPr` | セクション | ページサイズ・余白 |

```xml
<w:p>
  <w:pPr>              <!-- ← 段落プロパティは p の先頭子 -->
    <w:jc w:val="center"/>
  </w:pPr>
  <w:r>
    <w:rPr>            <!-- ← ランプロパティは r の先頭子 -->
      <w:b/>
    </w:rPr>
    <w:t>中央寄せの太字</w:t>
  </w:r>
</w:p>
```

## 名前空間

docx で頻出する名前空間プレフィックス:

| プレフィックス | 名前空間 URI | 用途 |
|---|---|---|
| `w:` | `.../wordprocessingml/2006/main` | WordprocessingML 本体（最重要） |
| `r:` | `.../officeDocument/2006/relationships` | リレーションシップ参照 |
| `a:` | `.../drawingml/2006/main` | DrawingML（図形・画像） |
| `wp:` | `.../drawingml/2006/wordprocessingDrawing` | Word 内の描画配置 |
| `pic:` | `.../drawingml/2006/picture` | 画像 |
| `mc:` | `.../markup-compatibility/2006` | 互換性・代替コンテンツ |

> 💡 実装では、名前空間 URI を厳密に検証するより **LocalName で分岐**する方が
> Transitional/Strict の差異や生成元ツールの揺れに強い場合が多い。
> 本実装 (`backend/converter/docx.go`) の `encoding/xml` パースもこの方針
> （`t.Name.Local` で `p`/`r`/`t` を判定）。

## パース戦略の 2 大方針

| 方針 | 概要 | 向き | 本実装 |
|---|---|---|---|
| **ストリーミング** (SAX/pull) | トークンを順に読み、状態機械で処理 | 大きい文書・逐次変換・低メモリ | ✅ これ (`xml.Decoder.Token()`) |
| **ツリー** (DOM) | 構造体にアンマーシャルして木で保持 | 双方向編集・ランダムアクセス | — |

本実装がストリーミングを選ぶ理由: HTML への一方向変換なら、開始タグでフラグを立て、
テキストで書き出し、終了タグで閉じるだけで済み、巨大な構造体定義が要らないため。

## 次に読むべきもの

- 段落・ラン・テキストの詳細 → [`02-paragraphs-runs-text.md`](./02-paragraphs-runs-text.md)
