# Native Zomorod settings module (Preview)

This opt-in add-on contains only original Zomorod integration code. It does **not** contain a Rebecca checkout, compiled Rebecca binary, credentials, or data. It was designed and tested against Rebecca 1.14.0's Go/React integration points; other versions may be incompatible and the source installer stops if the expected entry points differ.

## Full native one-line installer (0.1.5)

Run the main installer with `--native-source /path/to/authorized/rebecca` on a binary/systemd installation with the same source version. The installer will build and test in a temporary checkout, preserve the old gateway, restart Rebecca once, verify the authenticated native API, and roll back the gateway on failure. Or supply a locally built and authorized gateway using `--native-binary /path/to/rebecca-server --native-sha256 HASH`. Prepare a verified database/files backup first. Only the standard binary service is supported by automated deployment; Docker and other layouts require manual deployment. No private source or binary is published.

## Install or upgrade on your own source checkout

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

## Per-admin settings and private namespace

Version 0.1.3 adds an owner-only compact Admin store management card for name, support contact and private path, plus My Account self-management. The full-access owner can define a slug and enable it for a specific admin; each admin can edit only their own slug and appearance. Slugs must be lowercase ASCII letters/digits/hyphens/underscores, at most 32 characters, globally unique. Native signed tokens and ordinary UUID credential links can match a registered namespace. The native user owner must match the namespace; another owner's token is rejected. Signed namespace primary links and private UUID aliases coexist with existing native key/username-key/token links. An exact existing native username/key URL is checked first for a colliding slug and raw UUID, preserving backward compatibility; other raw UUIDs in the namespace must belong to its owner. Foreign-panel tokens are not accepted by this module.

Admin appearance saves to a separate selected template named by numeric admin ID; it merges the existing subscription-settings JSON and keeps global template and unrelated overrides intact. Unsupported existing custom template paths are refused. Upgrading from 0.1.2 preserves installed custom HTML and only replaces an exact matching prior add-on source file. Review any local divergent edits manually.

Additional QA: fresh install and upgrade from 0.1.2 reproduced all 15 reviewed source-integration files byte-for-byte; Go tests verified owner authorization, uniqueness, wrong-owner signed-token/UUID rejection, preserved native routes and separate admin appearance. Isolated instance tests confirmed private link generation, rendered admin-specific HTML and the username collision case. User/admin migration data is not part of this package.

## Palette inheritance and UUID links (0.1.4)

In either the store management card or the individual appearance editor, enabling global layout/colors dynamically overlays only the global layout and two palette colors onto the specific admin’s selected Zomorod HTML. It retains that admin’s saved private palette, brand/support and all other template content. Existing explicitly customized templates default to private colors unless inheritance is selected; new store-only branding inherits by default. This is validated in the real renderer and takes effect without restarting for subsequent settings saves. Native UUID links may also be used inside the correct private path; owner mismatch returns 404. Historic foreign-panel token migration is not part of this add-on.
