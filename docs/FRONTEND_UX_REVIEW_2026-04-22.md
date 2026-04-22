# Privycs Frontend UX/UI Review

**Datum:** 2026-04-22
**Scope:** Gesamtes Frontend unter `frontend/src/`
**Reviewer:** ui-design-craftsman subagent
**Baseline:** v0.8.1.146
**Fokus:** Mobile-Responsive-Verhalten (Phone + Tablet), plus Desktop-Konsistenz, Accessibility, Dark-Mode

---

## Executive Summary

Die App ist heute **nicht als Primärgerät auf Phones nutzbar**. Drei Blocker stechen heraus:

- Die Sidebar ist kein echter Mobile-Drawer — sie liegt ohne Slide-Animation über dem Content und steht bei geöffnetem Zustand mit ihren 256 px gegenüber den 375 px eines iPhone-SE-Viewports, wodurch etwa 119 px Nutzfläche verbleiben.
- Jede datenintensive Tabelle in den Bereichen VPN, Connectivity und Servers erzwingt Horizontal-Scroll, weil keine davon einen Card-List-Fallback unter dem `md:` Breakpoint bekommt.
- Die Connectivity-Tab-Bar enthält sieben `whitespace-nowrap` Tabs in einem `flex space-x-8` Row, der bei 375 px Viewport-Breite links etwa 320 px Content verliert ohne Scroll-Indikator.

Auf Tablet (768 px Portrait) ist die Experience für Read-Only-Browsing grenzwertig akzeptabel, bricht aber bei jeder Write-Operation, weil Modals für Desktop dimensioniert sind (`sm:max-w-lg`).

Desktop-Polish ist überwiegend konsistent, trägt aber Spacing-Debt (doppel-Padding durch Layout-Wrapper plus View-Header), Hard-Coded-Tailwind-Farben die Theme-Token umgehen, und drei inline Brand-SVG-Duplikate trotz heute konsolidiertem `ProtocolLogo.vue`.

Dark-Mode funktioniert weitgehend, aber die WireGuard-Brand-Rote `#88171A` fällt unter 3:1 Kontrast gegen dunkle Card-Surfaces. Die heute eingeführten Brand-Logos in `ProtocolLogo.vue` benötigen Dark-Mode-Anpassung.

Accessibility hat ein systemisches Problem: `*:focus { outline: none }` in `main.css:38` unterdrückt den nativen Focus-Ring für alle interaktiven Elemente. Die `focus-visible`-Fallback-Regel greift nur auf Elementen die explizit `focus-visible:ring-*` tragen — jedes Icon-Only-Button ohne diesen Workaround ist für Keyboard-User unsichtbar.

---

## P0 — Mobile-Blocker

### P0-1. Sidebar ist kein Mobile-Drawer

**Datei:** `frontend/src/components/layout/DefaultLayout.vue:2-17` + `frontend/src/components/layout/Sidebar.vue`

Sidebar verwendet CSS-Positionierung via Negative-Margin-Kompensation (`ml-0`/`ml-16`/`ml-64` auf Main-Area), nicht `fixed inset-y-0 z-30 translate-x-*`. Backdrop-Overlay existiert (Line 4-8) aber ohne passende Slide-Animation am Sidebar-Element. Auf 375 px Phone-Viewport ergibt sich bei geöffneter Sidebar nur ~119 px Content-Breite — unusable.

**Fix-Richtung:** Sidebar-Wrapper mit `fixed inset-y-0 left-0 z-30 transform transition-transform` auf Mobile, `translate-x-0` wenn offen, `-translate-x-full` wenn geschlossen. Backdrop bleibt wie gehabt aber mit klickfähigem Close-Handler.

### P0-2. Connectivity-Tab-Bar überläuft ohne Scroll

**Datei:** `frontend/src/views/connectivity/DomainRoutingView.vue:21-108`

