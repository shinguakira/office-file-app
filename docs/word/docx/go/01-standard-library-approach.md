# 01. 標準ライブラリ方式（archive/zip + encoding/xml）

外部依存なしで docx を読む方法。**本リポジトリの実装方式**であり、
[`backend/converter/docx.go`](../../../../backend/converter/docx.go) の解説を兼ねます。

## 全体の流れ

```
[]byte (アップロードされた docx)
   │ archive/zip で開く
   ▼
ZIP 内の "word/document.xml" を探す
   │ io.ReadAll で読む
   ▼
encoding/xml の Decoder でストリーミングパース
   │ StartElement / EndElement / CharData を状態機械で処理
   ▼
HTML 文字列を strings.Builder に組み立て
```

## ステップ 1: ZIP を開いて document.xml を取り出す

`archive/zip` は `io.ReaderAt` + サイズを要求するので、アップロードを一旦 `[]byte` に読み切ってから
`bytes.NewReader` で渡します。

```go
func ConvertDocxToHTML(r io.Reader) (string, error) {
    data, err := io.ReadAll(r)
    if err != nil {
        return "", fmt.Errorf("reading upload: %w", err)
    }

    zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
    if err != nil {
        return "", fmt.Errorf("not a valid .docx file (zip open failed): %w", err)
    }

    var docXML []byte
    for _, f := range zr.File {
        // Windows 生成の ZIP は "word\document.xml" のことがあるため区切りを正規化
        normalized := strings.ReplaceAll(f.Name, "\\", "/")
        if normalized == "word/document.xml" {
            rc, _ := f.Open()
            docXML, _ = io.ReadAll(rc)
            rc.Close()
            break
        }
    }
    if docXML == nil {
        return "", fmt.Errorf("word/document.xml not found — is this a .docx file?")
    }
    return parseDocument(bytes.NewReader(docXML))
}
```

> 📌 **実際に踏んだバグ**: PowerShell の `ZipFile.CreateFromDirectory` で作った docx は
> パート名が `word\document.xml`（バックスラッシュ）になり、`f.Name == "word/document.xml"`
> の等値比較が外れて「document.xml が見つからない」エラーになった。
> `strings.ReplaceAll(f.Name, "\\", "/")` で正規化して解決。OPC 仕様上の区切りは `/` なので
> 正規化する側が正しい。

## ステップ 2: ストリーミングパースの骨格

`xml.Decoder.Token()` でトークンを 1 個ずつ引き、種類で分岐します。
`Strict = false` にすると、名前空間や一部の緩さに寛容になり実文書で躓きにくくなります。

```go
func parseDocument(r io.Reader) (string, error) {
    p := &parser{}
    p.out.WriteString(`<div class="docx-preview">`)

    dec := xml.NewDecoder(r)
    dec.Strict = false

    for {
        tok, err := dec.Token()
        if err == io.EOF {
            break
        }
        if err != nil {
            continue // 壊れたトークンはスキップして続行
        }
        switch t := tok.(type) {
        case xml.StartElement:
            p.onStart(t)
        case xml.EndElement:
            p.onEnd(t)
        case xml.CharData:
            p.onChar(t)
        }
    }
    p.out.WriteString(`</div>`)
    return p.out.String(), nil
}
```

## ステップ 3: 状態を持つ（parser struct）

ストリーミングは「今どこにいるか」を自分で覚える必要があります。ネスト深度フラグと
現在のラン書式を構造体に持ちます。

```go
type parser struct {
    out strings.Builder

    // ネスト深度（"今 run の中か" 等の判定に使う）
    pDepth, pPrDepth, rDepth, rPrDepth, tDepth int
    tblDepth, trDepth, tcDepth                 int

    // 段落状態（w:p ごとにリセット）
    pStyle   string   // pStyle の値（見出し判定用）
    numId    string   // 箇条書きか
    ilvl     string   // 箇条書きレベル
    pTagOpen bool

    // ラン状態（w:r ごとにリセット）
    runBuf                       strings.Builder // テキストを貯めるバッファ
    bold, italic, underline, strike bool
}
```

