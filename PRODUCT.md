# Repoan-CLI

## Zweck
Repoan gibt Entwicklerteams ein schnelles, sprachunabhängiges Werkzeug ohne Netzzugang. Es fotografiert Repository-Strukturen und prüft sie auf Hygiene- und Sicherheitsprobleme, lokal und als verlässliches Gate in CI.

## Nutzer
- **Entwicklerinnen und Entwickler, lokal:** `repoan init`, dann `repoan tree` oder `repoan structure`, um ein Repository zu dokumentieren oder Kontext für LLMs aufzubereiten; `repoan analyze` vor dem Push.
- **Pflegende von CI-Pipelines:** `repoan analyze --format sarif --out results.sarif --fail-on high` im Pipeline-Job, dann Upload zu GitHub Code Scanning. Der Build schlägt ab der gewählten Schwere fehl; bekannte Funde werden über eine Baseline ausgeblendet.
- **Architekturverantwortliche:** `repoan structure` und `repoan rules` für Modulabhängigkeiten, Zyklen und Cluster-Kennzahlen, als JSON oder Mermaid.

## Erfolgskriterien
- `repoan analyze --fail-on <s>` endet mit Exit-Code 1, sobald mindestens ein Fund mit Schwere ≥ `<s>` vorliegt, sonst mit 0. Das gilt in allen Ausgabeformaten (text, md, json, sarif) und ist durch Tests abgedeckt.
- Jeder in `docs/cli_reference.md` dokumentierte Exit-Code (0 bis 5) wird in mindestens einem Test ausgelöst.
- Zwei Läufe von `analyze --format json` und `--format sarif` auf einem unveränderten Repository liefern byte-gleiche Ausgaben, auf Linux und Windows mit identischen Pfaden (Schrägstriche).
- Eine von `repoan` erzeugte SARIF-Datei wird von `github/codeql-action/upload-sarif` in einem CI-Job ohne Fehler angenommen.
- Ein Fixture-Satz mit `.env.example`, `.env.sample`, `id_rsa.pub` und einem Verzeichnis `.env/` erzeugt 0 Sicherheitsfunde. `.env`, `id_rsa` und `server.pem` erzeugen jeweils genau einen.
- Ein Fund, dessen Fingerprint in `.repoan/baseline.json` steht, löst `--fail-on` nicht aus.
- `npm run check` (go vet und go test) läuft in CI bei jedem Pull Request und ist grün.
- Ein getaggter Release `v0.x.y` liefert Binaries für 6 Ziele (linux, darwin, windows × amd64, arm64) samt `checksums.txt`.

## Nicht-Ziele
- Kein SaaS, kein Konto, keine Telemetrie, kein Netzzugriff zur Laufzeit.
- Kein Ersatz für CodeQL, Dependabot oder vollständiges Secret-Scanning mit Prüfung von Dateiinhalten durch Entropie oder Provider-Muster, vorerst.
- Kein Plugin-System und keine Policy-Engine vor v1.0.
- Keine Analyse von Git-Historie, nur der aktuelle Arbeitsstand.
- Keine grafische Oberfläche.

## Leitplanken
- Immer: deterministische Ausgaben, sortiert nach Pfad und Regel-ID, Pfade relativ zur Repository-Wurzel mit `/`.
- Immer: jede Verhaltensänderung kommt mit einem Test; `npm run check` ist grün, bevor gemergt wird.
- Immer: README und `docs/cli_reference.md` werden im selben Pull Request wie das Verhalten aktualisiert.
- Immer: Fehler erzeugen einen dokumentierten Exit-Code; kein `panic` bei unlesbaren oder kaputten Dateien.
- Erst fragen: neue Abhängigkeiten; Änderungen an Regel-IDs, Exit-Codes, Config-Schema (`version: 1`) oder JSON- und SARIF-Struktur; neue Befehle; Release-Tags.
- Erst fragen: Regeln, die Dateiinhalte lesen (Größenlimit und Laufzeit festlegen).
- Nie: gefundene Geheimnisse im Klartext ausgeben oder speichern (Evidence immer gekürzt oder maskiert).
- Nie: Symlinks aus dem Repository heraus folgen; Netzwerkzugriffe zur Laufzeit.
- Nie: Binaries (z. B. `repoan.exe`) ins Repository einchecken.

