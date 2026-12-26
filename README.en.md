# Zomorod Ava for Rebecca 💎

Independent subscription-page template ported from [Zomorod-Ava](https://github.com/soheil819/zomorod-pasarguard-ava), originally created by [PEDIHS](https://github.com/PEDIHS/zomorod-template). This is an independent preview, not an official Rebecca release. Upstream design and code credit belongs to the original authors.

## One-line installation

Run on the Rebecca **panel host**, not a node. Keep the loopback origin when using a self-signed HTTPS certificate. Choose administrator login or a valid API token (credentials are hidden and not retained). The installer now offers full native controls by default. A stock binary must be rebuilt from your authorized matching-version Rebecca source checkout (Git, Go and npm required), or use a privately built compatible gateway binary. No private Rebecca source or binary is distributed. Take a verified panel backup before native deployment.

```bash
tmp=$(mktemp) && curl -fsSL "https://raw.githubusercontent.com/soheil819/zomorod-rebecca-ava/v0.1.5-preview/install.sh" -o "$tmp" && sudo bash "$tmp"
```

HTML activation is restart-free. Native installation checks the pinned package SHA-256, builds in a temporary checkout, tests the integration, saves the previous gateway, restarts Rebecca once, and restores the previous gateway if health/native API verification fails. Use `--native-source /path/to/authorized/rebecca` or `--native-binary /path/to/rebecca-server --native-sha256 HASH`. Choose `--template-only` to activate HTML without changing the gateway.

For file-only staging:

```bash
tmp=$(mktemp) && curl -fsSL "https://raw.githubusercontent.com/soheil819/zomorod-rebecca-ava/v0.1.5-preview/install.sh" -o "$tmp" && sudo bash "$tmp" --files-only
```

Use the reported custom templates directory in Settings → Subscriptions. Turn off Use default only for Subscription Page Template; select `subscription/zomorod-rebecca-0.1.1-preview.html`. Existing per-admin overrides are not changed. For Docker/path mappings see `--data-dir --templates-dir --panel-templates-dir`. Remote API authentication requires HTTPS with valid TLS; plain HTTP is permitted only on loopback. Rollback uses `--rollback /path/to/settings-backup.json`, refuses conflicts and preserves the other settings. Use `--dry-run` before activation.

## Features
- Original, Neon, Atlas and Glass layouts, six palettes/custom colors, light/dark; Persian, English, Russian, Chinese.
- Usage history 24h / 7 / 30 / 90 days, node breakdown, native active endpoint count (not fabricated device identities).
- Share links and QR, search and protocol filters. Native VPN download and manual profile fields for OpenVPN, WireGuard, AmneziaWG, SSTP, L2TP/IPsec, PPTP, IKEv2, AnyConnect, GRE.
- Offline studio configures brand/support, layout/color, language, section visibility, announcement schedule and app list; exports independently renderable HTML.
- No PasarGuard dependencies. Native client subscription formats are untouched.

## Native appearance settings in Rebecca (new in 0.1.2)

With the optional native integration enabled, System → Settings → Subscriptions includes a Zomorod appearance card. Layout, palette/custom colors, default language, brand/support, section visibility, announcement scheduling and custom application list can be saved directly, without restarting for subsequent appearance changes. Existing customized 0.1.1 templates are preserved during upgrade. A stock Rebecca installation does not gain a new panel page from an HTML-only install: use the full native mode in the one-line installer, or apply the original [native-settings module](native-settings/README.md) to your own authorized matching-version source checkout. No private Rebecca source or binary is included. The ordinary template installer and offline studio remain available.

## Private admin subscription namespace and appearance (new in 0.1.3)

The native add-on supports an owner-only Admin store management card under Settings → Subscriptions with store name, support contact, private slug and enabled state in one atomic save, and independent Zomorod appearance per admin; each signed-in admin can manage their own path and appearance in My Account. Generated primary URLs use `/sub/<slug>/<signed-token>` for enabled namespaces; `/sub/<slug>/<UUID>` is also accepted. Native signed-token and UUID verification enforce ownership on private requests (including usage, info, and supported VPN file/Push routes); wrong-owner, disabled and unknown namespaces fail closed. Existing ordinary Rebecca subscription links remain valid, including a username/key URL whose username happens to equal a namespace slug. This does not validate historic tokens from another panel or transfer data. No production admin data or private source is included.

## Inherit the global palette (new in 0.1.4)

A per-store switch chooses the global layout/colors or the store's saved private palette. Inheritance does not overwrite the saved store palette, brand, support, or other appearance choices. New store branding inherits the global palette unless explicitly customized. Both signed and ordinary UUID private links enforce the same admin ownership checks; existing exact native username/key URLs still work.

## Preview & limitations
![Glass](screenshots/glass-desktop.png)
![Studio](screenshots/studio.png)

Tested: TypeScript/Vite, actual Rebecca Pongo2 renderer, four layouts × desktop/mobile, synthetic usage and profile fixtures, real read-only subscription API contract, studio export, seven installer tests. Live VPN sessions and native Web Push have not been verified. Latency is not invented.

Build with `bun install --frozen-lockfile` (or install npm dependencies), then `npm run build`; generated HTML in `rebecca/`. Release-ready pinned assets live in `prebuilt/`. Test installer with `python3 tests/test_installer.py`; test browser using `npm test` (update Chrome executable path for other OSes). Start isolated local preview with `node scripts/preview-rebecca.mjs`, then open `http://127.0.0.1:54182/studio`.

No real subscription secrets or private upstream files are included.