**なぜ深度フラグが要るか**: 例えば `w:b`（太字）は「ランの rPr の中」でだけ有効にしたい。
段落マーク用の `pPr > rPr` にある `w:b` を拾うと誤判定するので、
`rDepth > 0`（ランの内側にいる）を条件にします。

```go
case "b":
    if p.rPrDepth > 0 && p.rDepth > 0 && attrVal(t, "val") != "0" {
        p.bold = true   // 明示 OFF (val="0") は除外
    }
```

## ステップ 4: テキストはバッファに貯めてラン終了時に確定

`CharData` は分割して届くことがあるため、ランのテキストは即書き出さず `runBuf` に貯め、
ラン終了（またはラン内改行など）でまとめて書式タグ付きで書き出します。

```go
func (p *parser) onChar(data xml.CharData) {
    if p.tDepth > 0 && p.rDepth > 0 { // w:t の中 かつ ランの中
        p.runBuf.WriteString(string(data))
    }
}

func (p *parser) flushRun() {
    text := p.runBuf.String()
    p.runBuf.Reset()
    if text == "" {
        return
    }
    p.ensurePTagOpen()
    if p.bold   { p.out.WriteString("<strong>") }
    if p.italic { p.out.WriteString("<em>") }
    if p.underline { p.out.WriteString("<u>") }
    if p.strike { p.out.WriteString("<s>") }
    p.out.WriteString(html.EscapeString(text)) // ★ XSS 対策で必ずエスケープ
    // ...閉じタグは逆順...
}
```

> 🔒 **セキュリティ必須**: docx 内のテキストを HTML に出す以上、`html.EscapeString` で
> エスケープしないと XSS になる。`<script>` を含む文書名やセル値をそのまま出すと危険。

## ステップ 5: 要素ごとのマッピング

本実装が対応している要素と HTML 出力:

| docx | 条件 | HTML 出力 |
|---|---|---|
| `w:pStyle val="Heading1..6"` | 段落スタイル | `<h1>`..`<h6>` |
| `w:p`（通常） | | `<p>` |
| `w:p`（`numPr` あり） | 箇条書き | `<p class="list-item" data-level="N">` |
| `w:p`（空） | 中身なし | `<p class="empty-para">` |
| `w:b`/`w:i`/`w:u`/`w:strike` | ラン rPr 内 | `<strong>`/`<em>`/`<u>`/`<s>` |
| `w:tbl`/`w:tr`/`w:tc` | | `<table>`/`<tr>`/`<td>` |
| `w:br type="page"` | | 区切り要素 |
| `w:tab` | | `\t` |

見出しマッピングの実体:

```go
func styleToTag(style string) string {
    switch strings.ToLower(style) {
    case "heading1", "1": return "h1"
    case "heading2", "2": return "h2"
    // ...
    default:              return "p"
    }
}
```

## この方式で「やっていないこと」（意図的な割り切り）

| 未対応 | 対応するには |
|---|---|
| styles.xml の完全解決 | styles.xml を読み basedOn/docDefaults をカスケード（[xml-structure/06](../xml-structure/06-styles.md)） |
| 画像 | rels 解決 + `media/` 取り出し + `data:` URI（[xml-structure/07](../xml-structure/07-images-and-drawingml.md)） |
| 結合セル | gridSpan→colspan、vMerge→rowspan（[xml-structure/04](../xml-structure/04-tables.md)） |
| 番号の連番 | numbering.xml 解決 + カウンタ（[xml-structure/05](../xml-structure/05-numbering-and-lists.md)） |
| 色・サイズ・フォント | rPr の `w:color`/`w:sz`/`w:rFonts` を CSS に変換 |

これらは「必要になったら足せる」拡張ポイントで、骨格（zip→document.xml→状態機械）は変わりません。

## メリット / デメリットまとめ

**メリット**: 依存ゼロ / 出力完全制御 / 軽量 / 仕様理解が進む / ライセンス自由
**デメリット**: 高度な機能は全部自前 / 双方向編集には不向き / エッジケース対応は自分の責任

## 次に読むべきもの

- 他ライブラリとの比較 → [`02-library-comparison.md`](./02-library-comparison.md)