`<nav class="flex space-x-8">` mit sieben `whitespace-nowrap` Tabs (Networks, Network Groups, Route Templates, Agent Groups, Assignments, Domain Routing, Services). Gesamtbreite ~700 px, Viewport 375 px. Kein `overflow-x-auto`, keine condensed-Darstellung — die rechten Tabs sind unerreichbar ohne visuelle Andeutung.

**Fix-Richtung:** `overflow-x-auto -mx-6 px-6` auf dem Nav-Wrapper + `flex-shrink-0` auf jedem Tab. Alternativ Segmented-Control oder `<select>` unter `md:` Breakpoint.

### P0-3. Domain-Routing-Rules-Tabelle ohne Scroll-Wrapper

**Datei:** `frontend/src/views/connectivity/DomainRoutingView.vue:252-447`

`table-fixed` mit sieben `colgroup`-Prozent-Width-Spalten und `px-6` Cell-Padding. Bei 375 px kommt man auf ~55 px pro Spalte, was alle Texte nach 1-2 Zeichen trunkiert. Kein `overflow-x-auto`-Wrapper, kein Card-List-Fallback.

**Fix-Richtung (Minimum):** `<div class="overflow-x-auto">` um die Tabelle. **Richtiger Fix:** Card-per-Row-Layout unter `md:`.

### P0-4. UnifiedExitPoints-Search-Input Fixed-Width

**Datei:** `frontend/src/views/vpn/unified/UnifiedExitPointsView.vue:267`

Search-Input mit `w-64` = 256 px. Auf 375 px Viewport minus 32 px Padding bleiben 343 px — der Input passt zwar, aber ohne Reserve.

**Fix-Richtung:** `w-full sm:w-64`.

### P0-5. ServerDetailView Quick-Stats `grid-cols-4`

**Datei:** `frontend/src/views/servers/ServerDetailView.vue:51`

`<div class="grid grid-cols-4 gap-4 mt-6">` mit IP-Adressen und FQDN. Auf 375 px ergeben sich ~75 px pro Zelle, IPv4/IPv6/FQDN-Werte wrappen oder clippen.

**Fix-Richtung:** `grid-cols-2 md:grid-cols-4`.

### P0-6. Settings-Sidebar `w-64` hardcoded

**Datei:** `frontend/src/views/settings/SettingsLayout.vue:2-31`

`<div class="flex space-x-6">` mit `<div class="w-64 flex-shrink-0">`. Auf 375 px bleiben `375 - 256 - 24 (gap) = 95 px` für Settings-Content — nicht brauchbar.

**Fix-Richtung:** Settings-Nav auf Mobile in `<details>` Accordion oder `<select>` umwandeln, triggerbar über einen Hamburger-Toggle.

### P0-7. Action-Buttons `p-1.5` sub-44pt

**Datei:** `frontend/src/views/connectivity/DomainRoutingView.vue:389-403` (gleiche Pattern in Templates-Tabelle Line 569)

Vier Action-Buttons (Edit, Sync, Test, Delete) mit `p-1.5 rounded-md` und `w-4 h-4` Icons → effektiv 28×28 px Tap-Target. Apple-HIG: 44pt, Material: 48dp.

**Fix-Richtung:** `p-2.5` für ~36 px, oder Actions in `...`-Overflow-Menu auf Mobile-Rows.

---

## P1 — Mobile-Improvements (Polish)

### P1-1. Dashboard-Header-Wrap-Bug
`frontend/src/views/DashboardView.vue:4-54`. Title + MassDeleteIndicator + Security-Badge + Live-Dot + Refresh-Button im `flex items-center justify-between`. Rechtes Cluster clippt auf 375 px. **Fix:** `flex-col gap-3 sm:flex-row` + `min-w-0 flex-1 truncate` auf Title.

### P1-2. Dashboard-Stat-Cards fixed `h-[150px]`
`frontend/src/views/DashboardView.vue:159-196`. VPN-Status-Card hat drei Protocol-Rows, die bei Font-Scaling überlaufen.
**Fix:** `min-h-[150px]` statt `h-[150px]`.

