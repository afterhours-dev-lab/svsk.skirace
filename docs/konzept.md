# Konzept

## Ablauf

- Eine Programmdatei je für Windows und Mac. Ein Doppelklick startet das Programm und öffnet die Verwaltung im Browser.
- Verwaltung und Live-Ansicht haben eigene Adressen und lassen sich auf zwei Bildschirmen desselben Computers zeigen. Das Programm ist nur auf diesem Computer erreichbar.
- Jede Eingabe wird sofort gespeichert und erscheint sofort in der Live-Ansicht. Dazu kommen automatische Sicherungen.
- Jedes Rennen wird einzeln gespeichert.

## Wertung

1. **Teamschnitt:** Durchschnitt aller gewerteten Läufe des Teams.
2. **Gesamtschnitt:** Durchschnitt aller Teamschnitte. Jedes Team zählt gleich viel.
3. **Rangliste:** Der kleinste Abstand zum Gesamtschnitt gewinnt, egal ob schneller oder langsamer.

Gerechnet wird ohne Rundung, angezeigt werden Hundertstel. Bei exaktem Gleichstand teilen sich die Teams den Platz. Solange Läufe fehlen, ist der Stand vorläufig. Plätze gibt es erst, wenn drei Teams eine Zeit haben: Ein einzelnes Team trifft den Schnitt immer genau, zwei sind immer gleich weit entfernt.

## Verwaltung

- **Rennen:** Name, Tag- oder Nachtrennen, Starter pro Team, Läufe pro Starter, Regel für fehlende Läufe
- **Teams:** Name, Farbe, Starter
- **Zeiten:** Tabelle aus Startern und Läufen, mit der Tastatur bedienbar. Aus `11234` wird `1:12,34`.
- **Status je Lauf:** gewertet, nicht gestartet, ausgeschieden, disqualifiziert
- **Sicherheit:** Warnung bei unplausiblen Zeiten, Eingaben lassen sich rückgängig machen
- **Sicherung:** Jedes Rennen lässt sich jederzeit als JSON-Datei speichern und wieder laden, auch auf einem anderen Computer
- **Ausgabe:** CSV für Excel und druckbare Ergebnisliste

## Live-Ansicht

Der Entwurf liegt in [mockup/live-ansicht.html](mockup/live-ansicht.html).

- Der Gesamtschnitt steht als Tor in der Mitte und ist immer sichtbar.
- Jedes Team hat eine Spur. Der Skifahrer steht beim Teamschnitt: links schneller, rechts langsamer.
- Jeder Lauf ist ein Punkt mit der Nummer des Starters im Team. Das Band dahinter zeigt die Streuung vom schnellsten bis zum langsamsten Lauf.
- Die Spuren sind nach Platz sortiert. Der letzte Lauf ist umrandet und erscheint oben rechts mit Name und Team.
- Vor dem ersten Lauf steht dort die Startliste mit allen Startern und ihren Nummern sowie eine kurze Erklärung der Wertung.
- Der Kopfbereich wechselt zwischen Tag- und Nachtrennen.
- Zum Abschluss kann die Siegerehrung die Teams vom letzten bis zum ersten Platz aufdecken.

## Technik

- Go, weil daraus je System eine einzige Datei mit allen Webseiten, Schriften und Bildern entsteht
- Oberflächen in HTML, CSS und JavaScript ohne weitere Bausteine
- Ohne kostenpflichtiges Zertifikat zeigen Windows und Mac beim ersten Start eine Sicherheitswarnung. Dafür gibt es eine kurze Anleitung.

## Nicht in Version 1

Anbindung an Zeitmessanlagen, Veröffentlichung im Internet, Benutzerkonten und mehrere gleichzeitige Rennen.
