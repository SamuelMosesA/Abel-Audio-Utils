# Update Abel after merge

On the church Mac, stop recording and open Terminal in your existing Abel folder.

```sh
git switch main && git pull --ff-only origin main
nano ~/.config/abel/config.yaml
```

Keep your OpenAI key and existing `pt` row. Add this **under `ai_languages`** alongside it.

```yaml
  - { code: "pt-BR", name: "Português (Brasil)" }
```

Set these **at the top level** using your [AI Studio key](https://aistudio.google.com/apikey).

```yaml
ai_provider: "gemini"
gemini_api_key: "YOUR_KEY"
gemini_prompt: "This is an English sermon at a Baptist church. Use familiar biblical terminology and preserve Scripture references."
```

Save with Control-O, Return, Control-X. Run the standalone installer to update and restart Abel.

```sh
./scripts/install-mac.sh
```

In [Admin](http://localhost:8080/admin), enable AI and unblock both feeds. Gemini uses Portugal for `pt` and Brazil for `pt-BR`. OpenAI uses general Portuguese for both.
