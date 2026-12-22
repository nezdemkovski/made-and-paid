<h1 align="center">
  <a href="https://madeandpaid.app/cs"><img src=".github/assets/made-and-paid.svg" width="100%" alt="Made &amp; Paid"></a>
</h1>

<p align="center">
  <strong>Fakturace a účetní evidence s AI pro OSVČ a malé týmy.</strong><br>
  Řiďte firmu odkudkoli. Pracujte přímo v aplikaci nebo si přes MCP připojte vlastního AI asistenta.
</p>

<p align="center">
  <a href="https://madeandpaid.app/cs"><strong>Otevřít Made &amp; Paid ↗</strong></a> &nbsp; · &nbsp;
  <a href="#ai-asistenti">AI asistenti</a> &nbsp; · &nbsp;
  <a href="#lokální-spuštění">Spustit lokálně</a> &nbsp; · &nbsp;
  <a href="#provoz-na-vlastním-serveru">Vlastní server</a> &nbsp; · &nbsp;
  <a href="CONTRIBUTING.md">Jak přispět</a>
</p>

<p align="center">
  <strong>Jazyky</strong> &nbsp; · &nbsp; <a href="README.md" lang="en">English</a> &nbsp; · &nbsp; <a href="README.de.md" lang="de">Deutsch</a>
</p>

![Přehled ukázkové firmy s fakturami po splatnosti, částkou k inkasu, měsíčními součty a posledními fakturami](public/dashboard.png)

## AI asistenti

V **Nastavení → AI asistenti** připojte ChatGPT, Claude Code, Cursor nebo jiného asistenta
s podporou [MCP](mcpserver).

## Od nabídky po zaplacení

Z přijaté nabídky vystavíte fakturu a pošlete zákazníkovi PDF nebo soukromý odkaz.
Pokud účtujete měsíční paušál, stačí jednou nastavit pravidelnou fakturaci. Když zákazník platí
na dvě splátky, po zapsání první úhrady uvidíte zbývající částku až do úplného zaplacení.

| Když potřebujete… | Otevřete… |
| --- | --- |
| Zjistit, kdo je v prodlení | **Přehled** · Dejte si vedle sebe faktury po splatnosti, zůstatky na účtech a výhled cash flow na 30 dní. Každý člen týmu si může přehled uspořádat pro každou firmu zvlášť. |
| Spárovat platby z výpisu | **Banka a pokladna** · Nahrajte výpis ve formátu CSV a spárujte příchozí i odchozí platby s fakturami a náklady. |
| Zpracovat účtenky | **Doklady ke zpracování** · Nahrajte účtenky a vytvořte z nich náklady. Originály zůstanou v příloze. |
| Zjistit, co je na skladě | **Sklad** · Sledujte pohyby zásob při příjmu zboží a vystavování faktur. |
| Vyhodnotit uplynulý měsíc | **Statistiky** · Porovnejte, kolik jste vyfakturovali a kolik vám skutečně přišlo na účet. |

## Podporované země

Firmu můžete založit **v kterékoli zemi**. Všude máte k dispozici nabídky, faktury, pravidelnou
fakturaci, evidenci nákladů, párování plateb, sklad a finanční přehledy. Země firmy určuje její
účetní měnu. Měnu faktury a jazyk dokladu volíte nezávisle na tom, zda aplikaci používáte
v češtině, angličtině nebo němčině, a to v německé i rakouské variantě.

**Česko je první zemí s [vlastním daňovým modulem](support/tax/countries/cz).**

- Přiznání k DPH, kontrolní a souhrnné hlášení ve formátu XML pro EPO a sledování obratu pro registraci k DPH.
- Průběžný odhad daně z příjmů a pojistného na sociální a zdravotní pojištění pro OSVČ.
- Vyhledávání firem v ARES, kurzy ČNB, QR platby, variabilní symboly a faktury ve formátu ISDOC.
- Evidence tržeb v EET 2.0 včetně nastavení certifikátu a sledování stavu u každé faktury.

Firmy z ostatních zemí mohou používat všechny společné nástroje pro účetní evidenci.
Volbou měny ani zadáním adresy zákazníka se místní daňové výkazy nezpřístupní.

## Lokální spuštění

Potřebujete **Go**, **Node.js**, **pnpm** a **Docker Compose**. Požadovanou verzi Go najdete
v [go.mod](go.mod), podporované verze Node.js a verzi pnpm v [package.json](package.json).

Compose spustí PostgreSQL, Gotenberg pro tvorbu PDF a Mailpit pro testovací emaily.
Samotná aplikace poběží přímo na vašem počítači. Po naklonování repozitáře spusťte
v jeho kořenovém adresáři následující příkazy.