## Technik
- **Plattform:** Kommandozeilenwerkzeug, cross-platform (Linux, macOS, Windows), statisch gebaut (`CGO_ENABLED=0`).
- **Sprache:** Go; eine einzige Versionsangabe in `go.mod`, CI, CONTRIBUTING und `docs/architecture.md` (siehe Offene Fragen). Cobra für die Befehle, `yaml.v3` für die Config, `go-gitignore` für Ignore-Regeln.
- **Daten:** keine Datenbank. Config in `.repoan/config.yml` (versioniert, `version: 1`), Baseline in `.repoan/baseline.json`, Berichte in `.repoan/reports/` (gitignored).
- **Aufbau:** `cmd/` für die Befehle, `internal/scan` für den Scanner, `internal/analyze` für die Regeln über das Interface `Analyzer`, `internal/structure` für den Abhängigkeitsgraphen, `internal/output` für die Formatierer, `internal/model` für Fund, Fingerprint und Snapshot.
- **Verteilung:** GitHub Releases über GoReleaser (`.goreleaser.yaml`), Versionen und Changelog über release-please (SemVer, 0.x bis zur stabilen Regel-API), zusätzlich `go install`.
- **Tests:** `go test ./...` mit Fixtures in temporären Verzeichnissen; Benchmark `internal/scan/bench_test.go`.
- **Prüfskript:** `package.json` mit `"check": "go vet ./... && go test ./..."`; CI ruft `npm run check` auf.
- **Regel-IDs:** bestehende IDs (`REP-SEC-001`, `REP-HYG-001`, Strukturregeln) sind ab v0.1.0 eingefroren.

## Meilensteine
### M1: Verlässliches CI-Gate, Release v0.1.0
- Ergebnis: `repoan analyze` ist in CI verlässlich. Schwellen-Logik, Exit-Codes und die Sicherheitsregel sind korrekt und getestet, das Prüfskript läuft in CI, v0.1.0 ist mit Binaries veröffentlicht.
- Abnahmekriterien:
  - `package.json` mit Skript `check` existiert; CI (`.github/workflows/ci.yml`) führt `npm run check` aus und ist grün.
  - `go.mod` ist aufgeräumt (direkte Abhängigkeiten nicht `// indirect`); die Go-Version ist in `go.mod`, `ci.yml`, `release.yml`, CONTRIBUTING und `docs/architecture.md` identisch.
  - `--fail-on high` endet mit 1 bei einem `high`- oder `critical`-Fund und mit 0 bei nur `medium`, in den Formaten text, md, json und sarif (Tests in `cmd/`).
  - `--fail-on` akzeptiert nur die Schweregrade aus `internal/model/finding.go` (plus `none`); andere Werte enden mit Exit-Code 3.
  - Ein unbekanntes `--format` endet mit Exit-Code 3; `--out` funktioniert auch für text und md.
  - Kein Git-Repository endet mit 5 (wo verlangt), Dateisystemfehler mit 4 (Tests vorhanden).
  - Die Fixtures aus den Erfolgskriterien liefern die erwarteten Sicherheitsfunde (keine Fehlalarme bei `.env.example`, `id_rsa.pub`, Verzeichnissen).
  - Die README enthält kein Feature, das der Code nicht umsetzt (Binärerkennung umgesetzt oder Aussage entfernt; `rules` in `docs/cli_reference.md` dokumentiert).
  - `repoan.exe` ist entfernt und `*.exe` in `.gitignore`; `SECURITY.md` nennt eine echte Kontaktadresse.
  - Der Tag `v0.1.0` erzeugt über `release.yml` Binaries für 6 Ziele.
- Appetit: zwei Sprints.

