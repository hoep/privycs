---
name: design-tokens
description: Verified Privycs light-theme design tokens — exact hex values for non-CSS contexts (email HTML, ECharts canvas). Source-of-truth CSS files listed.
metadata:
  type: reference
---

# Privycs Design Tokens — Light Theme

## Source files
- **Palette** (`--color-*` vars): `frontend/src/styles/themes/default.css`
- **Semantic layer** (`--card`, `--fg`, `--fg-2`, `--fg-3`, `--line`): `frontend/src/styles/console-kit.css`

CSS variables are not available outside the browser. Email HTML, ECharts canvas, and any Go/server-rendered output **must** use the exact hex values below.

---

## Typography

| Token | Value |
|---|---|
| Sans-serif stack (`dsFontSans`) | `'Inter',-apple-system,'Segoe UI','Roboto','Helvetica Neue','Arial',sans-serif` |
| Monospace stack | `'Fira Code','JetBrains Mono','Cascadia Code',ui-monospace,'SFMono-Regular','Menlo',monospace` |

The app loads Inter from Google Fonts. Email clients fall back gracefully.

---

## Color palette

### Brand / semantic
| Token | Hex | CSS var |
|---|---|---|
| primary-500 | `#00cdab` | `--color-primary-500` |
| primary-600 | `#00a489` | `--color-primary-600` |
| secondary | `#1f8efa` | `--color-secondary` |
| success | `#22c55e` | `--color-success` / green-500 |
| warning | `#ffc107` | `--color-warning` / amber-400 |
| danger / error | `#ee423d` | `--color-danger` — **NOT** `#ef4444` |
| info | `#3b82f6` | `--color-info` / blue-500 |

### Protocol accent colors
| Protocol | Hex |
|---|---|
| WireGuard | `#88171a` |
| OpenVPN | `#ea7e20` |
| IPSec | `#2563eb` |
| AmneziaWG | `#6366f1` |

---

## Semantic light-theme surface values

| Token | Hex | Tailwind equiv | Usage |
|---|---|---|---|
| Page background | `#f9fafb` | gray-50 | outer page / email body bg |
| Card | `#ffffff` | white | main card / email card bg |
| Surface-2 | `#f3f4f6` | gray-100 | alt table rows, footer bg |
| Border / hairline | `#e5e7eb` | gray-200 | `--line`; table borders, separators |
| Text primary | `#111827` | gray-900 | `--fg`; headings, body |
| Text secondary | `#374151` | gray-700 | `--fg-2`; body copy, table values |
| Text tertiary | `#6b7280` | gray-500 | `--fg-3`; labels, captions, footer |

---

## Severity → color mapping

| Severity | Hex |
|---|---|
| critical, error | `#ee423d` (danger) |
| warning | `#ffc107` |
| success | `#22c55e` |
| info, default | `#3b82f6` |

---

## Applied in
- `cmd/gateway/notification_email_render.go` — `ds*` constants + `dsFontSans`
- ECharts palette in geo-map components (see [[geo-map-design-system]])
