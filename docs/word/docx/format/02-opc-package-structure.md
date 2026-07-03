# 02. OPC パッケージ構造 — ZIP の中身

`.docx` は **OPC (Open Packaging Conventions)** という規約に従った ZIP パッケージです。
OPC は docx / xlsx / pptx で共通なので、ここを理解すると 3 形式すべてに効きます。

## 用語: パッケージ と パート

- **パッケージ (package)** = ZIP アーカイブ全体 = `.docx` ファイルそのもの
- **パート (part)** = パッケージ内の 1 ファイル（`word/document.xml` など）。各パートは
  ZIP 内のパス（**パート名**）で識別される

## 全体像

典型的な docx を展開すると次のようになります（★ = 特に重要）。

```
sample.docx
│
├── [Content_Types].xml         ★ 各パートの種類(MIMEタイプ)を宣言。ルート直下・必須
│
├── _rels/
│   └── .rels                   ★ パッケージ起点のリレーションシップ
│
├── docProps/                     文書メタデータ
│   ├── core.xml                    タイトル・作成者・作成日時（Dublin Core）
│   ├── app.xml                     アプリ名・総ページ数・単語数など
│   └── custom.xml                  ユーザー定義プロパティ（任意）
│
└── word/                         WordprocessingML 本体
    ├── document.xml            ★ 本文（メインパート）
    ├── _rels/
    │   └── document.xml.rels   ★ document.xml からの参照定義
    ├── styles.xml                 スタイル定義
    ├── numbering.xml              箇条書き・番号定義
    ├── settings.xml               文書設定（既定タブ幅・互換オプション等）
    ├── webSettings.xml            HTML 保存向け設定
    ├── fontTable.xml              使用フォント一覧
    ├── theme/
    │   └── theme1.xml             配色・フォントスキーム
    ├── media/                     埋め込みメディア
    │   ├── image1.png
    │   └── image2.jpeg
    ├── header1.xml                ヘッダー（存在する場合）
    └── footer1.xml                フッター（存在する場合）
```

> 必須なのは実質 `[Content_Types].xml` / `_rels/.rels` / `word/document.xml`（と、そこから辿れる rels）だけ。
> `styles.xml` などが無くても文書としては成立します（Word が既定値で補う）。

## [Content_Types].xml — パートの種類を宣言する

ZIP には「このファイルは何者か」という情報がありません。OPC ではそれを
**ルート直下の `[Content_Types].xml`** が一元管理します。**これが無いと正しい docx として扱われません。**

宣言方法は 2 通り:

```xml
<?xml version="1.0" encoding="UTF-8" standalone="yes"?>
<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types">

  <!-- (A) Default: 拡張子ごとの既定タイプ -->
  <Default Extension="rels"
           ContentType="application/vnd.openxmlformats-package.relationships+xml"/>
  <Default Extension="xml"  ContentType="application/xml"/>
  <Default Extension="png"  ContentType="image/png"/>

  <!-- (B) Override: 個別パートのタイプ（Default より優先） -->
  <Override PartName="/word/document.xml"
            ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/>
  <Override PartName="/word/styles.xml"
            ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.styles+xml"/>
  <Override PartName="/docProps/core.xml"
            ContentType="application/vnd.openxmlformats-package.core-properties+xml"/>
</Types>
```

- **Default**: 「`.png` は全部 image/png」のように拡張子で一括指定
- **Override**: 「`/word/document.xml` はこの特殊タイプ」のように個別指定（Default に優先）
- PartName は**必ず先頭 `/`** から始まる絶対パス表記

### docx を代表する Content Type

本文パートの content type がフォーマットの実体を表します。

```
application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml
```

パッケージ全体（`.docx` ファイル）としての MIME タイプは:

```
application/vnd.openxmlformats-officedocument.wordprocessingml.document
```

## docProps（メタデータ）

### core.xml — 標準メタデータ

```xml
<cp:coreProperties
    xmlns:cp="http://schemas.openxmlformats.org/package/2006/metadata/core-properties"
    xmlns:dc="http://purl.org/dc/elements/1.1/"
    xmlns:dcterms="http://purl.org/dc/terms/">
  <dc:title>四半期レポート</dc:title>
  <dc:creator>Jane Smith</dc:creator>
  <cp:lastModifiedBy>Tom Walters</cp:lastModifiedBy>
  <dcterms:created xsi:type="dcterms:W3CDTF">2026-06-29T09:00:00Z</dcterms:created>
  <dcterms:modified xsi:type="dcterms:W3CDTF">2026-06-30T12:00:00Z</dcterms:modified>
</cp:coreProperties>
```

タイトル・作成者などは **Dublin Core (`dc:`)** 語彙を借用しています。

### app.xml — アプリケーション由来の情報

総ページ数・単語数・文字数・作成アプリ名・会社名などが入ります（`Pages`, `Words`, `Application` など）。
これらは Word が保存時に計算して埋めるキャッシュ的な値で、必ずしも本文と厳密同期しているとは限りません。

## パーサ実装上の勘所

本実装のように「本文テキストだけ抜き出したい」場合、実は必要な手順は最小です。

1. ZIP として開く
2. パート名 `word/document.xml` を探して読む
3. その XML をパースする

`[Content_Types].xml` や rels を読まなくても本文は取れます（メインパートのパス名が事実上固定だから）。
ただし **画像を解決したい**、**スタイル名を実際のフォーマットに解決したい** といった段階になると
rels / styles.xml が必要になります。

> 💡 Windows で自作 ZIP を作ると、パート名の区切りが `\`（バックスラッシュ）になり
> `word\document.xml` として格納されることがあります。OPC 仕様上の区切りは `/` です。
> 本実装ではこの差異を吸収するため、パート名を比較する前に `\` → `/` に正規化しています
> （`backend/converter/docx.go` 参照）。

## 次に読むべきもの

- パーツ同士の参照の仕組み → [`03-relationships.md`](./03-relationships.md)
