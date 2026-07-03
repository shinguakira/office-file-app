# 05. 文書構造（Catalog → Page Tree → Page）

trailer の `/Root` から始まるオブジェクト階層を辿ると、ページにたどり着きます。ここは
「PDF の論理構造」＝ docx の `w:document → w:body → w:p` に相当する骨格です。

## 全体の参照チェーン

```
trailer /Root
   │
   ▼
Catalog (/Type /Catalog)          文書のルート
   │ /Pages
   ▼
Page Tree root (/Type /Pages)     ページの木構造（中間ノード）
   │ /Kids [ … ]
   ▼
Page (/Type /Page) × N            個々のページ
   │ /Contents        /Resources
   ▼                     ▼
Content Stream        Font / XObject / …（§structure）
```

## Catalog（カタログ / 文書ルート）

```
1 0 obj
<< /Type /Catalog
   /Pages 2 0 R          ← ページツリーのルート（必須）
   /Outlines 20 0 R      ← しおり（ブックマーク・任意）
   /Names 21 0 R         ← 名前付き宛先（任意）
   /StructTreeRoot 30 0 R← タグ付き PDF の論理構造ツリー（任意）
   /AcroForm 40 0 R      ← 入力フォーム（任意, §structure/05）
   /Lang (ja-JP) >>      ← 言語（任意）
endobj
```

`/Pages` 以外はほぼ任意。**論理構造 (`/StructTreeRoot`) は任意**である点が重要
（→ 大半の PDF は見出し・段落の意味情報を持たない）。

## Page Tree（ページツリー）

ページは**平坦なリストではなく木**で管理されます。大量ページでも効率的に扱うため。

```
2 0 obj
<< /Type /Pages
   /Kids [3 0 R 8 0 R 11 0 R]   ← 子（Page または さらに Pages）
   /Count 3 >>                   ← 配下の総ページ数
endobj
```

- 中間ノード `/Type /Pages` は `/Kids` と `/Count` を持つ
- 葉ノード `/Type /Page` が実ページ
- 属性（MediaBox 等）は**親から継承**できる（子で省略すると親の値を使う）

```
Pages(Count=100)
 ├─ Pages(Count=50)
 │   ├─ Page …
 │   └─ …
 └─ Pages(Count=50)
     └─ …
```

## Page（ページ）

1 枚のページ。docx の「1 つの段落ブロック」ではなく「1 枚の紙」に相当。

```
3 0 obj
<< /Type /Page
   /Parent 2 0 R
   /MediaBox [0 0 612 792]        ← 用紙サイズ（下記）
   /Contents 4 0 R                ← 描画命令（単一 or 配列）
   /Resources << /Font << /F1 5 0 R >>
                 /XObject << /Im1 9 0 R >> >>  ← 使うフォント・画像など
   /Rotate 0                      ← 表示回転（0/90/180/270）
   /Annots [15 0 R 16 0 R] >>     ← 注釈・リンク（§structure/05）
endobj
```

### MediaBox と各種ボックス

`/MediaBox [x0 y0 x1 y1]` は**ポイント単位**（1pt = 1/72 inch）。座標原点は**左下**。

| ボックス | 意味 |
|---|---|
| `/MediaBox` | 用紙の物理サイズ（必須） |
| `/CropBox` | 表示・印刷でクリップされる領域 |
| `/BleedBox` / `/TrimBox` / `/ArtBox` | 印刷（裁ち落とし・仕上がり）用 |

| 用紙 | MediaBox (pt) |
|---|---|
| US Letter | `[0 0 612 792]` |
| A4 | `[0 0 595 842]` |
| A3 | `[0 0 842 1191]` |
| Legal | `[0 0 612 1008]` |

> 📐 **座標系の注意**: PDF の原点は**左下**、y 軸は**上向き**（数学と同じ）。
> 画面・多くの GUI（原点左上・y 下向き）とは上下が逆。テキスト位置 `Td 72 700` の
> `700` は「下から 700pt」の意味。レンダリングや抽出で座標を扱うとき混乱しやすい。

### Contents（描画命令）

```
/Contents 4 0 R                   単一ストリーム
/Contents [4 0 R 6 0 R 7 0 R]     複数ストリーム（連結して 1 ページ分として解釈）
```

このストリームの中身（`BT … Tj … ET` などの演算子列）が実際の描画。
→ [`../structure/01-content-streams.md`](../structure/01-content-streams.md) 以降で詳説。

### Resources（リソース辞書）

ページが参照するフォント・画像・色空間などの**名前 → オブジェクト**対応表。

```
/Resources
<< /Font     << /F1 5 0 R /F2 6 0 R >>       コンテンツ内の /F1 が指す実フォント
   /XObject  << /Im1 9 0 R >>                画像・フォーム XObject
   /ExtGState << /GS1 10 0 R >>              透明度など拡張グラフィックス状態
   /ColorSpace << /CS1 11 0 R >> >>
```

コンテンツストリーム内で `/F1 24 Tf`（フォント F1 を 24pt で選択）と書いたときの `/F1` は、
この Resources の `/Font` で実フォントオブジェクトに解決されます。

## 文書情報 (Info) とメタデータ

trailer の `/Info` が指す辞書に、docx の `core.xml` 相当のメタデータがあります。

```
7 0 obj
<< /Title (四半期レポート)
   /Author (Jane Smith)
   /Subject (FY2026)
   /Keywords (finance, report)
   /Creator (Microsoft Word)      作成アプリ
   /Producer (Acme PDF Library)   PDF 変換エンジン
   /CreationDate (D:20260629090000Z)
   /ModDate (D:20260630120000Z) >>
endobj
```

- 日付は `D:YYYYMMDDHHmmSS` 形式
- PDF 2.0 以降は XMP メタデータ（`/Metadata`、XML）が正式。両方持つ PDF もある

> 💡 **テキスト抽出の第一歩**: 本文抽出は難しくても、この `/Info` 辞書からタイトル・作成者・
> ページ数（Page Tree の `/Count`）を取るのは比較的容易。プレビューの「情報パネル」なら
> ここだけでも実装価値がある（ただし xref/オブジェクトストリーム圧縮があると、これらの取得にも
> フィルタ展開が要る）。

## ここまでが「PDF 自体の仕様」

- 概要 → [`01`](./01-pdf-overview.md)
- 4 部構成 → [`02`](./02-file-structure.md)
- オブジェクト → [`03`](./03-objects.md)
- xref/trailer → [`04`](./04-xref-and-trailer.md)
- 文書構造 → 本ファイル

次は、ページの中身（描画命令）がどう書かれるか → [`../structure/01-content-streams.md`](../structure/01-content-streams.md)
