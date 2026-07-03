# 03. リレーションシップ — パーツ同士の繋げ方

OPC ではパート同士を **直接パスで参照しません**。代わりに **リレーションシップ (relationship)** という
間接参照の層を挟みます。「なぜ画像パスが本文 XML に書いていないのか？」の答えがこれです。

## 基本の考え方

- あるパートが他のパートを参照するとき、参照元パートに対応する **`.rels` ファイル** を用意する
- 本文中では実パスではなく **リレーションシップ ID (`r:id="rId5"`)** で参照する
- ID → 実パスの対応表が `.rels` にある

```
document.xml が image1.png を参照する流れ:

  word/document.xml
    <a:blip r:embed="rId7"/>           ← ID で参照
        │
        ↓ 解決
  word/_rels/document.xml.rels
    <Relationship Id="rId7" Target="media/image1.png" .../>
        │
        ↓
  word/media/image1.png               ← 実体
```

## .rels ファイルの場所のルール

パート `X` のリレーションシップは、`X` と同じディレクトリの **`_rels/` サブフォルダ**に、
`X` のファイル名 + `.rels` という名前で置きます。

| 参照元パート | 対応する rels ファイル |
|---|---|
| パッケージ全体（起点） | `/_rels/.rels` |
| `/word/document.xml` | `/word/_rels/document.xml.rels` |
| `/word/header1.xml` | `/word/_rels/header1.xml.rels` |

## パッケージ起点: /_rels/.rels

パッケージを開いて最初に読むべきファイル。「メイン文書はどれか」「メタデータはどこか」を指し示します。

```xml
<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1"
    Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"
    Target="word/document.xml"/>
  <Relationship Id="rId2"
    Type="http://schemas.openxmlformats.org/package/2006/relationships/metadata/core-properties"
    Target="docProps/core.xml"/>
  <Relationship Id="rId3"
    Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/extended-properties"
    Target="docProps/app.xml"/>
</Relationships>
```

> 厳密には「本文パートは `word/document.xml` に決め打ち」ではなく、
> **`.rels` の `officeDocument` タイプが指す先が本文**です。
> 実務上ほぼ `word/document.xml` ですが、規約上は rels 経由で辿るのが正しい作法。

## 本文のリレーションシップ: word/_rels/document.xml.rels

`document.xml` が使う画像・ハイパーリンク・ヘッダー・スタイル等への参照をまとめます。

```xml
<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">
  <Relationship Id="rId1" Type=".../styles"      Target="styles.xml"/>
  <Relationship Id="rId2" Type=".../numbering"   Target="numbering.xml"/>
  <Relationship Id="rId7" Type=".../image"       Target="media/image1.png"/>
  <Relationship Id="rId8" Type=".../hyperlink"
                Target="https://example.com" TargetMode="External"/>
</Relationships>
```

- `Target` は rels ファイルからの **相対パス**（`document.xml.rels` は `word/` にあるので
  `styles.xml` は `word/styles.xml` を指す）
- `TargetMode="External"` は**パッケージ外**への参照（外部 URL 等）。省略時は `Internal`

## Relationship の 3 要素

| 属性 | 役割 |
|---|---|
| **Id** | パート内から参照するためのキー（`rId7` 等）。そのパートのスコープ内で一意 |
| **Type** | 関係の種類を表す URI（画像なのかスタイルなのかハイパーリンクなのか） |
| **Target** | 参照先。相対パス、または External の場合は URL |

## 本文中での参照のされ方（例: 画像）

```xml
<w:r>
  <w:drawing>
    <wp:inline>
      <a:graphic>
        <a:graphicData uri=".../picture">
          <pic:pic>
            <pic:blipFill>
              <a:blip r:embed="rId7"/>   <!-- ← rId7 = media/image1.png -->
            </pic:blipFill>
          </pic:pic>
        </a:graphicData>
      </a:graphic>
    </wp:inline>
  </w:drawing>
</w:r>
```

`r:embed="rId7"` の `r:` は relationships 名前空間
（`http://schemas.openxmlformats.org/officeDocument/2006/relationships`）。
ハイパーリンクなら `<w:hyperlink r:id="rId8">` のように `r:id` を使います。

## なぜこんな間接参照にするのか

1. **リネーム耐性**: 画像ファイル名を変えても、rels の Target を直せば本文 XML は無変更で済む
2. **外部/内部の統一的扱い**: 埋め込み画像も外部 URL も同じ「リレーションシップ」として扱える
3. **重複排除**: 同じ画像を複数箇所で使っても、1 つの Target を複数の本文箇所が同じ rId で参照できる
4. **パッケージの自己完結性**: パート間の依存が rels に集約され、依存関係を機械的に辿れる

## パーサ実装上の勘所

- **本文テキストだけ**なら rels は不要（本実装は読んでいない）
- **画像を表示したい**なら `document.xml.rels` を読み、`r:embed` の ID → `media/xxx` を解決し、
  ZIP からそのバイト列を取り出して `data:` URI 等で埋め込む
- **ハイパーリンク**を復元したいなら `r:id` → External Target(URL) を解決する

## 次に読むべきもの

- 単位系（画像サイズ EMU など） → [`04-units-and-measurements.md`](./04-units-and-measurements.md)
- 本文 XML の全体像 → [`../xml-structure/01-wordprocessingml-overview.md`](../xml-structure/01-wordprocessingml-overview.md)
