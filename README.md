# ichigo

llama.cpp のサーバーで動かしている PlaMo Translate を使って翻訳する macOS アプリです。

![Preview App Window](assets/preview.png)

## できること

- ストリーミング翻訳: 入力が 0.5 秒止まると翻訳を始め、生成された訳文から順に表示します。
- Markdown翻訳: Markdown の書式のまま訳します。コードブロックは訳さず、Mermaid の図はラベルだけを訳します。
- 用語集と文脈のプリセット保存: プリセットは JSON で、用語集だけなら CSV や TSV でも読み込みと書き出しができます。

## 必要なもの

PlaMo Translate を読み込んだ [llama.cpp](https://github.com/ggml-org/llama.cpp) の `llama-server` が要ります。

```sh
llama-server -hf pfnet/plamo-3-translate-2b-GGUF:Q4_K_M --port 8080
```

または、[Llama App](https://llama.app/) を利用することも可能です。

## ライセンス

[MIT](LICENSE)

## Built with

- [MyGo — Desktop apps in Go, with native UI or a web frontend](https://mygo.run/)
- [PLaMo 3 Translate - a pfnet Collection](https://huggingface.co/collections/pfnet/plamo-3-translate)
