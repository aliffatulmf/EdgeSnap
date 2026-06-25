# EdgeSnap

TUI untuk backup & restore profile Microsoft Edge.

## Install

Download dari [Releases](../../releases), pilih yang sesuai OS:

- `edgesnap-amd64.exe`:  Windows 64-bit
- `edgesnap-i386.exe`: Windows 32-bit

## Pakai

Jalankan .exe-nya, pilih:

- **Backup**: rename profile ke "User Data old"
- **Restore**: kembalikan nama profile seperti semula

## Build dari Source

```bash
go build -trimpath -o edgesnap.exe main.go
```

## Tech Stack

- Go 1.26
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) v2

> NOTE: Just for fun :)