### M2: Baseline und plattformgleiche Ausgaben
- Ergebnis: Teams können `repoan` in bestehenden Repositories einführen, ohne alle Altfunde sofort zu beheben. Die Ergebnisse sind unter Windows und Linux gleich.
- Abnahmekriterien:
  - `repoan baseline` (oder `analyze --update-baseline`) schreibt die Fingerprints aller aktuellen Funde sortiert nach `.repoan/baseline.json`.
  - Funde aus der Baseline erscheinen nicht in der Ausgabe und lösen `--fail-on` nicht aus; neue Funde schon (Test).
  - `FileItem.Path` und alle Fund-Pfade verwenden `/`, in `snapshot`, `tree --format json` und `analyze` (Test mit Windows-artigen Pfaden).
  - Die Config wird relativ zur Git-Wurzel geladen, auch beim Aufruf aus einem Unterverzeichnis (Test).
  - Verschachtelte `.gitignore`-Dateien werden berücksichtigt (Test).
  - Ein unlesbares Verzeichnis bricht den Scan nicht ab, sondern erscheint als Warnung (Test).
  - CI-Job: der SARIF-Upload der eigenen Analyse zu GitHub Code Scanning läuft ohne Fehler.
  - `repoan doctor` prüft auch, ob die Config gültig ist (parsebar, bekannte Regelnamen).
- Appetit: zwei Sprints.

### M3: Leichte Einbindung (Kandidat, nach M2 bestätigen)
- Ergebnis: `repoan` lässt sich mit einer Zeile in GitHub Actions nutzen und über einen Paketmanager installieren.
- Abnahmekriterien:
  - Eine GitHub Action (eigenes Repo oder `action.yml`) installiert `repoan` aus dem Release und führt `analyze` mit SARIF-Upload aus; Beispiel in der README.
  - Mindestens ein Paketmanager (Homebrew-Tap oder winget) ist in `.goreleaser.yaml` eingerichtet.
  - Ein Lauf gegen ein Repository mit ≥ 100.000 Dateien ist dokumentiert (Dauer, Speicher); der Benchmark läuft in CI.
- Appetit: ein Sprint.

## Offene Fragen
- Projektprofil: Die Plattform kennt keinen Typ „CLI“. – Vorschlag: Typ `library`, Phase `mvp`, Versionierung SemVer 0.x über release-please.
- Welche Go-Version gilt: 1.25 (`go.mod`) oder 1.22 (CI, Docs)? – Vorschlag: die in `go.mod` stehende 1.25 überall, CI per `go-version-file: go.mod`.
- Positionierung: eher lokales Entwicklerwerkzeug oder CI-Sicherheits-Gate (vgl. `docs/todo.md`)? – Vorschlag: CI-Gate zuerst (M1, M2), lokale Nutzung profitiert mit.
- Sollen Sicherheitsregeln künftig Dateiinhalte prüfen (z. B. Private-Key-Header)? – Vorschlag: nicht vor M2; danach als eigene Regel mit Größenlimit und maskierter Evidence.
- Bleibt das Regel-ID-Schema `REP-SEC-001` oder kommt `REP001` wie in `docs/todo.md`? – Vorschlag: das bestehende Schema behalten und ab v0.1.0 einfrieren.
- Was passiert mit `docs/todo.md` (Chat-Protokoll)? – Vorschlag: durch eine kurze `docs/roadmap.md` ersetzen, die auf diese PRODUCT.md verweist.
- Welche Kontaktadresse kommt in `SECURITY.md`? – Vorschlag: GitHub Private Vulnerability Reporting aktivieren und darauf verweisen.
- Soll `structure` (Strukturfunde) standardmäßig in `analyze` aktiv sein? Die Default-Config aktiviert es, die eingecheckte `.repoan/config.yml` nicht. – Vorschlag: standardmäßig aus, bis es weniger Fehlalarme gibt; per Config einschaltbar.
- Sollen `yaml.v3` und `go-gitignore` ersetzt werden (nicht mehr gepflegt)? – Vorschlag: in M2 prüfen; Wechsel auf `go.yaml.in/yaml/v3` nur nach Freigabe.