### P1-3. ActiveShields default `viewMode='both'` auf Mobile
`frontend/src/views/vpn/ActiveShields.vue:190-199`. Map `h-[600px]` + Tabelle `h-[600px]` = 1200 px Scroll vor dem Fold ohne Summary.
**Fix:** Auf Mobile default `viewMode='list'`.

### P1-4. PeersView-Header-Action-Row
`frontend/src/views/PeersView.vue:22-96`. "Create Enrollment Token" Button-Label zu lang für 375 px.
**Fix:** Auf `sm:` kurzes Label ("New Token"), oder Floating-Action-Button.

### P1-5. Inline-Domain-Add-Input `w-64`
`frontend/src/views/connectivity/DomainRoutingView.vue:423-432` + Line 593-601. Input passt gerade so mit Button zusammen.
**Fix:** `w-full` mit `flex gap-2 w-full` um Input+Button.

### P1-6. ToastContainer Safe-Area
`frontend/src/components/ui/ToastContainer.vue`. Wahrscheinlich `fixed bottom-4 right-4` — überlappt mit Safari-Bottom-Toolbar (83pt) auf iPhone.
**Fix:** `bottom-[calc(1rem+env(safe-area-inset-bottom))]`.

---

## Tablet-Befunde

### T-1. Settings-Sidebar-Breite bei 768 px
`SettingsLayout.vue:4`. 256 px Sidebar + 24 px Gap + 48 px Outer-Padding = 440 px für Content auf 768 px Viewport. Cramped.
**Fix:** `w-48` auf `md:`.

### T-2. Connectivity-Tab-Overflow bei 768 px
`DomainRoutingView.vue:21-108`. Sieben Tabs passen gerade, ein zusätzliches Zeichen in übersetztem Label triggert Overflow.
**Fix:** `overflow-x-auto` jetzt, nicht erst wenn sichtbarer Bug.

### T-3. UnifiedExitPoints 6-Stat-Card-Row bei 768 px
`UnifiedExitPointsView.vue:87`. Bei `md:grid-cols-2` entstehen drei Rows à 150 px, bevor Filter-Bar + Tabelle erreicht.
**Fix:** `sm:grid-cols-3 md:grid-cols-6` um auf Tablet single-row.

### T-4. ServerDetailView-Tab-Bar ohne Overflow
`ServerDetailView.vue:82-99`. Bei >5 Tabs wird ohne Indikator überlaufen.
**Fix:** Pre-emptiv `overflow-x-auto`.

---

## Desktop-Konsistenz-Debt

### D-1. Doppel-Padding durch Layout-Wrapper
`DefaultLayout.vue:88`: `container mx-auto px-6 py-8`. View-Header dann nochmal `max-w-7xl mx-auto px-6 py-6`. Bei 1024-1280 px sichtbarer inkonsistenter Indent.
**Fix:** `px-6 py-8` aus Layout entfernen, jede View kontrolliert ihre eigene Horizontal-Rhythmik.

### D-2. Hard-coded Tailwind-Farben bypassing Theme-Tokens
- `DomainRoutingView.vue:160-168`: `bg-blue-100 dark:bg-blue-900/30`, `text-blue-600 dark:text-blue-400`
- `DomainRoutingView.vue:177-186`: `bg-violet-100`, `text-violet-600`, `bg-violet-500`
- `DomainRoutingView.vue:563`: `bg-gray-50 dark:bg-gray-800` in Template-Badges

Theme-System hat `--color-info-*`, `bg-surface-tertiary` — die Raw-Referenzen sollten dorthin.

### D-3. Inkonsistente Icon-Größen in gleicher Table-Row
- `DomainRoutingView.vue:387-404`: `w-4 h-4`
- `UnifiedExitPointsView.vue:528-537`: `h-5 w-5`
- `UnifiedExitPointsView.vue:509-512`: `h-4 w-4` — drei Größen in Nachbarspalten.

