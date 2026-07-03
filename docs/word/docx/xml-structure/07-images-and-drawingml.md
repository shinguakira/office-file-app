# 07. 画像・図形（w:drawing / DrawingML）

画像は WordprocessingML 単独では完結せず、**DrawingML**（`a:` 名前空間）と
**リレーションシップ**が絡む、docx で最も名前空間が入り乱れる箇所です。

## 3 者の連携

```
① w:drawing （本文・Word 側の配置情報）
     └─ ② DrawingML a:blip r:embed="rId7" （画像の参照）
              └─ ③ rels で rId7 → media/image1.png を解決
                       └─ ZIP 内の実バイト列
```

- **①**: 画像を「文中のどこに、どのサイズで置くか」（Word の配置）
- **②**: 「どの画像リソースか」を rId で示す（DrawingML）
- **③**: rId を実ファイルに解決（[`../format/03-relationships.md`](../format/03-relationships.md)）

## インライン画像の XML（フルパス）

```xml
<w:r>
  <w:drawing>
    <wp:inline distT="0" distB="0" distL="0" distR="0">
      <wp:extent cx="5486400" cy="3200400"/>   <!-- 表示サイズ(EMU): 6in × 3.5in -->
      <wp:docPr id="1" name="Picture 1" descr="代替テキスト"/>
      <a:graphic xmlns:a="http://schemas.openxmlformats.org/drawingml/2006/main">
        <a:graphicData uri="http://schemas.openxmlformats.org/drawingml/2006/picture">
          <pic:pic xmlns:pic="http://schemas.openxmlformats.org/drawingml/2006/picture">
            <pic:nvPicPr>
              <pic:cNvPr id="0" name="image1.png" descr="代替テキスト"/>
              <pic:cNvPicPr/>
            </pic:nvPicPr>
            <pic:blipFill>
              <a:blip r:embed="rId7"/>          <!-- ★ここが画像への参照 -->
              <a:stretch><a:fillRect/></a:stretch>
            </pic:blipFill>
            <pic:spPr>
              <a:xfrm>
                <a:off x="0" y="0"/>
                <a:ext cx="5486400" cy="3200400"/>
              </a:xfrm>
              <a:prstGeom prst="rect"><a:avLst/></a:prstGeom>
            </pic:spPr>
          </pic:pic>
        </a:graphicData>
      </a:graphic>
    </wp:inline>
  </w:drawing>
</w:r>
```

長いですが、変換に必要な情報は実質 3 つだけ:

| 欲しい情報 | どこ |
|---|---|
| 画像の実体 | `a:blip/@r:embed` → rels → `media/xxx` |
| 表示サイズ | `wp:extent/@cx @cy`（EMU） |
| 代替テキスト | `wp:docPr/@descr` |

## インライン vs フローティング

| 種類 | 要素 | 挙動 |
|---|---|---|
| **インライン** | `wp:inline` | 文字と同じ流れに置かれる（1 文字のように振る舞う） |
| **フローティング** | `wp:anchor` | ページ上の絶対/相対位置に固定、文字が回り込む |

`wp:anchor` は位置指定（`wp:positionH` / `wp:positionV`）や回り込み（`wp:wrapSquare` 等）を持ち、
再現がかなり難しくなります。簡易プレビューではインラインだけ対応するのが現実的。

## 画像を HTML に出す実装手順

1. `w:drawing` を検出
2. 中の `a:blip/@r:embed`（rId）を取得
3. `word/_rels/document.xml.rels` で rId → `media/image1.png` を解決
4. ZIP からそのバイト列を読む
5. `data:` URI にして `<img>` に埋める:

```go
// 擬似コード
imgBytes := readZipPart(zr, "word/media/image1.png")
mime := "image/png" // 拡張子 or Content_Types から
dataURI := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(imgBytes)
// → <img src="{dataURI}" width="576" ...>
```

サイズは EMU → px 変換（`cx / 9525` @96dpi）。
単位は [`../format/04-units-and-measurements.md`](../format/04-units-and-measurements.md)。

## その他の DrawingML 要素

| 種類 | 要素 | 備考 |
|---|---|---|
| 図形（四角・円） | `wps:wsp` / `a:prstGeom` | プリセット形状 |
| テキストボックス | `wps:txbx` → 中に `w:txbxContent`（また段落！） | ネストが深い |
| グラフ | `c:chart`（別パート `word/charts/chart1.xml`） | 完全再現は困難 |
| SmartArt | `dgm:` (diagram) | 非常に複雑 |
| 旧 VML | `v:` (`w:pict`) | レガシー画像・図形。旧文書で稀に出る |

## 実装の割り切り

| レベル | 方針 |
|---|---|
| フル | インライン+フローティング、サイズ・回り込み・代替テキストまで再現 |
| 実用的 | **インライン画像のみ** rels 解決 → `data:` URI で `<img>` 化。サイズは extent 反映、alt は descr |
| 最小 | 画像は無視（またはプレースホルダ表示） |

> 💡 本実装 (`backend/converter/docx.go`) は現状 **画像未対応**（`w:drawing` を処理していない）。
> 画像対応を追加するなら「rels を読む」「`media/` をバイトで取り出す」「`data:` URI 化」の
> 3 点を足すことになります。テキスト・表・箇条書きに続く自然な拡張ポイントです。

## 次に読むべきもの

- ページ設定・セクション → [`08-sections-and-page-layout.md`](./08-sections-and-page-layout.md)
