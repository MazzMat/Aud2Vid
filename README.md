# Aud2Vid

Trasforma una registrazione audio in un video MP4 con uno sfondo fisso: immagine, scritta e logo.

- **Base:** una registrazione, sfondo, parametri audio e video.
- **Avanzata:** più registrazioni in fila, forma d'onda, ascolto, taglio di inizio e fine per ognuna, modelli salvabili.

Interfaccia in italiano e inglese.

## Download

Ultima versione, con FFmpeg già incluso:

| Sistema | File |
|---|---|
| Mac (13 o successivo, Apple Silicon e Intel) | [Aud2Vid-mac.zip](https://github.com/MazzMat/Aud2Vid/releases/latest/download/Aud2Vid-mac.zip) |
| Windows 10/11 (la maggior parte dei PC) | [Aud2Vid-windows-amd64.zip](https://github.com/MazzMat/Aud2Vid/releases/latest/download/Aud2Vid-windows-amd64.zip) |
| Windows 11 su ARM | [Aud2Vid-windows-arm64.zip](https://github.com/MazzMat/Aud2Vid/releases/latest/download/Aud2Vid-windows-arm64.zip) |
| Linux amd64 (Ubuntu 22.04, Debian 12 o successivi) | [Aud2Vid-linux-amd64.tar.gz](https://github.com/MazzMat/Aud2Vid/releases/latest/download/Aud2Vid-linux-amd64.tar.gz) |
| Linux arm64 | [Aud2Vid-linux-arm64.tar.gz](https://github.com/MazzMat/Aud2Vid/releases/latest/download/Aud2Vid-linux-arm64.tar.gz) |

[Novità e istruzioni per il primo avvio](https://github.com/MazzMat/Aud2Vid/releases/latest)

<img src="docs/avanzata.png" width="760" alt="Aud2Vid in modalità Avanzata: due registrazioni in fila, forma d'onda con i tagli, anteprima dello sfondo e parametri del video">

## Sviluppo

Servono Go, Wails v2 e FFmpeg (con `libx264`). Non serve Node: l'interfaccia è HTML/CSS/JS senza dipendenze.

```bash
go test ./...
```

```bash
~/go/bin/wails build
```

L'app viene creata in `build/bin`.

## Struttura

- `app.go`: funzioni richiamate dall'interfaccia
- `internal/media`: lettura dell'audio e conversione con FFmpeg
- `internal/settings`: preferenze, valori predefiniti, copie di loghi e sfondi
- `internal/i18n`: lingua dei messaggi
- `frontend/app.js`: interfaccia comune e Base; `draw()` disegna sia l'anteprima sia lo sfondo finale; traduzioni in `EN`
- `frontend/advanced.js`: modalità Avanzata

Le impostazioni stanno nella cartella dati dell'utente (su macOS `~/Library/Application Support/Aud2Vid`).

In Avanzata ogni audio ha una copia temporanea mono a 16 kHz (circa 115 MB per ora), usata per forma d'onda e ascolto. Si elimina togliendo l'audio o chiudendo l'app; il video finale usa sempre i file originali.

FFmpeg viene cercato prima accanto all'app, poi tra i programmi installati.

## Pacchetti

I pacchetti in `dist/` includono un FFmpeg ridotto, compilato dai sorgenti ufficiali. Si creano dal Mac, con Docker attivo e `nasm` installato:

1. `pacchetti/Dockerfile.ffmpeg` e `pacchetti/Dockerfile.app`: ambienti di compilazione
2. `pacchetti/compila-ffmpeg.sh`: FFmpeg per uno dei sei sistemi (per Windows serve llvm-mingw)
3. `pacchetti/crea-pacchetti.sh`: app, licenze e archivi finali; in testa al file c'è ciò che si aspetta di trovare

`TestBundled` prova un FFmpeg con i parametri veri dell'app (variabili `AUD2VID_TOOLS` e `AUD2VID_MEDIA`).

### Sorgenti di FFmpeg e x264

I pacchetti contengono `ffmpeg` e `ffprobe` compilati da questi sorgenti, senza modifiche:

| | Sorgenti | SHA-256 |
|---|---|---|
| FFmpeg 9.1 | [ffmpeg-9.1.tar.xz](https://ffmpeg.org/releases/ffmpeg-9.1.tar.xz) | `1a4d394ae63d190a526cd052eb4415c156b5c5e2df37efab41a7de0b8fde2433` |
| x264 | [commit b35605ac](https://code.videolan.org/videolan/x264/-/tree/b35605ace3ddf7c1a5d67a2eb553f034aef41d55) | |

La configurazione usata è in [`pacchetti/compila-ffmpeg.sh`](pacchetti/compila-ffmpeg.sh).

## Licenza

Copyright (C) 2026 MazzMat

Aud2Vid è software libero, distribuito con licenza [GNU AGPL versione 3](LICENSE), senza alcuna garanzia. FFmpeg e x264, inclusi nei pacchetti come programmi separati, sono distribuiti con licenza GNU GPL versione 3.
