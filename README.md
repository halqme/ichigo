# ichigo

手元で動かす [PlaMo Translate](https://huggingface.co/pfnet) で翻訳する macOS アプリです。文章はどこにも送られず、自分の llama.cpp サーバーだけで翻訳します。

- 入力しながら翻訳し、訳文を流れるように表示します
- Markdown はそのまま保ち、コードブロックは訳さず、Mermaid の図はラベルだけを訳します
- 日本語⇄英語の自動判定のほか、中国語・韓国語・欧州の主な言語、やさしい日本語、です・ます／だ・である
- 用語集と文脈をプリセットとして保存し、JSON や CSV／TSV で読み込み・書き出し

## 必要なもの

- macOS（Apple Silicon）
- PlaMo Translate を読み込んだ [llama.cpp](https://github.com/ggml-org/llama.cpp) の `llama-server`

```sh
llama-server -hf pfnet/plamo-3-translate-2b-GGUF:Q4_K_M --port 8080
```

アプリは既定で `http://127.0.0.1:8080` に接続します。別のマシンのサーバーを使うときは、設定（⌘,）でアドレスを変えてください。サーバーに複数のモデルがあれば、名前に `plamo` と `translate` を含むものを自動で選びます。

## 使い方

| 操作 | ショートカット |
|---|---|
| 翻訳 | ⌘↩ |
| 停止 | ⌘. |
| 設定 | ⌘, |
| 用語集 | ⇧⌘G |

## ビルド

[Go](https://go.dev) と [Bun](https://bun.sh) が要ります。

```sh
bun install
bun run dev      # 開発版を起動
bun run build    # build/darwin-arm64/ に .app と .dmg
go test ./...
```

`MACOS_SIGNING_IDENTITY`（Developer ID）と `MACOS_NOTARY_PROFILE`（`xcrun notarytool store-credentials` のプロファイル）を設定すると、署名と公証をします。設定しなければアドホック署名で、ビルドしたマシンでだけ開けます。

実際のサーバーでの結合テストは、サーバーを指定したときだけ走ります。

```sh
ICHIGO_SERVER=http://127.0.0.1:8080 go test ./internal/plamo -run Server -v
```
