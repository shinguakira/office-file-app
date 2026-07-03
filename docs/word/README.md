# Word

Microsoft Word のファイル形式に関するドキュメントです。

## 対象フォーマット

Word には歴史的に 2 系統のフォーマットがあります。

| 拡張子 | 名称 | 実体 | 本ドキュメントの対象 |
|---|---|---|---|
| `.docx` | Office Open XML (OOXML) | ZIP + XML パート | ✅ 対象 |
| `.doc` | 旧バイナリ形式 (Word 97–2003) | 独自バイナリ（CFB / OLE2 複合ドキュメント） | ❌ 対象外 |

Word 2007 以降の標準は `.docx` です。本リポジトリのプレビュー実装も `.docx` のみを扱います。

> `.doc`（旧バイナリ）は CFB (Compound File Binary) という全く別の構造で、
> テキスト・書式が FIB / piece table 等のバイナリ構造に格納されています。
> パースの難易度が段違いに高く、実務では LibreOffice 等で `.docx` に変換してから扱うのが一般的です。

## ドキュメント一覧

- [`docx/`](./docx/) — `.docx` (OOXML / WordprocessingML) の詳細解説
  - [`docx/format/`](./docx/format/) — docx 自体の仕様（ZIP / OPC パッケージ構造）
  - [`docx/xml-structure/`](./docx/xml-structure/) — docx XML 構造の仕様（WordprocessingML）
  - [`docx/go/`](./docx/go/) — Go で docx を扱うライブラリのまとめ
