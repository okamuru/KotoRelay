# Koto Relay

A local English–Japanese translator for Discord and Stormworks on Windows.

## Download for Windows

Check **Settings → System → About → System type** on your PC, then choose the matching download.

| PC | Download | Folder to open after extraction |
| --- | --- | --- |
| Snapdragon · Windows 11 ARM64 | [v0.2.4 WebGPU test · 264 MiB](https://github.com/okamuru/KotoRelay/releases/download/v0.2.4/KotoRelay-0.2.4-Windows-ARM64-WebGPU.zip) | `KotoRelay-ARM64` |
| Intel or AMD · x64 | [v0.2.2 Windows bundle](https://github.com/okamuru/KotoRelay/releases/download/v0.2.2/KotoRelay-0.2.2-Windows.zip) | `Windows-x64` |

**ARM64 users** can find the checksum and test results on the [v0.2.4 pre-release page](https://github.com/okamuru/KotoRelay/releases/tag/v0.2.4). The WebGPU path has been tested on a Mac. Snapdragon GPU performance and stability alongside Discord are still unverified.

## Start translating

1. Close any previous version. Right-click the ZIP and choose **Extract All** into a new folder.
2. Open the folder listed above and run **KotoRelay.exe**. Keep all the other files beside it.
3. On ARM64, select **Settings → Translation mode → Standard · WebGPU** to try the included model. Choose **Context · WebGPU** for Qwen3.
4. Select a message, hold **Ctrl** and tap **C** twice within one second. Click **Copy** in the preview to copy the translation. You choose when to paste and send.

For keyboard-only translation, copy the text once, press **Ctrl + Shift + E**, wait for **Copied**, then paste with **Ctrl + V**.

## Modes and privacy

**Game · CPU** uses the included small model. The **Context** modes use an optional 2.50 GB Qwen3 download. Turn off **Use chat context** to translate each message independently. When context is enabled, click **Reset** between channels or DMs. The app uses the messages you translate and does not sign into Discord.

The **Stormworks glossary** is under Settings. English and Japanese searches work offline. Click a term to copy it.

Review translations before sending them. See the included **START HERE.txt** for setup and the notices for third-party licenses.

## Windows compatibility

KotoRelay.exe is unsigned in both packages. The v0.2.4 ARM64 package includes an Ollama-signed CPU engine. The older v0.2.2 package includes unsigned engine files. If Windows blocks a component, quit the app and check **Windows Security → Protection history**. Keep protection enabled.

## Windows ARM64 WebGPU test

Select **Standard · WebGPU** for the included translation model. The optional **Context · WebGPU** and **Quality · WebGPU** modes use the same local GGUF files as the CPU runtime. WebView2 must support hardware WebGPU, shader-f16 and WebAssembly JSPI. The application loads the selected model only on demand. Allow temporary storage of the model size plus headroom. A cold start can take tens of seconds. Models are released after about five minutes of GPU inactivity.

If GPU initialization or a WebGPU request fails, the app retries on the CPU and indicates the fallback. Restart to retry that GPU mode. Game mode stays on CPU. To keep the selected GPU mode in a full-screen game, clear **Switch to Game mode automatically**. GPU acceleration can compete with games for memory and processing time. There is no remote inference.

The Windows build embeds [wllama](https://github.com/ngxson/wllama) 4.1.0 from the locked npm package. Only the ARM64 desktop UI uses this path. The native command-line self-test exercises the separate llama.cpp runtime, not WebGPU. The v0.2.2 download above does not include this experiment.

## Code signing policy

Read our [Code signing policy](SIGNING.md), [privacy policy](SIGNING.md#privacy-policy) and [removal instructions](SIGNING.md#removal). We are preparing to apply to SignPath Foundation. KotoRelay.exe is currently unsigned.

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

The [MIT license](LICENSE) covers Koto Relay's own code. [Third-party notices](NOTICES.txt) apply to dependencies. No model weights or third-party runtime binaries are stored in this repository. Both portable downloads include [Liquid AI's translation model](https://huggingface.co/LiquidAI/LFM2-350M-ENJP-MT-GGUF) under its own terms, including commercial restrictions. See LICENSE-LFM.txt in the download. Optional model downloads have their own terms. Stormworks and Discord names belong to their respective owners. This is an independent project.

[English guide](Start-here.txt) · [日本語ガイド](GUIDE.ja.md)
