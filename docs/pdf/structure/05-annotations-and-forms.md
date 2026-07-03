# 05. 注釈・リンク・フォーム

ページ本体の描画とは**別レイヤー**で乗る対話的要素。ハイパーリンク・注釈・入力フォームは
すべて **注釈 (Annotation)** として `/Annots` に置かれます。

## 注釈 (Annotation)

ページ辞書の `/Annots` 配列に、注釈オブジェクトを並べます。

```
3 0 obj
<< /Type /Page … /Annots [15 0 R 16 0 R] >>
endobj

15 0 obj
<< /Type /Annot /Subtype /Link
   /Rect [72 700 200 720]         注釈の矩形領域（左下x 左下y 右上x 右上y）
   /Border [0 0 0]                枠線（ここでは非表示）
   /A << /S /URI /URI (https://example.com) >> >>   アクション
endobj
```

`/Rect` はページ上の当たり判定領域（座標は左下原点、pt）。

## 主な注釈タイプ (Subtype)

| Subtype | 意味 |
|---|---|
| `/Link` | ハイパーリンク / ページ内ジャンプ |
| `/Text` | 付箋（ノート） |
| `/Highlight` `/Underline` `/StrikeOut` | 蛍光ペン・下線・取り消し線マークアップ |
| `/FreeText` | 直接テキスト注釈 |
| `/Widget` | **フォームフィールド**の外観（下記） |
| `/Popup` | 注釈のポップアップ |
| `/Stamp` | スタンプ |

## ハイパーリンク

Web リンクは `/Link` 注釈 + **URI アクション**。

```
<< /Type /Annot /Subtype /Link
   /Rect [72 650 300 668]
   /A << /S /URI /URI (https://example.com) >> >>
```

文書内ジャンプは **宛先 (Destination)**:

```
<< /Type /Annot /Subtype /Link
   /Rect [ … ]
   /Dest [8 0 R /XYZ 100 700 0] >>    ページ 8 0 R の座標(100,700)へ
```

> 💡 docx ではハイパーリンクは本文 XML + rels に埋まっていた。PDF では**本文（描画）とは
> 完全に分離**し、`/Annots` の矩形領域として乗る。だから「リンクテキスト」と「リンク先」は
> 別々に管理され、抽出時は Rect 領域とその下の描画テキストを突き合わせる必要がある。

## アクション (Action)

`/A` に入る `/S`（サブタイプ）でリンクの動作が決まる。

| `/S` | 動作 |
|---|---|
| `/URI` | Web URL を開く |
| `/GoTo` | 同一文書内の宛先へ |
| `/GoToR` | 別 PDF ファイルの宛先へ |
| `/Launch` | 外部アプリ・ファイル起動（セキュリティ注意） |
| `/JavaScript` | PDF 内 JavaScript 実行（セキュリティ注意） |

> ⚠️ **セキュリティ**: `/Launch` や `/JavaScript` アクションは悪用され得る（マルウェアの常套）。
> PDF を処理・表示するシステムでは、これらのアクションの扱いに注意（無効化・警告）。

## フォーム（AcroForm）

入力可能な PDF フォームは、カタログの `/AcroForm` + 各フィールドの `/Widget` 注釈で構成。

```
1 0 obj
<< /Type /Catalog /Pages 2 0 R
   /AcroForm << /Fields [20 0 R 21 0 R] /NeedAppearances true >> >>
endobj

20 0 obj
<< /Type /Annot /Subtype /Widget      Widget = フィールドの外観
   /FT /Tx                            フィールド型: Text
   /T (username)                      フィールド名
   /V (初期値)                        値
   /Rect [100 600 300 620] /P 3 0 R >>
endobj
```

| `/FT` | フィールド型 |
|---|---|
| `/Tx` | テキスト入力 |
| `/Btn` | ボタン / チェックボックス / ラジオ |
| `/Ch` | コンボボックス / リスト |
| `/Sig` | 電子署名フィールド |

- フィールド値 `/V` を読めば入力内容を抽出でき、書き換えれば**フォーム自動入力**ができる
- `pdfcpu` や `unipdf` はフォーム読み書きに対応（[../go/03](../go/03-library-catalog.md)）

### XFA フォーム（補足）

Adobe 独自の **XFA (XML Forms Architecture)** を持つ PDF もある（`/AcroForm` 内 `/XFA`）。
中身は XML だが、AcroForm とは別系統で複雑。**PDF 2.0 では非推奨**。新規で扱うことは稀。

## 論理構造ツリー（タグ付き PDF・補足）

アクセシビリティや高品質なテキスト抽出のための **論理構造** は、カタログの
`/StructTreeRoot` にツリーとして持つ（[format/05](../format/05-document-structure.md)）。

```
/StructTreeRoot → /Document
                    ├─ /H1  「見出し」
                    ├─ /P   「段落」
                    └─ /Table → /TR → /TD …
```

- ここまであれば docx 並みに「見出し・段落・表」の意味が取れる
- しかし**任意**であり、世の大半の PDF は持たない。持たせるのは PDF/UA 対応時など限定的

## ここまでが「PDF 内容・描画の仕様」

- コンテンツストリーム → [`01`](./01-content-streams.md)
- テキストと抽出 → [`02`](./02-text-and-extraction.md)
- フォント → [`03`](./03-fonts-and-encoding.md)
- グラフィックス・画像 → [`04`](./04-graphics-and-images.md)
- 注釈・フォーム → 本ファイル

Go での実装・ライブラリ選定は → [`../go/`](../go/)
