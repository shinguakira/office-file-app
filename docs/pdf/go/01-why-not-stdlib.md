# 01. なぜ標準ライブラリだけでは扱えないか

docx プレビュー（[../../word/docx/go/01-standard-library-approach.md](../../word/docx/go/01-standard-library-approach.md)）は
`archive/zip` + `encoding/xml` の**標準ライブラリ 2 つ**だけで実装できました。
PDF で同じことをしようとすると壁が連続します。その壁を具体的に見ます。

## docx が簡単だった理由（対比の起点）

```
docx: []byte → archive/zip で開く → word/document.xml を読む → encoding/xml でパース → 完了
```

- コンテナ = ZIP → **標準の `archive/zip`** で開ける
- 内容 = XML → **標準の `encoding/xml`** で読める
- テキスト = `w:t` の中身をそのまま → 追加処理ほぼ不要
- 依存ゼロで成立

## PDF で立ちはだかる壁

### 壁① xref/オブジェクトが圧縮されている

現代の PDF（PDF 1.5+）は xref テーブルとオブジェクトが **FlateDecode 圧縮されたストリーム**
（xref ストリーム・オブジェクトストリーム）になっている（[../format/04](../format/04-xref-and-trailer.md)）。

- 素朴に「`obj`…`endobj` を正規表現で拾う」方式は、圧縮ストリーム内のオブジェクトを取りこぼす
- xref ストリームを解釈しないと、そもそもオブジェクトの位置が分からない

→ **PDF 全体を正しく列挙するだけで、xref ストリーム + オブジェクトストリームの
展開・解釈が必須**。

### 壁② 圧縮フィルタが標準に無いものだらけ

| フィルタ | Go 標準で扱えるか |
|---|---|
| `FlateDecode` | ✅ `compress/zlib` / `compress/flate` |
| `LZWDecode` | ⚠️ `compress/lzw` はあるが PDF 変種と差異あり |
| `ASCII85Decode` / `ASCIIHexDecode` | ⚠️ `encoding/ascii85` はあるが PDF 仕様に合わせる要 |
| `DCTDecode`(JPEG) | △ `image/jpeg` でデコードは可能だが画像として扱う設計が要る |
| `CCITTFaxDecode` | ❌ 標準に無い |
| `JBIG2Decode` | ❌ 標準に無い |
| `JPXDecode`(JPEG2000) | ❌ 標準に無い |

→ テキストや画像を取り出すだけでも、標準に無いフィルタを自前実装する羽目になる。

### 壁③ フォント・エンコーディングの解決

`(Hello)` の各バイトが何の文字かは、フォント辞書・エンコーディング・`ToUnicode` CMap・
CID マッピングを解決して初めて分かる（[../structure/03](../structure/03-fonts-and-encoding.md)）。

- `Identity-H` + CID フォント（日本語）では 2 バイト → CID → Unicode の 2 段変換
- `ToUnicode` CMap（独自ミニ言語）のパースが要る
- これを外すと抽出結果が文字化け

### 壁④ 暗号化

`/Encrypt` があると文字列・ストリームが RC4/AES で暗号化されている（[../format/04](../format/04-xref-and-trailer.md)）。

- `crypto/rc4` `crypto/aes` は標準にあるが、**鍵導出（パスワード → 暗号鍵）の PDF 独自手順**や
  オブジェクトごとの鍵計算を実装する必要がある
- これを実装しないと暗号化 PDF は 1 文字も読めない

### 壁⑤ コンテンツストリームの解釈

テキスト位置・空白・読み順を復元するには、コンテンツストリームの**演算子インタプリタ**
（`BT/ET`, `Tj/TJ`, `Td/Tm`, `q/Q`, `cm`…）を書き、テキスト行列を追跡し、`TJ` の数値から
空白を推測する必要がある（[../structure/02](../structure/02-text-and-extraction.md)）。

### 壁⑥ 描画（ラスタライズ）は別次元

ページを画像にするには、上記すべてに加えて**フォントのグリフを実際に描くラスタライザ**
（Type1/CFF/TrueType のアウトライン解釈 + アンチエイリアス）が要る。
これは純 Go では実質存在せず、**MuPDF/Poppler/Ghostscript 等の C 実装に頼る**のが現実。

## まとめ: 壁の一覧

| 壁 | docx | PDF |
|---|---|---|
| コンテナ展開 | `archive/zip` | xref/オブジェクトストリームの解釈が必要 |
| 圧縮 | ZIP 一括（透過） | フィルタ多数（標準外あり） |
| 文字コード | UTF-8 確定 | フォント/エンコーディング/`ToUnicode` 解決 |
| 暗号化 | なし | RC4/AES + 独自鍵導出 |
| 内容解釈 | XML タグ | 演算子インタプリタ |
| 画像化 | 不要（HTML 化） | フォントラスタライザ含む描画エンジン |

## 結論

「PDF を自前で完全対応する」= **PDF ライブラリを 1 本書く**に等しい。
だから Go では:

- **読み取り・抽出・加工** → `pdfcpu` / `ledongthuc/pdf` / `unipdf` 等のライブラリ
- **描画・画像化** → `go-fitz`(MuPDF) や Poppler を exec
- **見た目プレビュー** → そもそも自前描画せず**ブラウザ/PDF.js に委ねる**

のいずれかを選ぶ。docx のような「標準ライブラリだけの自作」は PDF では非現実的。

> ただし「タイトル・作者・ページ数だけ欲しい」「単純な（非圧縮・非暗号）PDF のテキストだけ」
> といった**限定用途**なら、軽量ライブラリや最小限の自前パースでも足りることはある。
> 用途を絞れるかがカギ。

## 次に読むべきもの

- ライブラリ比較 → [`02-library-comparison.md`](./02-library-comparison.md)