**Fix:** `h-4 w-4` standard für Table-Cell-Icons, `h-5 w-5` nur für Standalone-Action-Icons.

### D-4. Inline-Brand-SVGs bypassen `ProtocolLogo`
Trotz heutiger Consolidation:
- `UnifiedExitPointsView.vue:528-537` — inline WG + OVPN SVG
- `DashboardView.vue:161` — inline
- `DashboardView.vue:171` — inline

Nur `DomainRoutingView.vue:348` nutzt `<ProtocolLogo>`. Alle drei Stellen routen, um Single-Source-of-Truth zu erzwingen — was auch D-M-1 (Dark-Mode-Kontrast) in einem Schritt fixt.

### D-5. Inkonsistente Modal-Header-Styles
- `DomainRoutingView.vue:635-639`: `<DialogTitle class="text-lg font-semibold text-text">` + `<p class="mt-1 text-sm text-text-secondary">` in `<div class="p-6">`
- Andere Modals (PeersView, ShieldList): `<div class="p-4 border-b border-border">` + `<h3 class="text-lg">`

Padding (p-4 vs p-6) und Divider (border-b vs absent) inkonsistent.

**Fix:** `ModalHeader` Component oder standardisierte `p-6 border-b border-border`.

---

## Accessibility-Gaps

### A-1. Globale Focus-Ring-Unterdrückung
`main.css:37-39`: `*:focus { outline: none; }`. Systemischste A11y-Wunde im Codebase. `focus-visible`-Fallback bei Line 41 greift nur auf Elementen mit `focus-visible:ring-*`-Klassen.

**Fix:** Die Global-Regel entfernen; `focus:outline-none focus-visible:ring-2 focus-visible:ring-primary-500` nur dort wo visueller Pressed-State existiert.

### A-2. Icon-Only-Buttons ohne `aria-label`
`DomainRoutingView.vue:389-403`: Nutzt `title="Edit"`, nicht `aria-label`. `title` wird nicht von allen Screen-Readern auf allen Plattformen gesprochen und ist auf Touch unzugänglich.

**Fix:** `aria-label="Edit routing rule"` etc.

### A-3. Status-Dots nur farblich
`DashboardView.vue:33`, `UnifiedExitPointsView.vue:574-582`: `w-2 h-2 rounded-full bg-success-500`. Rot/Grün-Blinde (8% der Männer) können online/offline nicht unterscheiden.

**Fix:** `<span class="sr-only">Online</span>` neben Dot, oder zweite visuelle Differenzierung (Shape, Icon).

### A-4. Sortable-Table-Header ohne Sort-Richtung-Label
`DomainRoutingView.vue:265-270`: Sort-Button rendert Chevron-Icon, hat aber kein `aria-label` für Richtung.

**Fix:** `aria-label="Sort by service, currently ascending"` computed aus Sort-State.

### A-5. HeadlessUI-Menus mit `ring-black ring-opacity-5`
`PeersView.vue:55`: Hard-coded `ring-black` im MenuItems — in Dark-Mode invisible (dunkler Ring auf dunklem Surface).

**Fix:** `ring-border` aus Theme-Token oder `border border-border`.

---

## Dark-Mode-Issues

### D-M-1. WireGuard-Red `#88171A` Dark-Mode-Kontrast
`UnifiedExitPointsView.vue:528`, `DashboardView.vue:161`, `ProtocolLogo.vue` (heute eingeführt). SVG-Fill `#88171A` hat ~2.3:1 Kontrast gegen `--ui-card` dunkel (`#1f2937`). WCAG 2.1 UI-Component fordert 3:1.

**Fix-Optionen:**
- Dark-Mode: Fill zu `#c43b3f` aufhellen
- Oder: Icon in colored-Chip wrappen mit eigenem Background