Pokud už vývojové služby běží, před aktualizací spusťte `docker compose down` se starým souborem. Svazek databáze zachovejte. Vývojové prostředí nyní používá název projektu `made-and-paid-dev`.

```sh
cp .env.example .env
docker compose -f compose.dev.yaml up -d --wait
pnpm install --frozen-lockfile
go run . key:generate
go run . migrate
pnpm run dev
```

Otevřete [localhost:8000](http://localhost:8000) a založte účet vlastníka. Zemi firmy později nelze změnit.
Na přehledu stiskněte <kbd>N</kbd>
pro vytvoření faktury. Pošlete ji na zkušební adresu a v [Mailpitu](http://localhost:8026)
se podívejte, co by zákazník dostal.

<details>
<summary><strong>Lokální služby a porty</strong></summary>

| Proces | Lokální adresa | Spouští se přes |
| --- | --- | --- |
| Webová aplikace | `localhost:8000` | `pnpm run dev` |
| Zpracování úloh na pozadí | Fronta v databázi | `pnpm run dev` |
| Reverb | `localhost:8080` | `pnpm run dev` |
| Vite | `localhost:5173` | `pnpm run dev` |
| PostgreSQL | `127.0.0.1:5452` | Compose |
| Gotenberg | `127.0.0.1:3041` | Compose |
| Mailpit | SMTP na portu `1026`, schránka na portu `8026` | Compose |

Pokud chcete vyzkoušet plánované upomínky nebo pravidelné faktury, spusťte v druhém terminálu
`go run . schedule:work`. Příště stačí znovu spustit Compose a `pnpm run dev`.
Ponechte si stávající soubor `.env` i klíč aplikace.

</details>

## Provoz na vlastním serveru

### Docker Compose

Z archivu zdrojového kódu [nejnovějšího vydání](https://github.com/nezdemkovski/made-and-paid/releases/latest) zkopírujte `compose.yaml` do prázdné složky s jedinečným názvem.
Pokud v `MP_IMAGE` určíte konkrétní verzi, použijte soubor Compose ze stejného vydání.
Použijte Docker Compose s podporou podcest ve svazcích. Ve složce spusťte tyto příkazy.

```sh
docker compose up -d
docker compose ps
```

Otevřete http://localhost:8000 a vytvořte účet vlastníka, než povolíte přístup ostatním.
Ověřte `/up` a po minutě `/api/health/progress`. Při potížích spusťte
`docker compose logs init rustfs bucket migrate`. RustFS ukládá soubory do soukromého
bucketu S3 `made-and-paid` na svazku `storage`. Compose ho vytvoří automaticky.
Rozhraní S3 je dostupné pouze uvnitř sítě Compose.

V souboru `.env` můžete pomocí `MP_IMAGE` zvolit konkrétní obraz (výchozí je `ghcr.io/nezdemkovski/made-and-paid:latest`).
Pro reverzní proxy nastavte `MP_URL` na vnější adresu včetně portu a `MP_TRUSTED_PROXIES`
na adresu proxy. `MP_BIND` změňte jen tehdy, když proxy nedosáhne na `127.0.0.1:8000`.
Aplikace odpovídá jen na adrese z `MP_URL` a jejích subdoménách. Další názvy hostitelů nebo IP adresy
uveďte oddělené čárkami v `MP_TRUSTED_HOSTS`. Hodnotu `*` použijte jen za proxy s vlastním přihlášením.
Jinak se podvržená adresa může dostat do odkazů pro obnovu hesla.
Pro odesílání e-mailů nastavte `MP_SMTP_URL` a `MP_MAIL_FROM`.
Bez systémové pošty sdílejte odkazy na pozvánky ručně. Pro obnovu hesla je systémová pošta nutná.
Pro faktury a nabídky si firma může nastavit vlastní SMTP server.
Je-li v `MP_URL` veřejná adresa, vedou na ni vždy odkazy na doklady, pozvánky a kalendáře.
Jinak zákazník v emailu místo odkazu dostane PDF.

Pokud v `MP_URL` uvedete adresu s HTTPS, Compose automaticky zapne MCP. Asistenta připojíte
v **Nastavení → AI asistenti**. Přes HTTP zůstává MCP vypnuté. Na HTTPS ho vypnete pomocí `MCP_ENABLED=false`.

Nešifrované HTTP používejte jen v důvěryhodné síti. Kromě localhostu přes něj prohlížeč neumí šifrovat
historii stránek, takže na sdíleném počítači může tlačítko Zpět i po odhlášení ukázat dříve otevřené stránky. Po práci zavřete kartu.

Před aktualizací spusťte `docker compose down` bez `-v`. Zálohujte společně všechny tři svazky
(`config` se šifrovacím klíčem, `database` a `storage`).
Zálohu chraňte před cizím přístupem. Spusťte `docker compose pull` a pak `docker compose up -d`.
Migrace proběhnou automaticky. Při obnově zastavte služby, obnovte všechny svazky a
před spuštěním nastavte odpovídající verze obrazů.

### Další možnosti nasazení

Aplikaci můžete sestavit pomocí [Dockerfile](Dockerfile) nebo nasadit přes [Helm chart](charts/made-and-paid).
[Konfigurace Compose](compose.dev.yaml) slouží k lokálnímu vývoji. Emaily zůstávají v Mailpitu.

```sh
docker build --build-arg VITE_SOURCE_REVISION="$(git rev-parse HEAD)" -t made-and-paid .
docker run --rm -e APP_ENV=local made-and-paid key:generate --show
```

Obraz sestavujte z repozitáře bez místních změn. Odkaz **Zdrojový kód** v nabídce účtu pak
na GitHubu otevře přesně tu revizi, ze které jste obraz sestavili. Pokud používáte fork, přidejte
`--build-arg VITE_SOURCE_REPOSITORY=https://github.com/OWNER/REPO` bez lomítka na konci.
Při vydání nové verze nastaví GitHub Actions obě hodnoty automaticky.

Generátor klíče běží v lokálním režimu, takže ho můžete spustit ještě před nastavením databáze.
Klíč `APP_KEY` vygenerujte **jednou pro každou instalaci**. Uložte ho do správce tajných údajů
a zahrňte ho do plánu zálohování. Všechny procesy potřebují stejný klíč a přístup ke stejné databázi a souborům.

- Nastavte `APP_ENV=production`, `APP_DEBUG=false` a do `APP_URL` zadejte veřejnou HTTPS adresu aplikace.
- Nastavte `SESSION_DRIVER=database`, `CACHE_STORE=database` a `QUEUE_CONNECTION=database`.
- Nastavte `DATABASE_URL`, trvalé úložiště souborů, `PDF_SERVICE_URL` a odesílání emailů.
  Použijte adresy dostupné z kontejnerů. Podrobnosti najdete v [proměnných prostředí](.env.example)
  a [nastavení Helmu](charts/made-and-paid/values.yaml).
- Před spuštěním nové verze spusťte `migrate --force`. Do vytvoření prvního účtu omezte přístup k aplikaci.
  První návštěvník se může stát vlastníkem. Účet založte v prohlížeči nebo příkazem `owner:create`.
  Při `ALLOW_SIGNUP=false` potřebují další uživatelé pozvánku.
- Veřejnou úvodní stránku zapnete pomocí `LANDING_ENABLED=true` nebo v Helmu `landingEnabled=true`.
- Pro měření návštěv přes [Plausible](https://plausible.io) nastavte `PLAUSIBLE_URL` na jeho adresu.
  Přidejte web pojmenovaný podle hostitele z `APP_URL`. Bez této proměnné se žádná analytika neodesílá.

| Role kontejneru se stejným obrazem | Argumenty kontejneru |
| --- | --- |
| Webový server | Výchozí příkaz, port `8000` |
| Zpracování úloh na pozadí | `queue:work` |
| Plánovač | `schedule:work` |
| Aktualizace v reálném čase | `reverb:start`, pokud používáte Reverb |

> [!IMPORTANT]
> Pokud jste ve vývojové databázi spustili jen část původních migrací, zazálohujte ji a spusťte
> všechny migrace z poslední verze před jejich sloučením. Pokud už databáze obsahuje záznam
> o úvodní migraci, nová verze vytvoření schématu přeskočí.

### Kubernetes

Použijte externí databázi PostgreSQL s podporou funkce `uuidv7()`. Před instalací vytvořte
v cílovém jmenném prostoru Kubernetes objekt Secret s názvem `made-and-paid-env`. Ve výchozím nastavení
chart vyžaduje `APP_KEY`, `DATABASE_URL`, `PDF_SERVICE_TOKEN`, `AWS_ACCESS_KEY_ID` a `AWS_SECRET_ACCESS_KEY`.
Nastavení úložiště, SMTP a proxy najdete v [values.yaml](charts/made-and-paid/values.yaml).

Do `IMAGE_REPOSITORY` a `IMAGE_TAG` zadejte repozitář a tag publikovaného obrazu.
Ukázkovou doménu a email nahraďte vlastními údaji.

```sh
helm upgrade --install made-and-paid ./charts/made-and-paid \
  --set-string appUrl=https://billing.example.com \
  --set-string config.mailFromAddress=billing@example.com \
  --set-string image.repository="$IMAGE_REPOSITORY" \
  --set-string image.tag="$IMAGE_TAG" --wait
```

Ve vydaném chartu používají aplikace i migrační úloha verzi daného vydání.
Chart z repozitáře používá ve výchozím nastavení `latest`. Konkrétní verzi zvolíte pomocí `image.tag`.
Helm spustí migrace před instalací i aktualizací a vypíše příkaz pro vytvoření prvního vlastníka.
Pouze při lokálním provozu přes HTTP nastavte `mcp.enabled=false`.

[Konfigurace Railway](.railway) používá doménu a nastavení emailu hostované služby.
Při provozu na vlastním serveru ji můžete úplně vynechat.

## Integrace

**HTTP API** · V lokální instalaci si v nabídce [Nastavení → API přístupy](http://localhost:8000/settings/user/api-credentials)
vytvořte přístupové údaje. Přes `POST /api/oauth/token` je vyměňte za přístupový token typu Bearer
a použijte ho pro požadavky na `/api/accounts/{account}`. Projděte si [dostupné cesty API](routes/api.go)
nebo se přihlaste k odběru webhooků.

**MCP** · V [AI asistentovi](#ai-asistenti) nastavte adresu `https://your-domain.example/mcp` a přihlaste se přes OAuth.

## Jak je projekt postavený

[Laravel for Go](https://laravel.com/go/docs) obsluhuje aplikaci postavenou na [Inertia](https://inertiajs.com/),
Reactu a TypeScriptu. Finanční výpočty zajišťuje [GOBL](https://gobl.org/).

Začít můžete [průvodcem architekturou](AGENTS.md), [doménovými operacemi](actions) nebo
[knihovnou pro výpočty](support/tax). V [pravidlech pro přispívání](CONTRIBUTING.md) najdete
postup pro lokální kontroly i [dohodu s přispěvateli](CLA.md).
Bezpečnostní chyby prosím [hlaste neveřejně](SECURITY.md).

## Záruky a odpovědnost

Made & Paid vám pomáhá vystavovat faktury, vést evidenci a počítat daně.
Nenahrazuje účetní, daňové ani právní poradenství.

- **Před vystavením faktury nebo podáním přiznání** zkontrolujte údaje, uplatnění daně a výsledné částky.
  Změny navržené AI si před schválením projděte.
- **Po exportu přiznání** ho ještě musíte podat a ověřit, že ho finanční správa přijala.
  Doklady uchovávejte po dobu, kterou pro vaši činnost vyžadují příslušné předpisy.
- **Při provozu na vlastním serveru** zabezpečte přístup, instalujte aktualizace a zálohujte databázi,
  nahrané soubory i šifrovací klíč (`APP_KEY`). Klíč uchovávejte odděleně a vyzkoušejte si obnovu ze zálohy.

V rozsahu povoleném právními předpisy se Made & Paid podle licence AGPL poskytuje „tak, jak je“, bez záruk.
Omezení odpovědnosti za škodu, včetně ztráty nebo zkreslení dat, upravují
[články 15 až 17 licence](LICENSE#L587-L617). Ze zákona nebo z písemné dohody vám mohou vyplývat další práva.

## Licence

Copyright © 2026 Yuri Nezdemkovski a přispěvatelé.

Made & Paid je svobodný software vydaný pod licencí [GNU Affero General Public License, výhradně ve verzi 3](LICENSE)
(`AGPL-3.0-only`). Můžete ho používat ve vlastní firmě nebo za podmínek této licence nabízet placený hosting.
Pokud program upravíte, všem, kdo s upravenou verzí pracují přes síť, viditelně nabídněte bezplatný přístup
k odpovídajícímu zdrojovému kódu. Při distribuci sestavených verzí se řiďte také článkem 6.

Pro materiály třetích stran platí jejich vlastní podmínky. Viz licenční informace pro
[shadcn UI](LICENSES/shadcn.txt), [DM Sans](LICENSES/dm-sans.txt),
[Bricolage Grotesque](LICENSES/bricolage-grotesque.txt), [Bodoni Moda](LICENSES/bodoni-moda.txt)
a [IBM Plex Sans](resources/fonts/LICENSE).

V obrazu Dockeru najdete licenční informace k závislostem Go v adresáři `/app/LICENSES/go`.
Zdrojové kódy `go-cleanhttp` a `go-retryablehttp` jsou dostupné pod licencí MPL-2.0 v příslušných
podadresářích `/app/LICENSES/go/github.com/hashicorp/`. Licenční informace ke kódu pro prohlížeč
najdete ve své instalaci na adrese `/build/third-party-licenses.md`.

Další možnosti popisují [podmínky komerční licence](COMMERCIAL.md).
Pro používání názvu a loga platí [pravidla značky](TRADEMARK.md).

<p align="center">
  <img src="resources/js/components/layout/cats/web/rest.svg" width="120" alt="">
</p>
