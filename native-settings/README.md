# Native Zomorod settings module (Preview)

This opt-in add-on contains only original Zomorod integration code. It does **not** contain a Rebecca checkout, compiled Rebecca binary, credentials, or data. It was designed and tested against Rebecca 1.14.0's Go/React integration points; other versions may be incompatible and the source installer stops if the expected entry points differ.

## Install on your own source checkout

1. Install the template using this project's pinned `install.sh` (or keep the already active 0.1.1 template). The template filename remains stable intentionally: `subscription/zomorod-rebecca-0.1.1-preview.html`.
2. Obtain an authorized Rebecca source checkout separately. Commit or stash your work; create a dedicated branch. In the directory containing this release's `native-settings/` folder:

```bash
python3 native-settings/apply.py /path/to/your/rebecca-source           # dry run
python3 native-settings/apply.py /path/to/your/rebecca-source --apply  # source edits only
```

3. Review the diff, run `go test ./internal/app/api -run '^TestZomorodEdit$'` and build the dashboard/Go gateway using your Rebecca repository's own instructions. Deploy as a controlled update with your normal binary/config/database backup and rollback. The source installer never installs a binary, contacts GitHub, writes to a database, or restarts services.
4. With the Zomorod template selected under System → Settings → Subscriptions, the appearance card is shown above native subscription settings. If the panel runs as a dedicated service account, ensure that account can read/write the specific Zomorod template and its containing `subscription/` directory, which must be inside `$REBECCA_DATA_DIR/templates`. Do not make the entire data directory world writable. Standard root-run binary installs do not need an ownership change. Custom template directory mappings and Docker are not yet validated for the native editor; the standalone Studio remains supported.

The native endpoint requires the same administrative permission as the existing subscription settings. It validates allowed fields, HTML/JSON escaping, HTTPS links, and revision conflicts; only the named template's settings script and default language attribute are changed with an atomic replacement. Other subscription templates, users, traffic, nodes, and database records are not modified. To revert an installation, roll back the source integration or deploy your pre-integration binary; to revert a saved appearance, use the settings card and Save, or restore your backed-up template file while the panel is not editing it.

Tested: dry run / apply / idempotence on a compatible source checkout, Go validation tests, dashboard build, authentication rejection for unauthenticated API, save/reload of theme through the native API and actual subscription HTML rendering on an isolated test installation. Full browser UI and all panel versions/installation types are not asserted as verified. This is a preview release, not an official Rebecca update.
