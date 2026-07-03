# 03. オブジェクトモデル

PDF の body は **8 種類の基本オブジェクト**の組み合わせでできています。JSON の値の型に似た
「PDF の値の型」だと思うと理解が早いです。

## 8 つの基本オブジェクト型

| 型 | 記法 | 例 | JSON 相当 |
|---|---|---|---|
| **Boolean** | `true` / `false` | `true` | boolean |
| **Numeric** | 整数・実数 | `42`, `-3.14` | number |
| **String** | `(…)` または `<…>` | `(Hello)`, `<48656C6C6F>` | string |
| **Name** | `/` 始まり | `/Type`, `/Helvetica` | （キーや列挙値） |
| **Array** | `[ … ]` | `[0 0 612 792]` | array |
| **Dictionary** | `<< … >>` | `<< /Type /Page >>` | object |
| **Stream** | 辞書 + `stream…endstream` | （下記） | （大きなバイナリ） |
| **Null** | `null` | `null` | null |

### String の 2 表記

```
(This is a literal string)         リテラル文字列（丸括弧）
(改行やエスケープ \( \) \\ \n も可)
<48656C6C6F>                       16 進文字列（= "Hello"）
```

### Name

`/` で始まる**アトム**。辞書のキーや、`/Type` の値のような列挙に使う。
`#` で 16 進エスケープ可（`/A#20B` = "A B"）。

```
/Type  /Pages  /Font  /Helvetica  /F1
```

### Dictionary（最重要）

`<< キー 値 … >>`。キーは必ず Name。PDF のほぼすべての構造がこれ。

```
<< /Type /Page
   /Parent 2 0 R
   /MediaBox [0 0 612 792]
   /Contents 4 0 R >>
```

### Stream（バイナリデータの入れ物）

**辞書 + 生バイト列**。ページの描画命令・画像・埋め込みフォントなど「大きなデータ」はすべてストリーム。

```
4 0 obj
<< /Length 44 >>          ← ストリーム辞書（少なくとも /Length が要る）
stream
BT /F1 24 Tf 72 700 Td (Hello, World!) Tj ET
endstream
endobj
```

- `stream` キーワードの次の行からバイト列開始、`endstream` の直前まで
- `/Length` がバイト長
- 実データは多くの場合**圧縮**されている（次節）

## 間接オブジェクトと参照

### 直接オブジェクト vs 間接オブジェクト

- **直接オブジェクト**: 辞書や配列の中に値として直接書かれたもの（`/MediaBox [0 0 612 792]`）
- **間接オブジェクト**: `N G obj … endobj` で番号を付けて独立定義したもの。**参照で共有・再利用できる**

```
2 0 obj                    ← 間接オブジェクト（番号 2、世代 0）
<< /Type /Pages /Kids [3 0 R] /Count 1 >>
endobj
```

### 参照 (Reference): N G R

他の間接オブジェクトを指すには `N G R` と書く。

```
/Pages 2 0 R      ← 「object 2, generation 0」への参照
/Contents 4 0 R
/Kids [3 0 R 8 0 R 11 0 R]   ← 配列の要素が参照
```

これが OOXML の Relationships に相当する「参照の仕組み」。ただし PDF では**バイトオフセット**
（xref）で解決され、rels のようなパス名ではありません。

## ストリームの圧縮フィルタ

ストリームは `/Filter` で圧縮方式を指定します。**これがテキストエディタで PDF を開いても
中身が読めない主因**。

| フィルタ | 内容 | 用途 |
|---|---|---|
| **FlateDecode** | zlib/deflate（最頻出） | テキスト・一般データ |
| DCTDecode | JPEG | カラー画像 |
| CCITTFaxDecode | FAX 圧縮 | 白黒画像・スキャン |
| JBIG2Decode / JPXDecode | JBIG2 / JPEG2000 | 高圧縮画像 |
| LZWDecode | LZW | 旧形式 |
| ASCII85Decode / ASCIIHexDecode | ASCII 化 | バイナリの ASCII 表現 |
| RunLengthDecode | ランレングス | 単純圧縮 |

```
5 0 obj
<< /Length 312 /Filter /FlateDecode >>
stream
...zlib で圧縮されたバイト列（人間には読めない）...
endstream
endobj
```

複数フィルタを配列で連鎖適用することもある: `/Filter [/ASCII85Decode /FlateDecode]`。

> ⚠️ **Go 実装への含意**: `FlateDecode` は Go 標準の `compress/zlib` / `compress/flate` で
> 展開できるが、`DCTDecode`(JPEG) は `image/jpeg`、`CCITTFax`/`JBIG2`/`JPX` は標準にすら無い。
> 「PDF を自前で読む」には、この多様なフィルタ群への対応が最初の壁になる。
> だから PDF は docx のように標準ライブラリだけでは済まない（[go/01](../go/01-why-not-stdlib.md)）。

## オブジェクトの入れ子の実例

カタログからページ描画までの参照チェーン:

```
1 0 obj << /Type /Catalog /Pages 2 0 R >>          ルート
              │
2 0 obj << /Type /Pages /Kids [3 0 R] /Count 1 >>  ページツリー
              │
3 0 obj << /Type /Page /Contents 4 0 R
           /Resources << /Font << /F1 5 0 R >> >> > ページ
              │                        │
4 0 obj (コンテンツストリーム)          5 0 obj (フォント)
```

この階層構造は [`05-document-structure.md`](./05-document-structure.md) で詳説。

## 次に読むべきもの

- xref とトレーラの詳細（増分更新・xref ストリーム） → [`04-xref-and-trailer.md`](./04-xref-and-trailer.md)
