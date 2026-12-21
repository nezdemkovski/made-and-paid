<h1 align="center">
  <a href="https://madeandpaid.app/de"><img src=".github/assets/made-and-paid.svg" width="100%" alt="Made &amp; Paid"></a>
</h1>

<p align="center">
  <strong>Rechnungen und Buchhaltung mit KI für Selbstständige und kleine Teams.</strong><br>
  Führen Sie Ihr Unternehmen von überall. Arbeiten Sie direkt in der App oder verbinden Sie per MCP Ihren eigenen KI-Assistenten.
</p>

<p align="center">
  <a href="https://madeandpaid.app/de"><strong>Made &amp; Paid öffnen ↗</strong></a> &nbsp; · &nbsp;
  <a href="#ki-assistenten">KI-Assistenten</a> &nbsp; · &nbsp;
  <a href="#lokal-ausführen">Lokal ausführen</a> &nbsp; · &nbsp;
  <a href="#selbst-hosten">Selbst hosten</a> &nbsp; · &nbsp;
  <a href="CONTRIBUTING.md">Mitwirken</a>
</p>

<p align="center">
  <strong>Sprachen</strong> &nbsp; · &nbsp; <a href="README.md" lang="en">English</a> &nbsp; · &nbsp; <a href="README.cs.md" lang="cs">Čeština</a>
</p>

![Übersicht eines Demo-Unternehmens mit überfälligen Zahlungen, offenen Beträgen, Monatssummen und den letzten Rechnungen](public/dashboard.png)

## KI-Assistenten

Verbinden Sie unter **Einstellungen → KI-Assistenten** ChatGPT, Claude Code, Cursor oder einen
anderen Assistenten mit [MCP](mcpserver).

## Vom Angebot bis zur Zahlung

Aus einem angenommenen Angebot erstellen Sie eine Rechnung und senden Ihrem Kunden ein PDF oder einen
privaten Link. Für eine monatliche Pauschale richten Sie einmal eine wiederkehrende Rechnung ein. Zahlt ein
Kunde in zwei Raten, erfassen Sie die erste Zahlung und sehen den offenen Betrag, bis die zweite eingeht.

| Wenn Sie … möchten | Öffnen Sie … |
| --- | --- |
| wissen, was überfällig ist | **Übersicht** · Stellen Sie überfällige Rechnungen, Kontostände und eine Cashflow-Prognose für 30 Tage nebeneinander. Jedes Teammitglied richtet die Übersicht für jedes Unternehmen selbst ein. |
| einen Kontoauszug abgleichen | **Bank und Kasse** · Importieren Sie eine CSV-Datei und ordnen Sie eingehende und ausgehende Zahlungen Rechnungen und Ausgaben zu. |
| Belege vom Schreibtisch schaffen | **Belegeingang** · Laden Sie Belege hoch und machen Sie daraus Ausgaben. Die Originale bleiben angehängt. |
| den Lagerbestand verfolgen | **Lager** · Verfolgen Sie Lagerbewegungen beim Wareneingang und beim Ausstellen von Rechnungen. |
| sehen, wie der Monat gelaufen ist | **Auswertungen** · Vergleichen Sie, was Sie in Rechnung gestellt haben, mit dem, was tatsächlich eingegangen ist. |

## Unterstützte Länder

Sie können ein Unternehmen in **jedem Land** anlegen. Angebote, Rechnungen, wiederkehrende Rechnungen,
Ausgaben, Zahlungszuordnung, Lager und Finanzauswertungen funktionieren länderübergreifend. Das Land des
Unternehmens legt seine Buchhaltungswährung fest. Rechnungswährung und Dokumentsprache wählen Sie unabhängig
von der Sprache der Oberfläche: Englisch, Tschechisch oder Deutsch in der Variante für Deutschland oder
Österreich.

**Tschechien ist das erste Land mit einem [lokalen Steuermodul](support/tax/countries/cz).**

- Umsatzsteuererklärung, Kontrollmeldung und Zusammenfassende Meldung im EPO-XML-Format sowie Überwachung der Umsatzschwelle für die Umsatzsteuerpflicht.
- Schätzung von Einkommensteuer sowie Sozial- und Krankenversicherungsbeiträgen für Selbstständige (OSVČ).
- Firmensuche im ARES, Wechselkurse der ČNB, QR-Zahlungscodes, variable Symbole und Rechnungen im ISDOC-Format.
- Umsatzmeldung über EET 2.0 mit Einrichtung des Zertifikats und Status für jede Rechnung.

