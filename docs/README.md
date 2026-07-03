# Office ファイル形式 技術ドキュメント

このリポジトリで扱う Office ファイル形式のプレビュー実装にあたって、各フォーマットの
**内部仕様** と **Go での扱い方** をまとめたリファレンス集です。

実装コード（`backend/converter/`）を読む・拡張する前に、対象フォーマットが
「ZIP の中に何が入っていて、どの XML をどう読めばよいか」を把握するための資料として使います。

## フォルダ構成

| フォルダ | 対象 | 拡張子 | 状態 |
|---|---|---|---|
| [`word/`](./word/) | Microsoft Word | `.docx` | ✅ 実装済み・詳細ドキュメントあり |
| [`pdf/`](./pdf/) | PDF | `.pdf` | ✅ 詳細ドキュメントあり（実装は未着手） |
| [`excel/`](./excel/) | Microsoft Excel | `.xlsx` | ⬜ 予定 |
| [`powerpoint/`](./powerpoint/) | Microsoft PowerPoint | `.pptx` | ⬜ 予定 |

## 現状の実装との対応

現時点でプレビュー実装があるのは **Word (.docx)** のみです。

- 変換ロジック: [`backend/converter/docx.go`](../backend/converter/docx.go)
- 方式: 標準ライブラリ（`archive/zip` + `encoding/xml`）だけで `word/document.xml`
  をストリーミングパースし、HTML を組み立てる
- この方式の背景と代替ライブラリの比較は [`word/docx/go/`](./word/docx/go/) にまとめています

## 共通の前提知識

`.docx` / `.xlsx` / `.pptx` はいずれも **Office Open XML (OOXML)** ファミリで、
中身は **ZIP アーカイブ + 複数の XML パート** という同じ構造を持ちます。
Word で言えば `word/document.xml`、Excel なら `xl/workbook.xml`、
PowerPoint なら `ppt/presentation.xml` がメインのパートです。

したがって Word で理解したパッケージ構造（OPC / Content Types / Relationships）の知識は、
Excel・PowerPoint にほぼそのまま転用できます。まずは [`word/docx/`](./word/docx/) を読むのが近道です。

> PDF だけは系統が全く異なります（ZIP でも XML でもなく、独自のオブジェクト構造 + `xref` テーブル）。
> PDF については [`pdf/`](./pdf/) に専用の詳細解説（format / structure / go）を用意しています。
