# 03. Go docx ライブラリ カタログ

各ライブラリの個別メモ。**ライセンス・API・メンテ状況は執筆時点の理解**なので、
採用前に必ずリポジトリの一次情報を確認してください。

---

## unidoc/unioffice

- リポジトリ: `github.com/unidoc/unioffice`
- 前身: `baliance.com/gooxml`（旧名。現在は unioffice に統合）
- ライセンス: **AGPL-3.0 または商用**（最重要チェックポイント）

### 特徴

- Go 製 OOXML ライブラリの中で **最も高機能**。docx / xlsx / pptx を包括的に読み書き・生成
- 段落・ラン・表・画像・スタイル・ヘッダー/フッターまで API で構築可能
- 純 Go（cgo 不要）

### 向き / 不向き

- ✅ レポート自動生成、既存文書の構造的な編集、Office 3 形式を横断的に扱いたい
- ⚠️ **AGPL**。プロプライエタリ SaaS では商用ライセンスが必要になり得る
- ⚠️ 依存・バイナリサイズが大きめ。「テキスト抽出だけ」には過剰

### イメージ（生成）

```go
doc := document.New()
para := doc.AddParagraph()
run := para.AddRun()
run.SetText("Hello, World!")
run.Properties().SetBold(true)
doc.SaveToFile("out.docx")
```

---

## fumiama/go-docx

- リポジトリ: `github.com/fumiama/go-docx`
- ライセンス: **要確認**（採用前に LICENSE を参照）

### 特徴

- 純 Go で docx の **読み・書き・生成** に対応
- 段落・ラン・表・画像などを扱え、依存が比較的軽い
- gingfrederik/docx 系の系譜を汲み、機能を拡張したもの

### 向き / 不向き

- ✅ 依存を抑えつつ docx を生成・編集したい
- 🔍 ライセンスと最新のメンテ状況を確認してから採用

---

## gingfrederik/docx

- リポジトリ: `github.com/gingfrederik/docx`
- ライセンス: MIT

### 特徴

- 初期からある **生成特化**の軽量ライブラリ（読み取りは基本非対応）
- API が単純で、単純な docx を素早く吐きたいときに向く

### 向き / 不向き

- ✅ 定型の単純な docx をゼロから生成
- ✕ 既存 docx の解析・複雑なレイアウトには不足

---

## nguyenthenguyen/docx

- リポジトリ: `github.com/nguyenthenguyen/docx`
- ライセンス: MIT

### 特徴

- **テンプレート置換**特化。既存 docx を開き、`placeholder` を値で差し替えて保存
- 文書構造を解析せず、内部的にはテキスト/画像の置換に徹する → 軽量

### イメージ

```go
r, _ := docx.ReadDocxFile("template.docx")
doc := r.Editable()
doc.Replace("{{name}}", "Jane Smith", -1)
doc.Replace("{{date}}", "2026-06-29", -1)
doc.WriteToFile("out.docx")
r.Close()
```

### 向き / 不向き

- ✅ 差し込み印刷（雛形 → 値差し替え）
- ⚠️ プレースホルダがラン跨ぎだとマッチしないことがある（下記参照）

---

## lukasjarosch/go-docx

- リポジトリ: `github.com/lukasjarosch/go-docx`
- ライセンス: MIT

### 特徴

- 同じく**テンプレート置換**系だが、**ラン跨ぎプレースホルダに対応**しているのが強み
- Word が `{{name}}` を複数 `w:r` に分割してしまう問題を吸収して置換できる

### 向き / 不向き

- ✅ 実運用のテンプレート差し込み（Word 生成の雛形は分割が起きやすい）
- ✕ 構造解析・レンダリングは対象外

---

## sajari/docconv

- リポジトリ: `code.sajari.com/docconv`（`github.com/sajari/docconv`）
- ライセンス: **要確認**

### 特徴

- docx / doc / pdf / rtf / odt など**多形式からテキスト抽出**する変換ユーティリティ
- 一部形式は外部ツール（`tidy`, `pdftotext` 等）に依存することがある
- 全文検索・インデックス生成の前処理向け

### 向き / 不向き

- ✅ 「書式は不要、本文テキストだけ多形式から欲しい」
- ⚠️ 外部バイナリ依存が入る場合あり（デプロイ環境に注意）

---

## 参考: 隣接エコシステム（docx 以外）

同じ作者・系統で他形式もあるため、Office 全体を扱うなら覚えておくと良い。

| 形式 | 定番 | 備考 |
|---|---|---|
| **xlsx**（Excel） | `qax-os/excelize` | 事実上の定番。読み書き活発・BSD-3 |
| **pptx**（PowerPoint） | `unidoc/unioffice` | docx と同じ unioffice でカバー |
| **pdf** | `pdfcpu/pdfcpu`（処理）/ `ledongthuc/pdf`（抽出）/ `unidoc/unipdf`（高機能・AGPL） | 別系統 |

## 本リポジトリの立ち位置（再掲）

プレビュー（読み取り → HTML）という用途では、出力の完全制御と依存ゼロを優先して
**標準ライブラリ方式**を採用しています。詳細は
[`01-standard-library-approach.md`](./01-standard-library-approach.md)。

将来、Web 上で docx を**編集・生成**する機能が必要になったら、ライセンスを踏まえて
unioffice（AGPL/商用）や fumiama/go-docx（要ライセンス確認）を検討することになります。
