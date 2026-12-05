<h1 align="center">AfterChat Converter</h1>

<p align="center">
  <a href="https://github.com/AfterThink/AfterChat-Converter/releases">
    <img src="https://img.shields.io/github/v/release/AfterThink/AfterChat-Converter?style=for-the-badge&logo=github&color=blue" alt="Latest Release" />
  </a>
  <img src="https://img.shields.io/badge/Platform-Windows%20%7C%20macOS%20%7C%20Linux-4B5563?style=for-the-badge" alt="Platform: Windows, macOS, Linux" />
  <a href="./LICENSE">
    <img src="https://img.shields.io/badge/License-AGPL--3.0-blue.svg?style=for-the-badge" alt="License: AGPL-3.0" />
  </a>
</p>

<p align="center">
  English | <a href="./README.zh-CN.md">简体中文</a>
</p>

Convert conversation backups scattered across various AI platforms and third-party clients into clean, standardized **Markdown notes** with one click.

Supports official exports and client backups from **ChatGPT, Claude, DeepSeek, Cherry Studio, RikkaHub, Qwen, and Google AI Studio**. Fully preserves **reasoning / thinking processes (CoT)** and **citation sources**, ready to seamlessly plug into **Obsidian, Notion**, or import directly into the **[AfterChat Desktop App](https://github.com/AfterThink/AfterChat-App-Download)** to build your local knowledge base.

<p align="center">
  <img src="https://fastly.jsdelivr.net/gh/AfterThink/assets@9e4d7b0/afterchat-converter/demo.gif" alt="AfterChat Converter Demo" width="85%" />
  <br>
  <sub>💡 Drag & drop conversion: drop any backup file or folder to automatically detect the source and batch export to Markdown</sub>
</p>

## Downloads & Installation

Get pre-built binaries directly from the [Releases page](https://github.com/AfterThink/AfterChat-Converter/releases).

- **Windows x64**: `*-windows-x64-setup.exe` or the GUI-only `*-portable.zip`
- **macOS**: `*-macos-x64.dmg` / `*-macos-arm64.dmg` (unsigned ad-hoc builds)
- **Linux**: `.tar.gz`, `.deb`, `.rpm`, `PKGBUILD` and `install.sh`
- **CLI only**: `afterchat-<version>-<platform>.zip`

## Supported Backup Sources

| Source Platform / Client | Supported Backup Format |
| --- | --- |
| **ChatGPT** | Official data export ZIP |
| **Claude** | Official account data export ZIP |
| **DeepSeek** | Official data export ZIP |
| **Cherry Studio** | Client backup ZIP archive |
| **RikkaHub** | Client backup ZIP archive |
| **Qwen** | Web exported JSON file |
| **Google AI Studio** | Google Drive exported JSON file |

## Usage

### 1. Desktop Application (Recommended)

1. **Launch**: Open **AfterChat Converter**;
2. **Drag & Drop**: Drag any supported backup file (ZIP / JSON) into the application window;
3. **Auto-Detect**: The application automatically identifies the platform based on file characteristics and converts it instantly;
4. **Get Markdown**: Converted Markdown archives are saved next to the original file by default. Check "Output to custom directory" at the bottom to choose an alternative folder.

### 2. Command-Line Tools (CLI / Advanced Automation)

The package includes a single `afterchat` executable with source subcommands, perfect for scripts and automated ingestion into knowledge bases (e.g., Obsidian):

```powershell
# Auto-detect the source
afterchat auto chatgpt-export.zip

# Or select a source explicitly
afterchat chatgpt   chatgpt-export.zip
afterchat claude    data-export.zip
afterchat deepseek  deepseek-export.zip
afterchat cherry    cherry-backup.zip
afterchat rikka     RikkaHub-backup.zip
afterchat qwen      qwen-all.json
afterchat ai-studio prompt.json

# Inspect without converting / unpack an AfterChat archive
afterchat inspect chatgpt-export.zip --json
afterchat unpack afterchat-export.zip -o ./out
```

## Building from Source

Prerequisites: Rust (stable) and Go 1.27+.

```powershell
# Build the single CLI binary
cargo build --release --bin afterchat

# Build the desktop app (frontend and sidecar binaries are embedded)
cd gui-go
go run ./cmd/prepare-sidecars
go tool mygo build
```

## Related Projects

- [AfterChat-Script](https://github.com/AfterThink/AfterChat-Script): Browser userscript for one-click chat exporting while browsing web LLMs.
- [AfterChat Desktop App](https://github.com/AfterThink/AfterChat-App-Download): Local AI conversation management and offline knowledge base.

## License

Licensed under the [GNU Affero General Public License v3.0](LICENSE) (AGPL-3.0).
