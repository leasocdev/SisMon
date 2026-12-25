# SisMon 1.0 — Ghid de operare

SisMon este un singur fișier executabil (`sismon.exe` pe Windows, `sismon` pe Linux). Nu are nevoie de Python, Node.js sau alte programe. Pingul ICMP este trimis direct de aplicație, fără comanda `ping` a sistemului.

## 1. Instalare

### Windows

1. Copiați `sismon.exe` într-un director permanent, de exemplu `C:\Program Files\SisMon\`.
2. Deschideți **PowerShell ca administrator** în acel director.
3. Setați parola administratorului:
   ```powershell
   .\sismon.exe set-password
   ```
4. Instalați și porniți serviciul:
   ```powershell
   .\sismon.exe install
   .\sismon.exe start
   .\sismon.exe status
   ```
5. Deschideți în browser `http://localhost:8501/`.

Datele sunt păstrate implicit în `C:\ProgramData\SisMon`. Serviciul pornește automat la boot și este repornit la eroare. Pe Windows, ICMP nu necesită drepturi suplimentare.

Directorul de date conține parola (hash), backup-urile și cheia TLS, așa că la instalare și la fiecare pornire SisMon îi restrânge drepturile la **SYSTEM**, **Administrators** și contul care rulează comanda (fără moștenirea „Users: citire” de la `C:\ProgramData`). Utilizatorii obișnuiți ai serverului nu îl mai pot citi.

### Linux (systemd)

1. Creați contul de serviciu și instalați executabilul:
   ```bash
   sudo useradd --system --home /var/lib/sismon --shell /usr/sbin/nologin sismon
   sudo install -m 0755 sismon /usr/local/bin/sismon
   sudo install -d -o sismon -g sismon -m 0750 /var/lib/sismon
   ```
2. Setați parola (ca utilizatorul serviciului, ca fișierele să aibă proprietarul corect):
   ```bash
   sudo -u sismon sismon set-password
   ```
3. Instalați și porniți serviciul:
   ```bash
   sudo sismon install
   sudo sismon start
   sudo sismon status
   ```

Unitatea systemd rulează ca `sismon`, cu `AmbientCapabilities=CAP_NET_RAW`, deci ICMP funcționează fără root. Pentru rularea manuală (`sismon run`) cu un utilizator obișnuit, activați socketurile ICMP neprivilegiate:

```bash
sudo sysctl -w net.ipv4.ping_group_range="0 2147483647"
echo 'net.ipv4.ping_group_range = 0 2147483647' | sudo tee /etc/sysctl.d/60-sismon.conf
```

Dacă ICMP nu este permis, pagina Diagnostic afișează „Monitorul nu are permisiunea de a trimite pachete ICMP”, iar echipamentele apar cu starea **Eroare monitor**, nu ca indisponibile.

## 2. Prima configurare

Parola poate fi setată în două feluri:

- din consolă: `sismon set-password`;
- din browser, **doar de pe serverul însuși** (`http://localhost:8501/administrare`), cât timp nu există încă o parolă.

Parola are 12–200 caractere. Orice schimbare a parolei închide toate sesiunile deschise.

## 3. Opțiuni de pornire

| Opțiune | Implicit | Descriere |
|---|---|---|
| `--data DIR` | Windows `C:\ProgramData\SisMon`, Linux `/var/lib/sismon` | Directorul de date |
| `--listen ADR:PORT` | `:8501` | Adresa și portul HTTP(S) |
| `--tls auto` | — | HTTPS cu certificat autosemnat, generat în `DIR/tls/` (valabil 5 ani) |
| `--tls files --tls-cert C --tls-key K` | — | HTTPS cu certificatul propriu |
| `--trusted-proxy IP/CIDR` | — | Reverse proxy de încredere (repetabil) |

Aceleași opțiuni pot fi puse în `DIR/sismon.toml`. Fișierul nu este creat de aplicație: un șablon comentat (`sismon.toml`, cu valorile implicite) vine alături de executabile în fiecare versiune și se află în depozit în `deploy/sismon.toml`; copiați-l în directorul de date și activați opțiunile dorite. Opțiunile din linia de comandă au prioritate:

```toml
listen = ":8501"
tls = "auto"
# tls_cert = "/etc/ssl/sismon.crt"
# tls_key  = "/etc/ssl/sismon.key"
trusted_proxy = ["10.0.0.5"]
```

