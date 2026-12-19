# Aud2Vid

Trasforma una registrazione audio in un video MP4 con uno sfondo fisso: immagine, scritta e logo.

- **Base:** una registrazione, sfondo, parametri audio e video.
- **Avanzata:** più registrazioni in fila, forma d'onda, ascolto, taglio di inizio e fine per ognuna, modelli salvabili.

Interfaccia in italiano e inglese.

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

FFmpeg e x264 sono GPL: `Aud2Vid-sorgenti-ffmpeg.zip` va distribuito insieme ai pacchetti.

## Licenza

Copyright (C) 2026 MazzMat

Aud2Vid è software libero, distribuito con licenza [GNU AGPL versione 3](LICENSE), senza alcuna garanzia. FFmpeg e x264, inclusi nei pacchetti come programmi separati, mantengono la loro licenza GPL versione 2 o successiva.
