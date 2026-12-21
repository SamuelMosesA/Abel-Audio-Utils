# Upgrading Abel on the church MacBook

Allow time for a rehearsal before Sunday. Leave the existing service running while you build. Finish all recording, processing and uploads before restarting it.

## 1. Check the Mac and build

Run these in Terminal on the Mac that runs Abel.

```sh
sw_vers -productVersion
uname -m
xcode-select -p
go version
node -v
npm -v
pkg-config --modversion portaudio-2.0
which ffmpeg ffprobe
```

- This repo requires Go 1.25.6 or newer. [Go 1.25 requires macOS 12+](https://go.dev/doc/go1.25#darwin). On Monterey use the latest [Go 1.26 patch](https://go.dev/dl/) because [Go 1.27 requires macOS 13](https://go.dev/doc/go1.26#darwin). Choose amd64 for Intel (`x86_64`) or arm64 for Apple Silicon. On macOS 11 or older, keep the current install until you can upgrade macOS or move Abel to a supported Mac.
- Use [Node 22](https://nodejs.org/en/download/archive/v22.22.0) version 22.12+ with npm. Install missing command line tools with `xcode-select --install`. If you already use MacPorts, `sudo port install pkgconfig portaudio ffmpeg` supplies the native dependencies. Reuse working dependencies. Gemini runs in the cloud and adds no local AI runtime.

Build in a fresh directory. Use the PR branch below before merge, or replace `codex/gemini-live` with `main` after merge.

```sh
git clone --branch codex/gemini-live --single-branch https://github.com/SamuelMosesA/Abel-Audio-Utils.git ~/abel-gemini-upgrade &&
cd ~/abel-gemini-upgrade &&
make build &&
go test ./src/backend/... &&
file bin/abel
```

Proceed only after a successful build. The binary includes the web UI.

## 2. Add the key and startup settings

Sign in to [Google AI Studio](https://aistudio.google.com/apikey), select **Create API key**, choose or create a project, and copy the key. [Review the data terms and pricing](https://ai.google.dev/gemini-api/docs/pricing#gemini-4-live-translate) before sending church audio. Google lists free-tier inputs for product improvement. Use a paid project for services if that is inappropriate. Each active language, including original captions, uses its own session.

Use the same account that runs Abel. Find the first existing config in this order.

```sh
for f in "$HOME/.config/abel/config.yaml" /etc/abel/config.yaml /opt/local/etc/abel/config.yaml /usr/local/etc/abel/config.yaml; do
  if test -f "$f"; then
    echo "$f"
    break
  fi
done
```

Check against the startup log's "Loading configuration" line. For the standard user config, back it up and edit it as follows. If using a system file, substitute its actual path and preserve the service account's read access.

```sh
CFG="$HOME/.config/abel/config.yaml"
chmod 600 "$CFG" && cp -p "$CFG" "$CFG.before-gemini" && nano "$CFG"
```

Merge these fields into the existing YAML. Edit the existing language list in place, keeping other languages. Replace the old Portuguese row with the Brazilian one. Keep the OpenAI key if you want to switch back. Never commit the real config.

```yaml
ai_provider: "gemini"
gemini_api_key: "PASTE_YOUR_KEY_HERE"
gemini_translate_model: "gemini-4-live-translate"
gemini_prompt: "This is an English sermon at a Baptist church. Use familiar biblical terminology and preserve Scripture references."
ai_original_language: "en"
ai_languages:
  - { code: "en", name: "English" }
  - { code: "pt-BR", name: "Português (Brasil)" }
```

Save with Control-O, Return, Control-X. A service environment variable `GEMINI_API_KEY` also works if the YAML key is empty. A Terminal export alone won't configure the login service.

Existing configs default to OpenAI. Gemini maps legacy `pt` to Brazil. Use `pt-BR` for an explicit Brazilian feed or `pt-PT` for Portugal. Update saved listener links if you change the code. OpenAI uses general `pt` for both. The optional [Gemini translation prompt](https://ai.google.dev/gemini-api/docs/live-api/live-translate) can include speaker names, Bible books and preferred translations. Keep it relevant to all enabled languages.

## 3. Apply the upgrade

For the **standalone user LaunchAgent** installed by this repository, verify the paths below match your installation. Run these commands in the same Terminal. They back up and replace only the executable.

```sh
cd ~/abel-gemini-upgrade &&
launchctl print "gui/$(id -u)/com.abel.service" >/dev/null &&
test -f /Library/LaunchAgents/com.abel.service.plist &&
sudo cp -p /usr/local/bin/abel /usr/local/bin/abel.before-gemini &&
sudo install -m 755 bin/abel /usr/local/bin/abel.new &&
sudo mv /usr/local/bin/abel.new /usr/local/bin/abel &&
launchctl kickstart -k "gui/$(id -u)/com.abel.service"
```

If the LaunchAgent check fails, identify the existing installation first. For a manually started copy, stop the old process and run `~/abel-gemini-upgrade/bin/abel` from the usual working directory. For MacPorts, stop with `sudo port unload abel` before testing the new executable manually. For an older system daemon check `sudo launchctl print system/com.abel.service` and stop it with `sudo launchctl bootout system/com.abel.service` before a manual test. Avoid running two copies on port 8080. For a permanent migration from an old system daemon, the repository's `bash scripts/install-mac.sh` builds and registers a user LaunchAgent and may install additional dependencies including Docker Desktop. Verify the prerequisites above first.

## 4. Rehearse and roll back if needed

1. Open [Admin](http://localhost:8080/admin) or use your configured port. Check the mixer, gain and input meters. Grant microphone access if macOS asks. Start the audio engine.
2. In **AI Translation Controls**, confirm Gemini and the prompt. With AI disabled you can change them and click **Apply settings**. Changes last until the app restarts. YAML controls the startup defaults.
3. Click **Enable AI**, then **Unblock** Português (Brasil). Open [the Brazilian feed](http://localhost:8080/ai_live_audio/pt-BR) with headphones and check speech and captions. Try "Today we're reading John, chapter three, verse sixteen." Check names, numbers and pauses with a Brazilian listener. Test English captions separately by unblocking English.
4. For long services test beyond an hour. Gemini reconnects at the session limit and a brief gap is possible. Disable AI when finished. If audio is missing, check the project quota, key, internet access and `tail -n 50 /tmp/abel.err`. To switch back, disable AI, select OpenAI, apply and re-enable AI.

For a full standalone rollback with the user config backed up above, stop recording first.

```sh
cp -p "$HOME/.config/abel/config.yaml.before-gemini" "$HOME/.config/abel/config.yaml" &&
sudo cp -p /usr/local/bin/abel.before-gemini /usr/local/bin/abel.restore &&
sudo mv /usr/local/bin/abel.restore /usr/local/bin/abel &&
launchctl kickstart -k "gui/$(id -u)/com.abel.service"
```
