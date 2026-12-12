# Providers & Public Data Sources

**[English](PROVIDERS.md)** · **[Русский](ru/PROVIDERS.md)**  
[← README](../README.md) · [Deployment](DEPLOYMENT.md) · [Architecture](DEVELOPMENT.md) · [License](../LICENSE)

> **Notice:** All integrations below use **exclusively publicly accessible subscriber web forms** and standard browser-level HTTP communication observable by any visitor. No private APIs, leaked credentials, auth bypasses, or CAPTCHA bypasses are used. Bill Hub is an independent open-source tool provided **AS IS** under the [MIT License](../LICENSE), with no affiliation with any utility company. Tests use synthetic `foo` / `bar` fixtures and mocked HTTP only.

## Gazprom Kyrgyzstan (`gas`)

- **Public source:** https://www.gazprom.kg/ («Показание за газ» form).
- **Endpoint:** `POST https://api.gazprom.kg/api/v1/facility/readings`.
- **Payload:** 9-digit string `account` (leading zeros preserved), integer `reading` (`1..9999999`).
- **Headers:** `Accept: application/json`, `Content-Type: application/json`, `Lang: ru`, and the public `api-token` read at runtime from the official frontend bundle (never hardcoded in the repo).
- **Confirmation:** requires finite nonnegative `consumption`, `payAmount`, and `tariff`. HTTP `409` is treated as `rejected` without auto-recalculation.
- **Window:** days 10–31 (recommended 15–30: https://www.gazprom.kg/consumers/news/530).

## Bishkekvodokanal (`water`)

- **Public source:** https://voda.link.kg/send/.
- **Flow:** sequential JSON POSTs `login` → `loadForm` → `upSert`, preserving `HYDID` / `HYDNUM` and meter kind `HG` (`H` cold, `G` hot drainage).
- **Safety:** integer readings required for every registered meter (no silent rounding). Confirmation requires `ok: true` with matching `ID_ROW` and `insert`/`update` flags.
- **Channel check:** `GET /api/providers/check` runs read-only `login` + `loadForm`.

## Bishkekteploset (`heat`)

- **Public source:** https://data.teploseti.kg/ (guide: https://www.teploseti.kg/content/articles_view/1297).
- **Window:** days 20–25 monthly.
- **Behavior:** fetches CSRF token & session cookies, logs in with account number, and posts meter inputs. If no meter inputs are found in HTML during days 20–25, returns `unknown` (never false `confirmed`) for manual verification.

## OJSC NESK — Electricity (`electricity`)

- **Public source:** https://www.nesk.kg/ru/abonentam/moj-svet/ and ASKUE docs (https://www.nesk.kg/ru/press-centr/novosti-i-press-relizy/oao-nesk-pokazyvaet-kak-obychnyj-schetchik-stanovitsya-umnym-ustanovka-askue/).
- **Constraints:** balance lookup is CAPTCHA-gated (**never bypassed**). ASKUE smart meters transmit automatically; Bill Hub records values locally for personal tracking.

## Moy Dom & ISPs

- **Public sources:** https://mydom.kg / https://batir.mydom.kg and public Bishkek ISP portals.
- **Behavior:** queries user-provided token if supplied; otherwise generates local receipt templates for manual archiving.