`sismon install` salvează în serviciu doar directorul de date și opțiunile date **explicit** în comanda de instalare; acestea au prioritate și se schimbă numai prin reinstalare (`sismon uninstall`, apoi `sismon install …`). Toate celelalte se citesc din `sismon.toml` la fiecare pornire: editați fișierul și reporniți serviciul (`sismon stop`, apoi `sismon start`). Recomandat: instalați fără opțiuni și puneți-le în `sismon.toml`.

Setările de monitorizare (interval, pachete, praguri, expirare, ora backup-ului, rotația și schema de culori ale Dispeceratului) se modifică din **Administrare → Setări monitorizare** și se aplică imediat.

## 4. Reverse proxy (opțional)

Exemplu nginx:

```nginx
server {
    listen 443 ssl;
    server_name sismon.exemplu.md;
    # ssl_certificate ...; ssl_certificate_key ...;

    location / {
        proxy_pass http://10.0.0.10:8501;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-Host $host;
    }
    location /api/events {
        proxy_pass http://10.0.0.10:8501;
        proxy_set_header Host $host;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
        proxy_set_header X-Forwarded-Host $host;
        proxy_buffering off;
        proxy_read_timeout 1h;
    }
}
```

Porniți SisMon cu `--trusted-proxy <IP-ul proxy-ului>`. Fără această opțiune, antetele `X-Forwarded-*` sunt ignorate, iar autentificarea prin proxy-ul HTTPS este respinsă.

## 5. Backup și restaurare

- **Automat:** zilnic, după ora configurată (implicit 03:00, ora Chișinăului), în `DIR/backups/`. Se păstrează doar ultimul: cel vechi se șterge după ce noul backup a fost creat și verificat. La fel, din cele făcute înaintea migrărilor și a restaurărilor rămâne câte unul, cel mai nou. Backup-urile manuale nu se șterg automat. Dacă aveți nevoie de o stare mai veche de o zi, creați un backup manual sau copiați fișierul în altă parte.
- **Copie suplimentară:** setați „Director backup secundar” în Setări, de exemplu un disc de rețea. Se aplică aceeași regulă de păstrare. Fiecare server SisMon trebuie să aibă propriul director secundar, altfel își șterg reciproc copiile.
- **Manual:** din Administrare → Backup-uri, sau `sismon backup` (cu serviciul oprit).
- **Ștergere:** Administrare → Backup-uri → **Șterge**. Se șterge și copia din directorul secundar; operația apare în jurnal și nu poate fi anulată.
- Backup-urile nu conțin sesiunile de autentificare.

Restaurare:

```bash
sismon restore DIR/backups/sismon-20261109-030000-auto.db
```

Comanda oprește serviciul dacă rulează, verifică fișierul, salvează baza curentă (`…-pre-restore.db`), restaurează, închide toate sesiunile și repornește serviciul.

## 6. Actualizare