Für andere Länder stehen die gemeinsamen Buchhaltungswerkzeuge zur Verfügung. Die Wahl einer Währung oder
einer Kundenadresse schaltet keine lokalen Steuermeldungen frei.

## Lokal ausführen

Sie benötigen **Go**, **Node.js**, **pnpm** und **Docker Compose**. Die erforderliche Go-Version steht in
[go.mod](go.mod), die unterstützten Node.js-Versionen und die pnpm-Version in [package.json](package.json).

Compose startet PostgreSQL, Gotenberg für PDFs und Mailpit für Test-E-Mails. Die App selbst läuft direkt
auf Ihrem Rechner. Führen Sie diese Befehle im Stammverzeichnis eines frischen Klons aus.

Falls die Entwicklungsdienste bereits laufen, führen Sie vor dem Update `docker compose down` mit der alten Datei aus. Behalten Sie das Datenbank-Volume. Die Entwicklungsumgebung verwendet jetzt den Projektnamen `made-and-paid-dev`.

```sh
cp .env.example .env
docker compose -f compose.dev.yaml up -d --wait
pnpm install --frozen-lockfile
go run . key:generate
go run . migrate
pnpm run dev
```

Öffnen Sie [localhost:8000](http://localhost:8000) und erstellen Sie das Inhaberkonto.
Das Land des Unternehmens lässt sich später nicht ändern. Drücken Sie in der Übersicht
<kbd>N</kbd>, um eine Rechnung zu erstellen. Senden Sie sie an eine Testadresse und sehen Sie in
[Mailpit](http://localhost:8026) nach, was Ihr Kunde erhalten würde.

<details>
<summary><strong>Lokale Dienste und Ports</strong></summary>

| Prozess | Lokale Adresse | Gestartet durch |
| --- | --- | --- |
| Web-App | `localhost:8000` | `pnpm run dev` |
| Queue-Worker | Warteschlange in der Datenbank | `pnpm run dev` |
| Reverb | `localhost:8080` | `pnpm run dev` |
| Vite | `localhost:5173` | `pnpm run dev` |
| PostgreSQL | `127.0.0.1:5452` | Compose |
| Gotenberg | `127.0.0.1:3041` | Compose |
| Mailpit | SMTP auf Port `1026`, Postfach auf Port `8026` | Compose |

Um geplante Zahlungserinnerungen oder wiederkehrende Rechnungen auszuprobieren, führen Sie in einem zweiten
Terminal `go run . schedule:work` aus. Beim nächsten Mal genügt es, Compose und `pnpm run dev` zu starten.
Behalten Sie Ihre bestehende `.env` und den App-Schlüssel.

</details>

## Selbst hosten

### Docker Compose

Kopieren Sie `compose.yaml` aus dem Quellcodearchiv der [neuesten Version](https://github.com/nezdemkovski/made-and-paid/releases/latest) in einen leeren Ordner mit eindeutigem Namen.
Wenn Sie mit `MP_IMAGE` eine Version festlegen, verwenden Sie die Compose-Datei derselben Version.
Verwenden Sie Docker Compose mit Unterstützung für Volume-Unterpfade. Führen Sie dort diese Befehle aus.

```sh
docker compose up -d
docker compose ps
```

Öffnen Sie http://localhost:8000 und erstellen Sie das Inhaberkonto, bevor Sie anderen Zugriff geben.
Prüfen Sie `/up` und nach einer Minute `/api/health/progress`. Bei Startproblemen hilft
`docker compose logs init rustfs bucket migrate`. RustFS speichert hochgeladene Dateien im privaten
S3-Bucket `made-and-paid` auf dem Volume `storage`. Compose legt den Bucket automatisch an.
Der S3-Endpunkt ist nur im Compose-Netzwerk erreichbar.

In der Datei `.env` können Sie mit `MP_IMAGE` eine Version festlegen (Standard `ghcr.io/nezdemkovski/made-and-paid:latest`).
Für einen Reverse Proxy setzen Sie `MP_URL` auf die externe Adresse mit Port und
`MP_TRUSTED_PROXIES` auf die Proxy-Adresse. Ändern Sie `MP_BIND` nur, wenn der Proxy
`127.0.0.1:8000` nicht erreicht. Die App antwortet nur unter dem Host aus `MP_URL` und dessen
Subdomains. Weitere Hostnamen oder IP-Adressen tragen Sie durch Kommas getrennt in
`MP_TRUSTED_HOSTS` ein. Verwenden Sie `*` nur hinter einem Proxy mit eigener Anmeldung. Sonst kann
ein gefälschter Host in Links zum Zurücksetzen des Passworts gelangen. Links zu Dokumenten und
Einladungen verwenden die Adresse, unter der Sie die App geöffnet haben. Versenden Sie sie daher
unter einer Adresse, die der Empfänger erreichen kann. Für den E-Mail-Versand setzen Sie `MP_SMTP_URL` und `MP_MAIL_FROM`.
Ohne systemweiten E-Mail-Versand können Sie Einladungslinks manuell teilen. Zum Zurücksetzen
des Passworts ist der systemweite Versand erforderlich. Für Rechnungen und Angebote kann jedes
Unternehmen einen eigenen SMTP-Server einrichten.

Bei einer HTTPS-Adresse in `MP_URL` aktiviert Compose MCP automatisch. Verbinden Sie Ihren Assistenten
unter **Einstellungen → KI-Assistenten**. Bei HTTP bleibt MCP deaktiviert. Mit `MCP_ENABLED=false`
schalten Sie MCP auch bei HTTPS aus.

Nutzen Sie unverschlüsseltes HTTP nur in einem vertrauenswürdigen Netzwerk. Außer auf localhost
kann der Browser den Seitenverlauf über HTTP nicht verschlüsseln. An einem gemeinsam genutzten Computer kann die
Zurück-Schaltfläche daher auch nach dem Abmelden zuvor geöffnete Seiten zeigen. Schließen Sie den Tab, wenn Sie fertig sind.

Führen Sie vor einem Update `docker compose down` ohne `-v` aus. Sichern Sie alle drei Volumes
zusammen (`config` mit dem Schlüssel, `database` und `storage`).
Schützen Sie die Sicherung vor fremdem Zugriff. Führen Sie `docker compose pull` und danach
`docker compose up -d` aus. Migrationen laufen automatisch. Zur Wiederherstellung stoppen Sie
die Dienste und stellen alle Volumes mit den passenden Image-Versionen vor dem Neustart wieder her.

### Weitere Installationsmöglichkeiten

Bauen Sie die App mit dem [Dockerfile](Dockerfile) oder installieren Sie das [Helm-Chart](charts/made-and-paid).
Die [Compose-Datei](compose.dev.yaml) stellt Dienste für die lokale Entwicklung bereit. E-Mails bleiben dort in Mailpit.

```sh
docker build --build-arg VITE_SOURCE_REVISION="$(git rev-parse HEAD)" -t made-and-paid .
docker run --rm -e APP_ENV=local made-and-paid key:generate --show
```

Bauen Sie das Image aus einem Checkout ohne lokale Änderungen. Der Link **Quellcode** im Kontomenü öffnet
dann genau diese Revision auf GitHub. Für einen Fork übergeben Sie
`--build-arg VITE_SOURCE_REPOSITORY=https://github.com/OWNER/REPO` ohne Schrägstrich am Ende.
Der Release-Workflow setzt beide Werte automatisch.

Der einmalige Schlüsselgenerator läuft im lokalen Modus, damit er schon vor der Einrichtung der Datenbank
funktioniert. Speichern Sie den erzeugten `APP_KEY` **einmal pro Installation** in Ihrem Secret-Manager und
bewahren Sie ihn zusammen mit Ihren Backups auf. Alle Prozesse brauchen denselben Schlüssel und Zugriff auf
dieselbe Datenbank und dieselben Dateien.

- Setzen Sie `APP_ENV=production`, `APP_DEBUG=false` und `APP_URL` auf Ihre öffentliche HTTPS-Adresse.
- Setzen Sie `SESSION_DRIVER=database`, `CACHE_STORE=database` und `QUEUE_CONNECTION=database`.
- Konfigurieren Sie `DATABASE_URL`, dauerhaften Dateispeicher, `PDF_SERVICE_URL` und den E-Mail-Versand.
  Verwenden Sie Adressen, die aus den Containern erreichbar sind. Siehe [Umgebungsvariablen](.env.example)
  und [Helm-Werte](charts/made-and-paid/values.yaml).
- Führen Sie `migrate --force` aus, bevor Sie die neue Version starten. Beschränken Sie den Zugriff,
  bis das Inhaberkonto im Browser oder mit `owner:create` erstellt wurde. Wer sich zuerst registriert,
  wird Inhaber. Mit `ALLOW_SIGNUP=false` benötigen weitere Benutzer eine Einladung.
- Aktivieren Sie die öffentliche Startseite mit `LANDING_ENABLED=true` oder in Helm mit `landingEnabled=true`.
- Um Besuche mit [Plausible](https://plausible.io) zu zählen, setzen Sie `PLAUSIBLE_URL` auf dessen Adresse.
  Legen Sie dort eine Website an, die nach dem Host aus `APP_URL` benannt ist. Ohne diese Variable werden
  keine Analysedaten gesendet.

| Dasselbe Image ausführen als | Container-Argumente |
| --- | --- |
| Webserver | Standardbefehl, Port `8000` |
| Hintergrund-Worker | `queue:work` |
| Scheduler | `schedule:work` |
| Live-Aktualisierungen | `reverb:start`, wenn Sie Reverb nutzen |

> [!IMPORTANT]
> Wenn in Ihrer Entwicklungsdatenbank nur ein Teil der ursprünglichen Migrationen gelaufen ist, sichern Sie
> sie und führen Sie alle Migrationen aus dem letzten Build vor der Zusammenführung aus. Der neue Build
> überspringt das Anlegen des Schemas, wenn die initiale Migration bereits erfasst ist.

### Kubernetes

Verwenden Sie eine externe PostgreSQL-Datenbank mit Unterstützung für `uuidv7()`. Legen Sie vor der Installation
im Namespace des Releases das Secret `made-and-paid-env` an. Das Chart benötigt standardmäßig
`APP_KEY`, `DATABASE_URL`, `PDF_SERVICE_TOKEN`, `AWS_ACCESS_KEY_ID` und `AWS_SECRET_ACCESS_KEY`.
Einstellungen für Speicher, SMTP und Proxy finden Sie in [values.yaml](charts/made-and-paid/values.yaml).

Setzen Sie `IMAGE_REPOSITORY` und `IMAGE_TAG` auf ein veröffentlichtes Image und ersetzen Sie die
Beispieldomain und die E-Mail-Adresse.

```sh
helm upgrade --install made-and-paid ./charts/made-and-paid \
  --set-string appUrl=https://billing.example.com \
  --set-string config.mailFromAddress=billing@example.com \
  --set-string image.repository="$IMAGE_REPOSITORY" \
  --set-string image.tag="$IMAGE_TAG" --wait
```

Veröffentlichte Charts legen die Anwendung und den Migrations-Job auf die Version des Releases fest.
Das Chart aus dem Quellcode verwendet standardmäßig `latest`. Mit `image.tag` legen Sie einen bestimmten Build fest.
Helm führt die Migrationen vor der Installation und vor jedem Upgrade aus und gibt den Befehl zum Anlegen
des ersten Inhabers aus. Nur für lokales HTTP setzen Sie `mcp.enabled=false`.

Die [Railway-Konfiguration](.railway) verwendet die Domain- und E-Mail-Einstellungen des gehosteten Dienstes.
Für das Selbst-Hosting können Sie sie komplett ignorieren.

## Integrationen

**HTTP-API** · Erstellen Sie in Ihrer lokalen Instanz Zugangsdaten unter
[Einstellungen → API-Zugangsdaten](http://localhost:8000/settings/user/api-credentials). Tauschen Sie sie über
`POST /api/oauth/token` gegen ein Bearer-Token und verwenden Sie es für `/api/accounts/{account}`.
Sehen Sie sich die [API-Routen](routes/api.go) an oder abonnieren Sie Webhooks.

**MCP** · Richten Sie Ihren [KI-Assistenten](#ki-assistenten) auf `https://your-domain.example/mcp` ein und melden Sie sich per OAuth an.

## Aufbau des Projekts

[Laravel for Go](https://laravel.com/go/docs) liefert eine [Inertia](https://inertiajs.com/)-App aus,
die mit React und TypeScript gebaut ist. [GOBL](https://gobl.org/) übernimmt die Finanzberechnungen.

Einstiegspunkte sind der [Architekturleitfaden](AGENTS.md), die [Domain-Aktionen](actions) und die
[Berechnungsbibliothek](support/tax). Der [Leitfaden für Beiträge](CONTRIBUTING.md) beschreibt die lokalen
Prüfungen und die [Beitragsvereinbarung](CLA.md). Bitte [melden Sie Sicherheitslücken vertraulich](SECURITY.md).

## Haftungsausschluss

Made & Paid hilft Ihnen, Rechnungen zu erstellen, Aufzeichnungen zu führen und Steuern zu berechnen. Es ersetzt
keine Buchhaltungs-, Steuer- oder Rechtsberatung.

- **Bevor Sie eine Rechnung ausstellen oder eine Erklärung abgeben**, prüfen Sie die Angaben, die steuerliche
  Behandlung und die Summen. Prüfen Sie von einem KI-Assistenten vorgeschlagene Änderungen, bevor Sie sie freigeben.
- **Wenn Sie eine Erklärung exportieren**, müssen Sie sie trotzdem selbst einreichen und sich vergewissern, dass
  die Finanzverwaltung sie angenommen hat. Bewahren Sie Ihre Unterlagen so lange auf, wie es die für Ihr
  Unternehmen geltenden Vorschriften verlangen.
- **Wenn Sie selbst hosten**, sichern Sie den Zugang ab, installieren Sie Updates und sichern Sie Ihre Datenbank,
  hochgeladene Dateien und den Verschlüsselungsschlüssel (`APP_KEY`). Bewahren Sie den Schlüssel getrennt auf
  und testen Sie, ob Sie alles wiederherstellen können.

Gemäß der AGPL wird Made & Paid, soweit gesetzlich zulässig, „wie besehen“ und ohne Gewährleistung bereitgestellt.
Die Haftungsbeschränkungen, auch für verlorene oder fehlerhafte Daten, regeln die
[Abschnitte 15–17 der Lizenz](LICENSE#L587-L617). Geltendes Recht oder eine schriftliche Vereinbarung können
Ihnen weitere Rechte einräumen.

## Lizenz

Copyright © 2026 Yuri Nezdemkovski und Mitwirkende.

Made & Paid ist freie Software unter der [GNU Affero General Public License, ausschließlich Version 3](LICENSE)
(`AGPL-3.0-only`). Sie dürfen es für Ihr eigenes Unternehmen betreiben oder unter dieser Lizenz kostenpflichtiges
Hosting anbieten. Wenn Sie das Programm ändern, müssen Sie allen, die über ein Netzwerk mit Ihrer geänderten
Version interagieren, deutlich sichtbar kostenlosen Zugang zum zugehörigen Quellcode anbieten. Wenn Sie Builds
verbreiten, beachten Sie außerdem Abschnitt 6.

Für Material von Dritten gelten dessen eigene Bedingungen. Siehe die Lizenzhinweise zu [shadcn UI](LICENSES/shadcn.txt),
[DM Sans](LICENSES/dm-sans.txt), [Bricolage Grotesque](LICENSES/bricolage-grotesque.txt),
[Bodoni Moda](LICENSES/bodoni-moda.txt)
und [IBM Plex Sans](resources/fonts/LICENSE).

Das Docker-Image enthält die Lizenzhinweise der Go-Abhängigkeiten unter `/app/LICENSES/go`. Der Quellcode von
`go-cleanhttp` und `go-retryablehttp` ist unter der MPL-2.0 in den jeweiligen Verzeichnissen unter
`/app/LICENSES/go/github.com/hashicorp/` verfügbar. Die Lizenzhinweise für das Browser-Bundle finden Sie in
Ihrer Installation unter `/build/third-party-licenses.md`.

Alternative Bedingungen beschreibt die [kommerzielle Lizenz](COMMERCIAL.md). Für die Verwendung von Name und
Logo gelten die [Markenrichtlinien](TRADEMARK.md).

<p align="center">
  <img src="resources/js/components/layout/cats/web/rest.svg" width="120" alt="">
</p>
