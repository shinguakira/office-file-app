# 03. フォントとエンコーディング

「PDF のテキスト抽出が文字化けする」問題の核心。バイト値がどの文字（グリフ・Unicode）に
対応するかは、**フォントとエンコーディングの解決**で決まります。

## フォントの 2 大分類

| 分類 | Subtype | 文字数 | 用途 |
|---|---|---|---|
| **単純フォント (Simple)** | `Type1` / `TrueType` / `Type3` | 最大 256（1 バイト） | ラテン系 |
| **合成フォント (Composite)** | `Type0`（CID キー） | 多数（マルチバイト） | CJK・大規模文字集合 |

## 単純フォント

1 バイト = 1 グリフ。フォント辞書はこう:

```
5 0 obj
<< /Type /Font /Subtype /TrueType
   /BaseFont /Arial
   /FirstChar 32 /LastChar 255
   /Widths [ … 各文字幅 … ]
   /FontDescriptor 6 0 R
   /Encoding /WinAnsiEncoding >>     ← バイト → グリフ名の対応
endobj
```

### 標準 14 フォント (Standard 14)

埋め込み不要で必ず使える 14 種（PDF 1.x）。ビューアが持っている前提。

```
Helvetica / Helvetica-Bold / -Oblique / -BoldOblique
Times-Roman / -Bold / -Italic / -BoldItalic
Courier / -Bold / -Oblique / -BoldOblique
Symbol / ZapfDingbats
```

### エンコーディング（単純フォント）

`/Encoding` が「バイト値 → グリフ名」を決めます。

| エンコーディング | 内容 |
|---|---|
| `StandardEncoding` | Adobe 標準 |
| `WinAnsiEncoding` | Windows CP1252 相当（最頻出） |
| `MacRomanEncoding` | 旧 Mac |
| `/Differences` 付き | 一部コードだけ独自グリフ名に差し替え |

```
/Encoding << /BaseEncoding /WinAnsiEncoding
             /Differences [ 128 /Euro 130 /quotesinglbase … ] >>
```

## 合成フォント（Type0 / CID）— 日本語の要

CJK など 256 を超える文字は **Type0 フォント**（CID キー付き）。マルチバイトで、
`Type0` → `CIDFont`（子孫）という 2 段構造。

```
7 0 obj
<< /Type /Font /Subtype /Type0
   /BaseFont /HeiseiKakuGo-W5
   /Encoding /Identity-H          ← バイト列 → CID の写像（CMap）
   /DescendantFonts [8 0 R]
   /ToUnicode 9 0 R >>            ← CID → Unicode（抽出に必須）
endobj

8 0 obj
<< /Type /Font /Subtype /CIDFontType2
   /BaseFont /HeiseiKakuGo-W5
   /CIDSystemInfo << /Registry (Adobe) /Ordering (Japan1) /Supplement 6 >>
   /FontDescriptor 10 0 R
   /W [ … CID ごとの幅 … ] >>
endobj
```

- **CID (Character ID)**: フォント内のグリフ番号
- `/Encoding /Identity-H`: 「2 バイトをそのまま CID とみなす」よくある方式
- `/CIDSystemInfo`: 文字集合（`Adobe-Japan1` 等）

## ToUnicode CMap — 抽出品質を決める鍵

**バイト列（またはCID）→ Unicode** の対応表。これがあると、フォント内部のグリフ番号から
正しい Unicode 文字を復元でき、テキスト抽出・コピーが正しく動きます。

```
9 0 obj
<< /Length … >>
stream
/CIDInit /ProcSet findresource begin
…
beginbfchar
<0003> <0041>      ← コード 0x0003 は U+0041 'A'
<0004> <3042>      ← コード 0x0004 は U+3042 'あ'
endbfchar
…
endstream
endobj
```

| ToUnicode の状態 | テキスト抽出の結果 |
|---|---|
| あり・正しい | 正しく Unicode が取れる ✅ |
| **無い** | グリフ番号や誤った文字が出る（**文字化け**）❌ |
| サブセット化で壊れている | 一部だけ化ける |

> ⚠️ **抽出が文字化けする最大要因がこれ**。PDF は「表示さえ正しければよい」ので、
> `ToUnicode` は表示に不要 → 生成側が省くことがある。すると見た目は正常なのに
> コピペ・抽出すると意味不明な文字列になる。日本語 PDF で頻発。

## フォントの埋め込み

`/FontDescriptor` の `/FontFile*` にフォントプログラム本体を埋め込めます。

| キー | フォント形式 |
|---|---|
| `/FontFile` | Type1 |
| `/FontFile2` | TrueType |
| `/FontFile3` | CFF / OpenType |

- **サブセット埋め込み**: 使った文字のグリフだけ埋め込み、名前が `ABCDEF+Arial` のように
  6 文字プレフィックス付きになる（サイズ削減。PDF/A では全文字 or 使用文字の埋め込みが要件）
- 埋め込みが無いと、閲覧環境のフォントで代替表示され、見た目が変わりうる

## サブセット化とテキスト抽出の関係

サブセット化フォントは、グリフを詰め直して**独自のコード割り当て**を持つことが多い。
`ToUnicode` が無いと、そのコードが何の文字か復元不能 → 抽出不可。
「表示は完璧なのに 1 文字も正しく抽出できない PDF」はこのパターン。

## Go 実装への含意

- フォント辞書・エンコーディング・`ToUnicode` CMap・CID マッピングを解決するのは重労働
- これを正しくやるのが「PDF ライブラリ」の主要な仕事の一つ
- ライブラリでも `ToUnicode` が無い PDF の抽出は原理的に困難（ライブラリの限界ではなく PDF 側の欠落）

## 次に読むべきもの

- パス・色・画像 → [`04-graphics-and-images.md`](./04-graphics-and-images.md)