Fișierele fiecărei versiuni se află pe GitHub, la [Releases](https://github.com/leasocdev/SisMon/releases): `sismon-windows-amd64.exe`, `sismon-linux-amd64`, `sismon-linux-arm64`. `sismon.toml` de acolo este doar un model: nu îl copiați peste al vostru.

### Înainte

- Verificați spațiul liber pe disc: cel puțin de trei ori mărimea bazei (Administrare → Diagnostic), pentru backup-ul de siguranță și compactare.
- Dacă vreți să păstrați un backup automat mai vechi, copiați-l în afara directorului `DIR/backups/` (vezi secțiunea 5).
- Păstrați executabilul vechi, sub alt nume, pentru o eventuală revenire.

### Windows

În **PowerShell ca administrator**, în directorul executabilului:

```powershell
.\sismon.exe stop
Rename-Item sismon.exe sismon-vechi.exe
Copy-Item "$HOME\Downloads\sismon-windows-amd64.exe" sismon.exe
.\sismon.exe start
.\sismon.exe status
```

Executabilul nou trebuie să aibă același nume și același loc ca cel vechi: serviciul îl pornește de acolo.

### Linux

```bash
sudo sismon stop
sudo cp /usr/local/bin/sismon /usr/local/bin/sismon-vechi
sudo install -m 0755 sismon-linux-amd64 /usr/local/bin/sismon
sudo sismon start
sudo sismon status
```

### După

- Verificați versiunea în Administrare → Diagnostic.
- La prima pornire, migrațiile bazei rulează automat, după un backup `…-pre-migrate.db`. Dacă baza este mai nouă decât executabilul, pornirea este refuzată cu mesaj clar.

### Trecerea la 1.8.0

- Măsurătorile detaliate mai vechi de 14 zile se șterg definitiv (rămân agregatele orare), iar baza se compactează: la câteva minute după pornire, dacă este trecut de ora 04:00, altfel în noaptea următoare.
- Backup-urile automate vechi se șterg după următorul backup automat reușit; rămâne doar ultimul.
- **Acces web** este oprit la toate echipamentele; se activează din editorul locației (secțiunea 19).

### Revenirea la versiunea veche

Dacă versiunea nouă a migrat baza (există un `…-pre-migrate.db` de la data actualizării), executabilul vechi nu o mai deschide, nici cu `sismon restore`. Baza se înlocuiește manual, cu serviciul oprit. Datele adunate după actualizare se pierd.

1. Opriți serviciul: `sismon stop`.
2. În directorul de date, mutați `sismon.db` și, dacă există, `sismon.db-wal` și `sismon.db-shm` în alt director. Nu lăsați niciunul pe loc.
3. Copiați `backups/sismon-…-pre-migrate.db` în directorul de date, cu numele `sismon.db`.
4. Puneți înapoi executabilul vechi, cu numele inițial.
5. Porniți serviciul: `sismon start`.

Windows (cu directorul de date implicit; înlocuiți numele backup-ului):

```powershell
.\sismon.exe stop
$d = "C:\ProgramData\SisMon"
New-Item -ItemType Directory "$d\baza-noua"
Move-Item "$d\sismon.db*" "$d\baza-noua"
Copy-Item "$d\backups\sismon-AAAALLZZ-HHMMSS-pre-migrate.db" "$d\sismon.db"
Rename-Item sismon.exe sismon-nou.exe
Rename-Item sismon-vechi.exe sismon.exe
.\sismon.exe start
```

Linux:

```bash
sudo sismon stop
sudo install -d -o sismon -g sismon -m 0750 /var/lib/sismon/baza-noua
sudo sh -c 'mv /var/lib/sismon/sismon.db* /var/lib/sismon/baza-noua/'
sudo install -o sismon -g sismon -m 0640 /var/lib/sismon/backups/sismon-AAAALLZZ-HHMMSS-pre-migrate.db /var/lib/sismon/sismon.db
sudo install -m 0755 /usr/local/bin/sismon-vechi /usr/local/bin/sismon
sudo sismon start
```

După ce totul funcționează, ștergeți directorul `baza-noua`.

## 7. Jurnale și diagnostic

- Jurnale: `DIR/logs/sismon.log` (JSON, rotit la 5 MB, 5 fișiere). Pe Linux, și în `journalctl -u SisMon`. Autentificările eșuate apar ca avertismente, cu IP-ul clientului.
- **Administrare → Diagnostic:** modul ICMP, verificările întârziate, durata medie a unei verificări, erorile recente, dimensiunea bazei și ultimul backup.

## 8. Rețea și firewall

- Permiteți TCP 8501 (sau portul ales) către server din subrețelele operatorilor.
- Echipamentele monitorizate trebuie să permită ICMP Echo de la IP-ul serverului.
- Pentru hartă, serverul descarcă dale de la `https://tile.openstreetmap.org` (HTTPS ieșire). Dalele se păstrează 7 zile în `DIR/tiles/` (maximum 500 MB). Fără internet, harta afișează contururi locale; monitorizarea nu este afectată.

## 9. Retenția datelor

| Date | Păstrare |
|---|---|
| Stări (intervale), incidente, audit | nelimitat (cu excepția locațiilor șterse definitiv, vezi secțiunea 18) |
| Măsurători brute (fiecare verificare) | 14 zile |
| Agregate orare de latență/pierderi | nelimitat |

Baza ocupă aproximativ 0,4 MB pentru fiecare echipament (la o verificare pe minut), plus circa 0,04 MB pe lună de echipament pentru agregatele orare. Graficele de latență ale perioadelor mai vechi de 14 zile folosesc agregatele orare; disponibilitatea, căderile și incidentele nu sunt afectate.

Întreținerea rulează zilnic, după ora 04:00 (sau la pornire, dacă ora a trecut). Când cel puțin un sfert din fișierul bazei este spațiu liber, îl compactează; pentru aceasta este nevoie temporar de spațiu liber pe disc de aproximativ două ori mărimea bazei.

## 10. API

Toate datele au format JSON. Timpii sunt în milisecunde Unix, iar duratele în secunde.

| Rută | Acces |
|---|---|
| `GET /api/state`, `/api/events` (SSE), `/api/catalog`, `/api/stats`, `/api/report24`, `/api/timelines`, `/api/locations/{id}/timeline`, `/api/devices/{id}/timeline`, `/api/devices/{id}/latency`, `/tiles/{z}/{x}/{y}.png` | public (LAN) |
| `/api/admin/session`, `setup`, `login`, `logout` | autentificare |
| `/api/admin/locations/order` | sesiune + `X-CSRF-Token` |
| `GET /api/admin/locations/archived` (locațiile arhivate), `DELETE /api/admin/locations/{id}` (arhivare), `DELETE /api/admin/locations/{id}/permanent` (ștergere definitivă) | sesiune de administrator (+ `X-CSRF-Token` pentru modificări) |
| `GET /api/export/csv`, `/api/export/xlsx`, `/api/export/pdf`, `GET /branding/logo` | public (LAN) |
| `POST /api/admin/import/preview`, `/api/admin/import/apply` (multipart, câmpul `file`), `POST/DELETE /api/admin/identity/logo`, `GET /api/admin/export/locations.csv`, `locations.xlsx` | sesiune (+ `X-CSRF-Token` pentru modificări) |
| `/api/admin/locations[/{id}]`, `devices/test`, `settings`, `identity`, `audit`, `diagnostic`, `backups[/{name}]` (inclusiv `DELETE`), `password` | sesiune de administrator + `X-CSRF-Token` pentru modificări |

Parametri pentru statistici: `from`, `to` (ms; implicit ultimele 24 h; maximum 400 de zile), `location`, `device`, `kind`, `incidents=all|active|closed`, `archived=0|1` (include locațiile și echipamentele arhivate; implicit nu), `degraded=0|1` (adaugă perioadele degradate la perioadele de indisponibilitate). Răspunsul conține pentru fiecare locație numărul de căderi (`outages`) și cronologia (`segments`, cel mult 600 de porțiuni), plus lista `outages` (cele mai recente 1000; totalul în `outages_total`; exporturile le conțin pe toate). Aceiași parametri se aplică exporturilor.

Fluxul SSE (`/api/events`) trimite `snapshot`, `state`, `removed`, `health`, `config` (setările sau identitatea s-au schimbat; clientul recitește `/api/state`) și `ping` (la 15 s). Sunt permise cel mult 500 de fluxuri simultane, 50 de la același IP (peste limită: 503 cu `Retry-After`). Identificatorii au forma `epocă-număr`; după o repornire a serverului, clientul primește automat un `snapshot` nou. Reluarea se face cu antetul `Last-Event-ID` sau cu `?last=`.

## 11. Ecranul de dispecerat

Adresa: `http://SERVER:8501/dispecerat`. Antetul arată logo-ul, denumirea și subtitlul din Identitate, iar în dreapta starea conexiunii, ora și data. Locațiile cu probleme se văd pe plăcile din grilă.

Setări permanente, în **Administrare → Setări monitorizare** (se aplică imediat, și pe ecranele deja deschise):

| Setare | Efect |
|---|---|
| Rotația din Dispecerat (s) | `0` = oprită (implicit); 10–3600 alternează grila cu harta la acest interval |
| Schema de culori a Dispeceratului | întunecată (implicit), luminoasă sau ca sistemul de operare |

Opțiuni în URL, combinabile, care au prioritate față de setări (utile pentru un ecran anume):

| Opțiune | Efect |
|---|---|
| `?rotatie=60` | alternează grila cu harta la fiecare 60 s (minimum 10) |
| `?tema=luminoasa` / `?tema=intunecata` | forțează tema |

Exemplu de mod kiosk (Chrome/Edge):

```
chrome --kiosk "http://SERVER:8501/dispecerat?rotatie=60"
```

- Dacă legătura cu serverul se pierde peste 30 de secunde, ecranul se încadrează în gri și afișează „DATE NEACTUALIZATE”. Revenirea este automată.
- Grila se dimensionează singură pentru a încăpea fără derulare (testat cu 60 de locații la 1920×1080).

## 12. Import și export

**Import locații** (Administrare → Import / export): fișier CSV sau Excel (.xlsx), cel mult 5 MB, 1000 de rânduri și 200 de locații.

- Coloane (antetul poate fi în română sau engleză, fără diacritice): `Locație`/`location`, `Adresă`, `Latitudine`, `Longitudine`, `Echipament`/`device`, `Host`/`IP`, `Tip`, `Primar`, `Observații`. Obligatorii: locație, echipament, host.
- Un rând = un echipament. Rândurile cu aceeași locație formează o locație; adresa, coordonatele și observațiile se completează o singură dată (sau identic).
- `Primar`: `da`/`nu`, `1`/`0`, `x`/gol. Fără coloana `Primar`, primul echipament al fiecărei locații este primar.
- CSV: separatorul (`,`, `;`, tab), codificarea (UTF-8, Windows-1250, Windows-1252) și virgula zecimală la coordonate sunt detectate automat. Un fișier salvat din Excel cu setări românești („CSV (delimitat prin punct și virgulă)”) funcționează direct; literele ş/ţ cu sedilă devin ș/ț.
- **Previzualizează** arată fiecare rând cu erorile pe celulă; **Importă** salvează totul într-o singură tranzacție (ori tot, ori nimic). Locațiile existente (după nume) nu sunt modificate.

**Export locații**: CSV sau Excel în același format, reimportabil fără pierderi (pragurile proprii ale echipamentelor nu fac parte din format).

**Export statistici** (pagina Statistici → CSV / Excel / PDF): aceleași date ca pe ecran, pentru perioada și filtrele alese.

- CSV: UTF-8 cu BOM, separator `;`, zecimale cu virgulă — se deschide corect în Excel cu setări românești. Blocuri: perioadă și filtre, echipamente, locații (cu numărul de căderi), perioade de indisponibilitate, incidente.
- Excel: foile Echipamente, Locații, Indisponibilitate, Incidente, Perioadă și filtre (numerele ca numere).
- PDF: A4 orientat peisaj, cu logo, tabel echipamente, cronologia fiecărei locații (cu disponibilitate, căderi și timp indisponibil), perioade de indisponibilitate și incidente (cel mult 2000 de rânduri fiecare; lista completă în CSV/Excel); fontul DejaVu Sans este încorporat.
- Antetul arată și filtrele „Arhivate” și „Perioade degradate” (Incluse / Excluse).
- Valorile care încep cu `=`, `+`, `-`, `@` primesc prefixul `'` în exporturile statistice, ca Excel să nu le execute ca formule.

## 13. Logo

Administrare → Identitate → Logo: PNG de cel mult 1024 × 1024 pixeli și 500 KB. Serverul verifică și reencodează imaginea. Logo-ul apare în antet, pe ecranul de dispecerat, în Raportul 24H și în PDF. Se păstrează în `DIR/branding/logo.png` — nu face parte din backup-ul bazei; după mutarea pe alt server, încărcați-l din nou.

## 14. Mod demonstrativ

`sismon demo [--data demo-data] [--listen :8502]` pornește o instanță separată cu 12 locații simulate și scenarii care se repetă (de exemplu Cahul cade 6 minute din 30, Orhei este degradat periodic, Soroca are latență mare). Verificările rulează de 6 ori mai des decât în mod normal, ca statisticile să se umple repede. Parola de administrare: `sismon-demo`. Bannerul „MOD DEMONSTRATIV” apare pe toate paginile.

## 15. Versiuni noi

Binarele se produc cu `go run ./tools/release --version X.Y.Z` (sau automat de CI la eticheta `vX.Y.Z`), împreună cu `SHA256SUMS`. Verificați suma de control înainte de instalare (`sha256sum -c SHA256SUMS` pe Linux, `Get-FileHash` pe Windows), apoi urmați secțiunea 6.

## 16. Dezinstalare

`sismon uninstall` elimină **doar serviciul**. Datele (baza, backup-urile, logurile, logo-ul) și executabilul rămân și se șterg separat. Ștergerea datelor este definitivă: faceți înainte un backup (secțiunea 5) dacă vă pot fi utile.

### Windows

PowerShell ca administrator, în directorul cu `sismon.exe`:

```powershell
.\sismon.exe stop
.\sismon.exe uninstall
Remove-Item -Recurse -Force C:\ProgramData\SisMon
```

Apoi ștergeți directorul cu `sismon.exe` (de exemplu `C:\Program Files\SisMon\`).

### Linux

```bash
sudo sismon stop
sudo sismon uninstall
sudo rm -rf /var/lib/sismon
sudo rm /usr/local/bin/sismon /etc/sysctl.d/60-sismon.conf
sudo userdel sismon
```

### Dacă ați rulat doar `sismon run`

Nu există serviciu. Opriți procesul (Ctrl+C) și ștergeți directorul de date și executabilul.

### De verificat

- Dacă ați folosit `--data DIR` sau `sismon.toml`, ștergeți acel director, nu cel implicit.
- „Director backup secundar” din Setări (de exemplu un disc de rețea) nu se șterge automat.
- Instanța demonstrativă își ține datele în `demo-data` (sau în directorul dat cu `--data`).
- Dacă ați creat manual o regulă de firewall pentru portul 8501, ștergeți-o; aplicația nu creează reguli singură.

## 17. Dezactivarea temporară a unui echipament

Pentru lucrări planificate sau echipamente scoase temporar din funcțiune: Administrare → locația → bifa **Dezactivat** pe rândul echipamentului → Salvează.

- Opțional, **Reactivare automată** (data și ora, ora Chișinăului; butoane rapide „+1 zi”, „+7 zile”). Fără dată, echipamentul rămâne dezactivat până debifați „Dezactivat”.
- Un echipament dezactivat nu este verificat, nu influențează starea locației și nu apare pe Monitorizare, hartă, dispecerat sau în Raportul 24H. Panoul de detalii al locației îl menționează separat, cu data reactivării automate. Dacă avea un incident deschis, acesta se încheie cu starea „Echipament dezactivat”.
- Perioada dezactivată nu este socotită nici funcțională, nici indisponibilă: disponibilitatea nu scade, doar acoperirea.
- La reactivare (manuală sau automată), echipamentul pornește din „Fără date” până la primele verificări. Reactivarea automată apare în jurnal ca „Echipament reactivat automat”.
- Lista locațiilor din Administrare arată câte echipamente sunt dezactivate. Dacă dezactivați toate echipamentele primare ale unei locații, aceasta apare „Fără date”.
- Exportul și importul de locații nu păstrează dezactivarea.

## 18. Arhivarea și ștergerea definitivă a unei locații

**Arhivarea** (Administrare → locația → **Arhivează**) oprește monitorizarea, dar păstrează locația și istoricul ei:

- Locația dispare din Monitorizare, hartă, dispecerat, din lista de locații a Administrării și din exportul de locații; denumirea ei poate fi refolosită.
- În Statistici (și în exporturile statistice) locațiile și echipamentele arhivate apar doar cu bifa **Include arhivate**, marcate „(arhivat)”. Un link către o locație arhivată activează bifa singur. Același lucru este valabil pentru echipamentele scoase dintr-o locație activă.
- Raportul 24H include în continuare incidentele din ultimele 24 h ale locațiilor arhivate între timp.
- Locațiile arhivate se văd în Administrare → Locații, în secțiunea pliabilă **Locații arhivate** (cu data arhivării și numărul de echipamente). O locație arhivată nu poate fi restaurată.

**Ștergerea definitivă** elimină locația, toate echipamentele ei (inclusiv cele arhivate) și întregul istoric: măsurători, agregate, incidente, stări. Se face din editorul locației (**Șterge definitiv**) sau, pentru o locație arhivată, din secțiunea **Locații arhivate**.

- Confirmarea cere tastarea exactă a denumirii locației.
- Operația este ireversibilă; în jurnal rămâne doar intrarea „Locație ștearsă definitiv” (cu denumirea și echipamentele). Datele pot fi recuperate numai prin restaurarea unui backup anterior (secțiunea 5), care înlocuiește toată baza.
- Pentru a păstra istoricul în statistici, folosiți arhivarea, nu ștergerea.

## 19. Acces web la echipamente

Pentru echipamentele care au o pagină web (router, cameră, controler): Administrare → locația → bifa **Acces web** pe rândul echipamentului → alegeți protocolul (`http` sau `https`) și, dacă este nevoie, portul → Salvează.

- Adresa IP / DNS devine link în detaliile locației și în fereastra de pe hartă și se deschide în tab nou. Dacă schimbați adresa echipamentului, linkul se actualizează singur.
- Pagina se deschide din calculatorul operatorului, nu prin serverul SisMon, deci calculatorul trebuie să aibă acces în rețea la echipament.
- Activarea nu influențează monitorizarea.
- Exportul și importul de locații nu păstrează accesul web.
