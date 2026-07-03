# PowerPoint

Microsoft PowerPoint のファイル形式 `.pptx` (Office Open XML / PresentationML) に関するドキュメント置き場です。

> ⬜ **未整備**（プレビュー実装が PowerPoint に着手した段階で詳細を追加します）

## 概要（先取りメモ）

`.pptx` も **OOXML** ファミリで、ZIP + XML パートという基本構造は `.docx` / `.xlsx` と共通です。
[`../word/docx/format/`](../word/docx/format/) の OPC / Content Types / Relationships の知識が流用できます。

```
sample.pptx  (ZIP)
├── [Content_Types].xml
├── _rels/.rels
├── docProps/
│   ├── core.xml
│   └── app.xml
└── ppt/
    ├── presentation.xml          ← ★プレゼン全体（スライド一覧・サイズ）
    ├── slides/
    │   ├── slide1.xml            ← ★各スライドの内容
    │   └── slide2.xml
    ├── slideLayouts/             ← レイアウト（タイトル+本文など）
    ├── slideMasters/             ← マスタースライド
    ├── theme/theme1.xml
    ├── media/                    ← 画像・動画
    └── _rels/
        └── presentation.xml.rels ← presentation から各スライドへの参照
```

### 押さえどころ

- **3 層のテンプレート継承**: `slide` → `slideLayout` → `slideMaster` の順にプロパティを継承する。
  背景やプレースホルダの既定値はマスター/レイアウト側にあるため、スライド単体を読むだけでは
  最終的な見た目が決まらない。
- **DrawingML が主役**: PowerPoint はテキストも図形 (`p:sp` = shape) の中に入る。
  本文は `a:p` / `a:r` / `a:t`（DrawingML の段落・ラン・テキスト）で表現される。
  Word の `w:p` / `w:r` / `w:t` と概念は似ているが名前空間が `a:`（DrawingML）である点に注意。
- **スライドの順序**: `presentation.xml` のリレーションシップ順で決まる。

### Go ライブラリ

- **[`unidoc/unioffice`](https://github.com/unidoc/unioffice)**: pptx にも対応（AGPL / 商用）
- 標準ライブラリ (`archive/zip` + `encoding/xml`) での自前パースも Word 同様に可能
