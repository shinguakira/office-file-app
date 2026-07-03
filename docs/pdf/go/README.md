# Go で PDF を扱う

Go から PDF を読み書き・描画する際の選択肢まとめ。**docx と最も違うのは「標準ライブラリだけでは
扱えない」点**です（docx は `archive/zip`+`encoding/xml` で済んだ）。

## 結論の早見表

| やりたいこと | 推奨 |
|---|---|
| **ブラウザでの見た目プレビュー** | ライブラリ不要。**ネイティブ PDF ビューア**（`<iframe>`/`<embed>`）or **PDF.js** |
| ページを**画像化**（サムネイル・レンダリング） | `gen2brain/go-fitz`（MuPDF, cgo）or Poppler `pdftoppm` を exec |
| **テキスト抽出**（検索・要約） | `ledongthuc/pdf` / `dslipak/pdf`（軽量）/ `pdfcpu`（高機能） |
| 分割・結合・最適化・スタンプ・暗号化 | **`pdfcpu/pdfcpu`**（純 Go・Apache・CLI もあり） |
| フォーム読み書き・高度な操作・生成 | `unidoc/unipdf`（※ AGPL/商用） |
| PDF を**ゼロから生成** | `go-pdf/fpdf` / `signintech/gopdf` / `johnfercher/maroto`（高レベル） |
| メタデータ（タイトル・作者・ページ数）だけ | `pdfcpu` or 軽量抽出ライブラリ |

## docx と決定的に違うこと

docx プレビューは Go 標準ライブラリだけで「zip を開いて XML を読む」で完結しました。
PDF は**それができません**。理由は次ファイルで詳説しますが要点は:

- 現代の PDF は xref・オブジェクトが**圧縮ストリーム**化しており、素朴なテキスト解析が効かない
- 多様な**圧縮フィルタ**（JPEG/CCITT/JBIG2/JPX 等）は Go 標準に無いものが多い
- **フォント・エンコーディング・ToUnicode** の解決が要る
- **暗号化**（RC4/AES）への対応が要る場合がある
- ページの**描画（ラスタライズ）**にはフォントラスタライザを含む巨大なエンジンが要る

→ 実務では **専用ライブラリ or 外部エンジン（MuPDF/Poppler）に委ねる**のが定石。

## 各ドキュメント

| ファイル | 内容 |
|---|---|
| [`01-why-not-stdlib.md`](./01-why-not-stdlib.md) | なぜ docx の標準ライブラリ方式が PDF では通用しないか |
| [`02-library-comparison.md`](./02-library-comparison.md) | 主要ライブラリの比較表・選定基準 |
| [`03-library-catalog.md`](./03-library-catalog.md) | 各ライブラリの個別解説 |

## もしこのリポジトリで PDF プレビューを実装するなら（方針メモ）

docx とは戦略を変えるのが現実的。**「Go で HTML へ変換」ではなく「ネイティブ描画に委ねる」**。

| 層 | docx 実装 | PDF 実装の推奨 |
|---|---|---|
| 表示 | Go が HTML に変換 → `dangerouslySetInnerHTML` | **ブラウザネイティブ or PDF.js でそのまま描画** |
| バックエンド | `document.xml` を解析 | ファイル配信 + `/Info`・ページ数の抽出程度 |
| 依存 | ゼロ | 抽出/画像化を足すなら pdfcpu / go-fitz 等 |

理由: PDF は「表示を固定した形式」なので、ブラウザや MuPDF の完成された描画に任せる方が
遥かに正確で低コスト。自前で描画命令を解釈して HTML 化するのは労多くして益少なし。

> ⚠️ ライセンス・メンテ状況・機能は変化します。採用前に各リポジトリの `LICENSE` と
> 最新リリースを一次情報で確認してください。特に **unipdf と MuPDF(go-fitz) は AGPL/商用**。
