# Koto Relay

A local English–Japanese translator for Discord and Stormworks on Windows.

[Download Koto Relay 0.2.2 for Windows](https://github.com/okamuru/KotoRelay/releases/download/v0.2.2/KotoRelay-0.2.2-Windows.zip)

## Start translating

1. Right-click the downloaded ZIP and choose **Extract All**.
2. Open **Windows-x64** on Intel or AMD, or **Windows-ARM64** on Snapdragon. If unsure, check **Settings → System → About → System type** in Windows.
3. Run **KotoRelay.exe** from that folder. Keep the other files beside it.
4. Select a message, hold **Ctrl** and tap **C** twice within one second. Click **Copy** in the preview to copy the translation. You choose when to paste and send.

For keyboard-only translation, copy the text once, press **Ctrl + Shift + E**, wait for **Copied**, then paste with **Ctrl + V**.

## Modes and privacy

**Game · CPU** uses the included small model. **Context · GPU** and **Context · CPU** use an optional 2.50 GB Qwen3 download. Turn off **Use chat context** to translate each message independently. When context is enabled, click **Reset** between channels or DMs. The app uses the messages you translate and does not sign into Discord.

The **Stormworks glossary** is under Settings. English and Japanese searches work offline. Click a term to copy it.

This unsigned test build has been packaged and checked on macOS. Windows hardware testing is pending. Review translations before sending them. See the included **START HERE.txt** for the full setup instructions and each folder's notices for third-party licenses.

## Windows compatibility

The download above is the original **unsigned v0.2.2**. Smart App Control may block the bundled llama-server.exe or a DLL. If that happens, quit the app and check **Windows Security → Protection history**. Keep protection enabled. The app needs a working local inference engine to translate.

The 0.2.4 source defers Windows model loading until the first translation, reduces ARM64 startup work and stops retrying denied launches. The first translation can take longer. These changes cannot make an unsigned engine trusted.

## Windows ARM64 GPU experiment (source builds)

Select **Standard · WebGPU** for the included translation model. The optional **Context · WebGPU** and **Quality · WebGPU** modes use the same local GGUF files as the CPU runtime. WebView2 must support hardware WebGPU, shader-f16 and WebAssembly JSPI. The application loads the selected model only on demand. Allow temporary storage of the model size plus headroom. A cold start can take tens of seconds. Models are released after about five minutes of GPU inactivity.

If GPU initialization or a WebGPU request fails, the app retries on the CPU and indicates the fallback. Restart to retry that GPU mode. Game mode stays on CPU. To keep the selected GPU mode in a full-screen game, clear **Switch to Game mode automatically**. GPU acceleration can compete with games for memory and processing time. There is no remote inference.

The Windows build embeds [wllama](https://github.com/ngxson/wllama) 4.1.0 from the locked npm package. Only the ARM64 desktop UI uses this path. The native command-line self-test exercises the separate llama.cpp runtime, not WebGPU. The v0.2.2 download above does not include this experiment.

## Code signing policy

Read our [Code signing policy](SIGNING.md), [privacy policy](SIGNING.md#privacy-policy) and [removal instructions](SIGNING.md#removal). We are preparing to apply to SignPath Foundation. All current downloads are unsigned.

## Build from source

[Windows CI](https://github.com/okamuru/KotoRelay/actions/workflows/windows.yml) runs native tests and builds each architecture separately. CI outputs the application executable only. The bot never publishes releases automatically.

For cross-compilation on macOS, install Go 1.26.2, Node.js with npm and LLVM-MinGW with the toolchain bin directory on PATH. Run these commands at the repository root.

```sh
go mod download
go mod verify
go test -buildvcs=false -tags desktop,production .
bash packaging/windows.sh amd64
bash packaging/windows.sh arm64
```

For local Windows testing, place the matching build/amd64/KotoRelay.exe or build/arm64/KotoRelay.exe in a separate copy of the corresponding extracted Windows folder. The current app expects fast.gguf and separate cpu and engine folders. Standard unit tests skip model-dependent cases unless KOTO_TEST_RESOURCES is set.

The [MIT license](LICENSE) covers Koto Relay's own code. [Third-party notices](NOTICES.txt) apply to dependencies. No model weights or third-party runtime binaries are stored in this repository. The older portable download includes [Liquid AI's translation model](https://huggingface.co/LiquidAI/LFM2-350M-ENJP-MT-GGUF) under its own terms, including commercial restrictions. See LICENSE-LFM.txt in the download. Optional model downloads have their own terms. Stormworks and Discord names belong to their respective owners. This is an independent project.

[English guide](Start-here.txt) · [日本語ガイド](GUIDE.ja.md)
