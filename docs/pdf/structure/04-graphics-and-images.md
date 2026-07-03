# 04. グラフィックスと画像

テキスト以外の描画 — 線・図形・色・画像。表や罫線、ロゴ、写真がどう表現されるか。

## パスと図形

図形は「パスを構築 → 描画演算子で確定」の 2 段（[01](./01-content-streams.md) の再掲）。

```
150 400 m              moveto
400 400 l              lineto
400 250 l
150 250 l
h                      閉じる
S                      ストローク（枠線）
```

| パス構築 | 意味 |
|---|---|
| `x y m` | ペン移動 (moveto) |
| `x y l` | 直線 (lineto) |
| `x1 y1 x2 y2 x3 y3 c` | 3 次ベジエ曲線 |
| `x y w h re` | 矩形 (rectangle) |
| `h` | パスを閉じる |

> 💡 **PDF に「表 (table)」という概念は無い**。docx の `w:tbl` に相当するものは無く、
> 表は「罫線（線分・矩形）の集合 + セル位置に置かれたテキスト」でしかない。
> だから PDF から表構造を復元するのは、線とテキストの座標解析という難問になる。

## 色空間と色指定

```
1 0 0 rg          塗り色 = RGB(1,0,0) = 赤   (小文字 = 塗り / fill)
0 0 1 RG          ストローク色 = 青          (大文字 = ストローク / stroke)
0.5 g             塗り = グレー 0.5
0 1 1 0 k         塗り = CMYK
```

| 演算子 | 色空間 | 値 |
|---|---|---|
| `g` / `G` | DeviceGray | 0–1 の 1 値 |
| `rg` / `RG` | DeviceRGB | R G B（各 0–1） |
| `k` / `K` | DeviceCMYK | C M Y K（各 0–1） |
| `cs` / `CS` + `sc`/`scn` | 名前付き色空間 | ICCBased・Separation・Indexed 等 |

- 小文字 = **塗り (nonstroking)**、大文字 = **ストローク (stroking)**
- 値は 0–1 正規化（0–255 ではない）

## 画像（Image XObject）

画像は **XObject（外部オブジェクト）** としてストリームで持ち、`Do` 演算子で配置します。

```
9 0 obj
<< /Type /XObject /Subtype /Image
   /Width 800 /Height 600
   /ColorSpace /DeviceRGB
   /BitsPerComponent 8
   /Filter /DCTDecode          ← JPEG 圧縮
   /Length … >>
stream
…JPEG バイト列…
endstream
endobj
```

ページ側での配置:

```
q
  200 0 0 150 100 500 cm    画像を 200×150 に拡大し (100,500) に配置（cm 行列）
  /Im1 Do                   Resources の /XObject /Im1 を描画
Q
```

- **画像の実サイズは cm 行列で決まる**（画像自体は単位正方形 1×1 に描かれ、cm でスケール）
- `/Filter` が画像の圧縮方式（`DCTDecode`=JPEG、`CCITTFaxDecode`=白黒、`JPXDecode`=JPEG2000 等）
- スキャン PDF は「ページ全面にこの Image XObject を 1 枚置いただけ」のことが多い

### 画像の抽出

`/Subtype /Image` のストリームを取り出し、`/Filter` に応じてデコードすれば画像を得られる。

| Filter | 取り出し方 |
|---|---|
| `DCTDecode` | ストリームがそのまま JPEG ファイル |
| `JPXDecode` | JPEG2000 |
| `FlateDecode` + `/ColorSpace` | 生ピクセル（自分で画像化が必要） |
| `CCITTFaxDecode` | TIFF 相当のヘッダを付けて復元 |

## Form XObject（再利用可能な描画）

`/Subtype /Form` は「コンテンツストリームの断片」を部品化したもの。ヘッダ/フッタや
繰り返しロゴなど、複数ページで使い回す描画を 1 オブジェクトにまとめる。

```
12 0 obj
<< /Type /XObject /Subtype /Form /BBox [0 0 200 100] /Resources … /Length … >>
stream
… 通常のコンテンツ演算子（BT…ET, パス等）…
endstream
endobj
```

`/Im1 Do` と同様に `/Fm1 Do` で呼び出す。Form XObject の中にまたテキストや画像が入る
（入れ子になる）。

## インライン画像 (BI / ID / EI)

小さな画像はストリームにせずコンテンツ内に直接埋める。

```
BI                          Begin Image
  /W 4 /H 4 /CS /RGB /BPC 8
ID                          Image Data
…生バイト…
EI                          End Image
```

## Go/レンダリングへの含意

- **図形・色**の解釈は比較的素直（演算子を評価するだけ）
- **画像抽出**はフィルタ対応が要る（JPEG は楽、CCITT/JBIG2/JPX は面倒）
- **ページ全体をピクセルに描く（ラスタライズ）**にはフォントラスタライザ＋全演算子＋
  全フィルタが要り、純 Go では現実的でない → MuPDF/Poppler に委ねる（[../go/03](../go/03-library-catalog.md)）

## 次に読むべきもの

- 注釈・リンク・フォーム → [`05-annotations-and-forms.md`](./05-annotations-and-forms.md)
