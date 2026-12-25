# Backup-uri mai puține, acces web la echipamente, bază mai mică

**Scop:** mai puțin spațiu ocupat pe server și acces rapid la pagina web a echipamentelor.

## Abordări

| Temă | Ales | Respins |
|---|---|---|
| Baza | măsurători brute 14 zile + compactare automată | doar compactare (câștigă ~10%); interval mai mare între verificări (detectare mai lentă) |
| Backup | ultimul fișier de fiecare tip automat | un singur fișier în total (se pierde revenirea după actualizare) |
| Link | bifă per echipament, cu protocol și port | link pe toate echipamentele (multe nu au pagină web); adresă liberă (nu urmează schimbarea IP-ului) |

## Backup-uri

- După un backup automat reușit și verificat rămâne câte unul, cel mai nou, din fiecare tip: automat, înainte de migrare, înainte de restaurare. La fel în directorul secundar. Cele manuale nu se șterg automat.
- Un fișier datat în viitor (ceas greșit) nu are prioritate în fața backup-ului nou.
- Administrare → Backup-uri: „Șterge” la fiecare fișier, cu confirmare și intrare în jurnal. Se șterge și copia din directorul secundar; dacă aceasta nu poate fi ștearsă, apare un avertisment.

## Acces web

- `devices.web_scheme` (`''` = oprit, `http`, `https`) și `devices.web_port` (opțional, 1–65535); schema 3. Implicit oprit.
- Serverul compune `web_url` din host, protocol și port, deci linkul urmează schimbarea IP-ului. Modificarea accesului web nu repornește monitorizarea echipamentului.
- IP-ul este link (tab nou) în detaliile locației, inclusiv la echipamentele dezactivate, și în fereastra de pe hartă. Cardurile din Monitorizare rămân linkuri spre locație.
- Importul și exportul de locații nu păstrează accesul web.

## Baza de date

- Măsurătorile brute se păstrează 14 zile, apoi rămân agregatele orare. Se șterg numai ore întregi, deja agregate.
- Când cel puțin 25% din fișier este spațiu liber, întreținerea zilnică (după ora 04:00 sau la pornire) îl compactează. Nu rulează simultan cu backup-ul automat.
- Graficele de latență ale perioadelor mai vechi de 14 zile folosesc agregatele orare.
- Disponibilitatea, căderile și incidentele nu se schimbă.
