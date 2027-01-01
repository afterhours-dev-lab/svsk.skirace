# SVSK Skirennen

Programm für Team-Skirennen des SC Söchtenau. Es gewinnt nicht das schnellste Team, sondern das Team, dessen Durchschnittszeit dem Gesamtschnitt aller Teams am nächsten kommt.

Geplant ist eine einzelne Programmdatei für Windows und Mac, ohne Installation und ohne Internet, mit zwei Oberflächen im Browser:

- **Verwaltung** (`/verwaltung`): Teams, Starter und Zeiten eingeben
- **Live-Ansicht** (`/live`): Zwischenstand für die Zuschauer auf einem zweiten Bildschirm

## Stand

| Baustein | Stand |
| --- | --- |
| Konzept | fertig, siehe [docs/konzept.md](docs/konzept.md) |
| Entwurf der Live-Ansicht | fertig, siehe [docs/mockup/live-ansicht.html](docs/mockup/live-ansicht.html) (herunterladen und im Browser öffnen) |
| Wertung | fertig und getestet, siehe `internal/race` |
| Verwaltung | offen |
| Live-Ansicht | offen |
| Programme für Windows und Mac | offen |

Was noch mit der Rennleitung zu klären ist, steht in [docs/offene-fragen.md](docs/offene-fragen.md).

## Entwicklung

Benötigt wird [Go](https://go.dev/dl/) ab Version 1.25.

```bash
go test ./...
```

Der Quellcode ist auf Englisch, alles Sichtbare auf Deutsch.
