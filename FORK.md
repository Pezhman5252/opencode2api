# Pezhman5252/opencode2api fork

This repository is a fork of
[`jasonxu114514/opencode2api`](https://github.com/jasonxu114514/opencode2api)
(GPL-3.0-or-later). The upstream Go engine remains the core; this fork keeps
the engine in place and layers the deployment and reliability work from
[`ebouther/opencode-unlimited-proxy`](https://github.com/ebouther/opencode-unlimited-proxy)
(MIT) under [`deploy/`](deploy/).

## Engine changes

- **WebUI configuration tabs fixed.** The tab buttons inside `#config-form` in
  `webui/index.html` now carry `type="button"`, so switching tabs no longer
  submits the configuration form.
- **Tab strip overflow fixed.** `.tabs` in `webui/css/components.css` now sets
  `overflow-y: hidden` alongside horizontal scrolling, preventing the stray
  vertical clipping/scrolling caused by the active tab underline.
- **WebUI configuration coverage expanded.** The configuration page can now
  edit the anonymous upstream URL, `models.anonymous_backoff`,
  `performance.max_anonymous_exits`, `performance.free_tier_block_seconds`,
  `upstream.prompt_environment`, and `proxy_bindings`, while preserving
  masked credentials and unchanged proxy bindings.
- **Regression tests.** `webui/webui_test.go` asserts the tab/overflow fixes
  and the added configuration fields against the embedded WebUI assets.

## Deployment stack (`deploy/`)

The ported stack adds the self-hosting workflow for stable free-tier access:

- `deploy/scripts/setup.sh`: host checks, API key + dashboard password
  generation, IPv6 prefix detection, `.env` writer.
- `deploy/stack/generate-compose.py`: generates the minimal engine-managed WARP
  compose and the legacy external-pool mode; keeps `config.json` and compose in
  sync.
- `deploy/stack/docker-compose.yml` and `...bridge.yml`: Linux WARP mode and
  Windows/macOS Docker Desktop bridge mode.
- `deploy/scripts/smoke.sh`, `deploy/scripts/gate-probe.py`,
  `deploy/scripts/proxy-pool.py`: live health checks, free-tier gate probing,
  and legacy proxy-pool utilities.
- `deploy/docs/INSTALL-FA.md`: Persian end-to-end installation guide.
- `deploy/tests/`: the ported standard-library Python test suite (217 tests).

All commands in `deploy/README.md` and `deploy/docs/INSTALL-FA.md` are meant to
be run from `deploy/`.

## Image pin and publishing the fork image

Both deployment Compose files keep the audited upstream image pinned by tag and
multi-architecture digest as the default:

```text
ghcr.io/jasonxu114514/opencode2api:v1.5.2@sha256:77913a116b8d7c2594d7b58ab049359694bd5e2fba419f44253ff7c67bc4c5ad
```

`OPENCODE2API_ENGINE_IMAGE` selects a fork image without editing generated
files. Set it in `deploy/stack/.env` (or export it before `docker compose`);
the pinned upstream reference remains the fallback:

```bash
# Local build (active in both engine-managed and bridge mode)
docker build -t opencode2api:fork-local .
printf 'OPENCODE2API_ENGINE_IMAGE=opencode2api:fork-local\n' >> deploy/stack/.env

# Or, after the existing release workflow publishes a fork semver tag:
# OPENCODE2API_ENGINE_IMAGE="ghcr.io/pezhman5252/opencode2api:v1.5.2-fork.1@sha256:<digest>"
```

Running `python3 deploy/stack/generate-compose.py` with
`OPENCODE2API_ENGINE_IMAGE` exported also bakes that reference into the
generated `deploy/stack/docker-compose.yml`. Without an override, fresh
installs keep working against the audited upstream pin; use the fork image to
activate the engine changes in this fork.

## Verification

```bash
# Engine (Go 1.24 or newer, Node.js optional for JS syntax checks)
go vet ./...
go test ./...
go build -trimpath ./cmd/opencode2api

# Deployment stack (Python 3 standard library only)
python3 -m unittest discover -s deploy/tests -v
python3 deploy/stack/generate-compose.py
```

## خلاصه فارسی

این مخزن یک فورک از [`jasonxu114514/opencode2api`](https://github.com/jasonxu114514/opencode2api) است.
هستهٔ اصلی همچنان موتور Go پروژهٔ اصلی است و تغییرات این فورک روی آن اعمال می‌شود:

- اصلاح تب‌های فرم پیکربندی در WebUI تا جابه‌جایی تب‌ها باعث ارسال فرم نشود.
- اصلاح برش و اسکرول عمودی نوار تب‌ها در CSS.
- افزودن کنترل‌های WebUI برای تنظیمات پیشرفته: URL کانال ناشناس، مدارشکن ناشناس،
  پیش‌فرض محیط پرامپت، اتصال پروکسی به Key، سقف خروجی‌های ناشناس و زمان خنک‌شدن خروجی Tier رایگان.
- افزودن تست‌های رگرسیون برای این تغییرات.
- انتقال استک استقرار و ابزارهای پایداری از `opencode-unlimited-proxy` به پوشهٔ `deploy/`
  و افزودن راهنمای فارسی در `deploy/docs/INSTALL-FA.md`.

تصویر پیش‌فرض استقرار همان نسخهٔ تثبیت‌شدهٔ پروژهٔ اصلی (`v1.5.2` همراه با digest) است.
برای فعال‌کردن تغییرات این فورک، ایمیج فورک را با `OPENCODE2API_ENGINE_IMAGE` در
`deploy/stack/.env` یا هنگام اجرای `generate-compose.py` مشخص کنید.