### D-M-2. `ring-black` invisible im Dark-Mode
`PeersView.vue:55` (auch A-5 oben). Near-Black-Ring auf Dark-Surface → null visuelle Trennung.

### D-M-3. Template-Badges mit `bg-gray-50 dark:bg-gray-800`
`DomainRoutingView.vue:563`. `gray-800` (`#1f2937`) gegen Card-Background `#1f2937` → null Kontrast, Badge unsichtbar.

**Fix:** `bg-surface-tertiary` Token.

### D-M-4. Security-Badge mit `/20` Opacity
`DashboardView.vue:28`: `bg-error-50 dark:bg-error-900/20 border-error-200 dark:border-error-800`. Dark-Mode sehr faint. Subjektiv — evtl. beabsichtigt für "Subtle Alert"-Stil. Text-Kontrast `text-error-700 dark:text-error-300` gegen transparenten BG verifizieren (WCAG 4.5:1 für Text).

---

## Empfohlener Erst-Sprint

Diese acht Items zusammen würden Phone-Usability unblocken, ohne Backend oder Business-Logic anzufassen. Reihenfolge nach ROI:

1. **Mobile-Sidebar fixen** — `DefaultLayout.vue` + `Sidebar.vue`. Größtes Impact-Item.
2. **Connectivity-Tab-Bar `overflow-x-auto`** — `DomainRoutingView.vue:20-109`. 15-min-Change, unblocked Connectivity komplett.
3. **`*:focus { outline: none }` aus `main.css:37-39` entfernen** — sitewide Keyboard-Nav unblocked.
4. **SettingsLayout responsive** — `flex-col md:flex-row`, Mobile-Nav als `<select>` oder Accordion. ~2h Arbeit.
5. **ServerDetailView `grid-cols-2 md:grid-cols-4`** — `ServerDetailView.vue:51`. Minimal-Change mit Grossimpact.
6. **Alle Data-Tables in `overflow-x-auto`** — Sweep-Task, evtl. CI-Lint-Regel.
7. **Inline Brand-SVGs durch `ProtocolLogo` ersetzen** — D-4 + D-M-1 in einem Schritt.
8. **`aria-label` auf alle Icon-Only-Buttons** — A-2-Sweep.

Geschätzte Gesamt-Engineering-Zeit: ~2-3 Personentage.

---

## Appendix — Aktueller Codebase-Stand beim Review

Shipped am 2026-04-22 bis v0.8.1.146:

- Status-Dots (grün/rot) in Connectivity → Domain Routing Dropdown und Tabelle (`is_connected` Flag)
- `ProtocolLogo.vue` neu geschrieben mit offiziellen WireGuard + OpenVPN Brand-SVGs
- Lokales Test-Plan-Preview im Domain-Routing-Test-Modal
- Neuer UI-Endpoint `/exits-ui` returniert disconnected + dns-only Exits

Zwei **Follow-up-Beobachtungen** direkt aus heutiger Arbeit:

1. **ProtocolLogo-Consolidation unvollständig:** Drei Stellen (UnifiedExitPointsView + 2× DashboardView) haben weiterhin inline Brand-SVGs statt Component-Usage. D-4 im Report.
2. **Brand-Farbe Dark-Mode-marginal:** WireGuard-Red `#88171A` heute eingeführt, in Dark-Mode 2.3:1 Kontrast. D-M-1 im Report.

Beide sind billige Follow-up-Commits aus dem heutigen Context, eignen sich für den nächsten Mobile-Sprint-Eingang.

---

## Nicht-Ziele dieses Reviews

- **Kein Code** geschrieben — nur Analyse und Beschreibung
- **Keine Design-System-Rewrite**-Vorschläge — Tailwind + HeadlessUI + Pinia bleiben
- **Build/Deploy-Pipeline** nicht betrachtet — nur gerenderte UX

---

**Format:** Frontend UX Review v1.0
**Next Review:** Nach Erst-Sprint-Abschluss, oder alle 6 Monate
