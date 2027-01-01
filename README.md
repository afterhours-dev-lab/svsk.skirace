# SVSK Skirennen

Programm für Team-Skirennen des SC Söchtenau. Es gewinnt nicht das schnellste Team, sondern das Team, dessen Durchschnittszeit dem Gesamtschnitt aller Teams am nächsten kommt.

Das Programm ist eine einzelne Datei für Windows und Mac, ohne Installation und ohne Internet, mit zwei Oberflächen im Browser:

- **Verwaltung** (`/verwaltung`): Teams, Starter und Zeiten eingeben
- **Live-Ansicht** (`/live`): Zwischenstand für die Zuschauer auf einem zweiten Bildschirm

## Stand

| Baustein | Stand |
| --- | --- |
| Konzept | fertig, siehe [docs/konzept.md](docs/konzept.md) |
| Entwurf der Live-Ansicht | fertig, siehe [docs/mockup/live-ansicht.html](docs/mockup/live-ansicht.html) (herunterladen und im Browser öffnen) |
| Wertung | fertig und getestet, siehe `internal/race` |
| Verwaltung mit Speichern und Sicherungen | fertig und getestet |
| Live-Ansicht mit Siegerehrung | fertig und getestet |
| Programme für Windows und Mac | Testversionen lassen sich bauen, auf echten Geräten noch nicht geprüft |

Was noch mit der Rennleitung zu klären ist, steht in [docs/offene-fragen.md](docs/offene-fragen.md).

## Live-Ansicht

In der Verwaltung öffnet „Live-Ansicht öffnen“ ein eigenes Fenster. Auf den zweiten Bildschirm ziehen und doppelklicken, dann füllt es den ganzen Bildschirm. Ein weiterer Doppelklick oder Esc beendet das Vollbild.

- Jede Eingabe erscheint sofort. Nach einer Unterbrechung verbindet sich die Ansicht von selbst wieder.
- Gezeigt wird immer das Rennen, das in der Verwaltung ausgewählt ist.
- Bei mehr als 10 Teams wechselt die Ansicht alle 12 Sekunden die Seite.
- Die Siegerehrung wird in der Verwaltung unter „Ergebnis“ gesteuert und deckt die Plätze vom letzten bis zum ersten auf.

## Sicherungen

- **Sicherung speichern** legt das gewählte Rennen jederzeit als JSON-Datei im Download-Ordner ab, auch wenn das Programm selbst gerade nicht mehr läuft.
- **Sicherung laden** prüft die Datei und zeigt ihren Inhalt, bevor etwas geändert wird. Gibt es das Rennen schon, lässt es sich als Kopie laden oder ersetzen. Das Ersetzen kann rückgängig gemacht werden.
- Zusätzlich wird jede Eingabe sofort gespeichert. Bei Änderungen entsteht höchstens einmal pro Minute eine automatische Sicherung, die letzten 50 je Rennen bleiben erhalten. Der Ordner dafür steht in der Verwaltung unter „Rennen“. Auch diese Dateien lassen sich laden.

## Entwicklung

Benötigt wird [Go](https://go.dev/dl/) ab Version 1.25.

```bash
go run .
```

```bash
go test ./...
```

Programme für andere Systeme entstehen mit `GOOS` und `GOARCH`, zum Beispiel für Windows:

```bash
GOOS=windows GOARCH=amd64 go build -o dist/Skirennen.exe .
```

Der Quellcode ist auf Englisch, alles Sichtbare auf Deutsch.

Die Schriften Barlow und Bebas Neue stehen unter der SIL Open Font License, siehe `web/static/fonts/LICENSE.txt`.
