# Code signing policy

**Status: unsigned.** Koto Relay is preparing to apply to SignPath Foundation. No approval or signature has been issued. The intended attribution for future accepted builds is “Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by [SignPath Foundation](https://signpath.org/)”.

[okamuru](https://github.com/okamuru) is the maintainer, committer, reviewer and proposed signing approver. Maintainers must use multi-factor authentication on GitHub and SignPath, review external contributions, and manually approve each signing request after checking its source commit, workflow and artifacts.

Only KotoRelay.exe built from this repository by the [Windows workflow](.github/workflows/windows.yml) is eligible for a request. Each architecture has its own artifact. SignPath must enforce the filename, ProductName “Koto Relay” and matching ProductVersion from [icon.rc](packaging/icon.rc). A change of version requires updating the metadata policy before signing.

The portable v0.2.2 download predates this workflow. Its model, llama.cpp executables and DLLs are third-party files outside our signing scope. An application signature does not establish trust for those files. Keep Windows protections enabled.

## Privacy policy

Koto Relay translates locally. The app reads clipboard text on configured triggers, can write translations to the clipboard and checks foreground applications for copy detection and game mode. Single-copy mode can display sensitive content. Use manual mode when handling private text. The app does not sign in to Discord, read chat logs or send messages.

The native translation engine uses an authenticated loopback connection. Windows ARM64 GPU mode runs in WebView2. It stages local model weights in temporary browser storage during loading and attempts to remove them afterward. An interrupted load can leave temporary weights until the next GPU load. Optional conversation context keeps up to five recent source messages in memory for up to five minutes after the last committed message. Reset clears that context. The visible editor, operating system clipboard history and sync are separate. Preferences and downloaded models are stored locally. Explicit diagnostic modes can write local test results.

The app has no analytics. Optional model downloads contact [Hugging Face](https://huggingface.co/privacy) and its download infrastructure at the user's request. Those services can see normal connection information such as the IP address and requested file. Chat text is excluded. Windows uses Microsoft's [WebView2](https://privacy.microsoft.com/privacystatement) runtime, which has its own diagnostics and update settings.

## Removal

Quit the app and remove its extracted folder. To delete settings and downloaded models too, remove only the KotoRelay folder in %LOCALAPPDATA% on Windows or ~/Library/Application Support on macOS. Shared system runtimes can remain installed.
