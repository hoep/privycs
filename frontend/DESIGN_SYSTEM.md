# Privycs Design-System (Frontend)

Vue 3 + TypeScript (Composition API), Tailwind CSS 3, Headless UI (`@headlessui/vue`), Heroicons.

## 1. Farben — nie Literale, immer Tokens

Drei Schichten:

1. **Rohskalen** in `src/styles/themes/default.css`, als RGB-Tripel *ohne* `rgb()`:
   `--color-primary-500: 0 205 171;` → Nutzung `rgb(var(--color-primary-500))` bzw. Tailwind `text-primary-500`.
   Das Tripel-Format existiert, damit Tailwinds Opacity-Modifier funktionieren.
   Skalen: primary (Teal `#00cdab`), secondary, success, warning, error, info — plus Protokoll-Marken
   `--color-proto-{wireguard|openvpn|ipsec|amneziawg}` (WG rot `#88171a`, OpenVPN orange, IPSec blau, AmneziaWG indigo).
2. **Semantische Tokens**, ebenfalls dort: `--color-text{,-secondary,-tertiary}`, `--color-surface`,
   `--color-background`, `--color-border` sowie `--ui-card`, `--ui-input`, `--ui-sidebar`, `--ui-content`.
   Der Dark Mode kippt **genau diese** im `.dark`-Block — nie die Rohskalen.
3. **Kit-Aliase** in `console-kit.css :root`: `--fg`, `--fg-2/-3/-4`, `--card`, `--surface-2`,
   `--line`, `--line-2`, `--line-teal`, `--teal`, `--ok-fg`, `--warn-fg`, `--danger-fg`, `--mono`, `--sans`.

**Regel:** In Views und Kits `var(--fg-2)`, `var(--card)`, `var(--teal)` verwenden — niemals Hex-Werte,
niemals `text-gray-500`. Dark Mode und Theme-Wechsel funktionieren dann von selbst.

Typografie: `--sans` = Inter, `--mono` = Fira Code, beide selbst gehostet (kein CDN).
Monospace ist bedeutungstragend: Kicker, Zahlen, IDs, Statuszeilen.

## 2. Headless UI statt nativer Formularelemente

Native `<select>`, `<input type="checkbox">` usw. sind nicht zulässig. Fertige Wrapper in `src/components/ui/`:

| statt | nimm |
|---|---|
| `<select>` | `AppListbox` (single + multi) |
| Checkbox | `AppCheckbox`, `AppCheckboxGroup` |
| Radio | `AppRadioGroup` |
| Toggle | `AppSwitch` |
| `<input type="number">` | `NumberInput` |
| Range | `AppSlider` |
| Tooltip | `AppTooltip`, `HelpTooltip` |

Gründe: einheitliche Token-Optik, Tastatur- und ARIA-Verhalten aus Headless UI, und `AppListbox`
**teleportiert sein Dropdown nach `<body>`** mit fixer Positionierung — sonst beschneidet jeder
scrollende Container (Modal, Karte) die Optionsliste.

Falle: `NumberInput` reicht `min`/`max` **nicht** an das native Feld durch — Grenzen selbst validieren.

## 3. Modale Dialoge — das `.dlg`-Kit

Jedes neue Modal nutzt `src/assets/dlg-kit.css` (global in `main.js` importiert) auf einem
Headless-UI-`Dialog`. Nicht selbst bauen, nicht per scoped CSS nachahmen.

```vue
<DialogPanel class="dlg dlg--md">
  <div class="dlg-head">
    <span class="gi"><Icon /></span>
    <div>
      <span class="k"><span class="br">[</span> KICKER <span class="br">]</span></span>
      <DialogTitle as="h3">Titel</DialogTitle>
      <p class="sub">Kurzbeschreibung</p>
    </div>
    <button class="x" @click="close"><XMarkIcon /></button>
  </div>
  <div class="dlg-body">
    <label class="flabel">Feld</label>
    <input class="inp" />
    <p class="fhint">Hinweis</p>
  </div>
  <div class="dlg-foot dlg-foot--end">
    <div class="foot-btns">
      <button class="btn btn-ghost">Abbrechen</button>
      <button class="btn btn-primary">Speichern</button>
    </div>
  </div>
</DialogPanel>
```

Breiten: `.dlg--sm` 480 px, `.dlg--md` 640 px, ohne Modifier 1240 px (zweispaltig `.form-pane` + `.prev-pane`).
Weitere Bausteine: `.dlg-sec` mit `.sec-t`/`.sec-d`, `.dlg-grid`, `.ocard`/`.ocard.sel` (Auswahlkacheln),
`.tg`/`.tg.on` (Inline-Toggle), `.inp-err` + `.fhint-err` (Fehlerzustand), `.inp.mono`.

**Kollisionsregel:** Alle generischen Klassennamen (`.inp`, `.btn`, `.sel`, `.tg`, `.ocard`) gelten
ausschliesslich als Nachfahren von `.dlg`. Das Kit ist global, damit es Headless-UI-Panels am App-Root
erreicht — ausserhalb eines `.dlg`-Panels bleiben diese Namen unberührt (es gibt z. B. ein globales `.btn`).

Für einfache Ja/Nein-Rückfragen nichts Neues bauen: `DialogContainer` und `ConfirmationModal` existieren.

## 4. Seiten-Kits

Grössere Bereiche haben eigene Rezept-Sammlungen; ihre Klassen wirken nur unter der Scope-Klasse
am Wurzelelement der Ansicht:

| Kit | Scope | Bereich |
|---|---|---|
| `console-kit.css` | global | Konsolen-Seiten: `.phead`, `.qa`, Statuskarten |
| `settings-kit.css` | `.set-scope` | Einstellungen |
| `agent-config-kit.css` | `.cfg-scope` | Agent-Konfiguration |
| `self-service-kit.css` | `.pf-scope` | Self-Service-Portal |

## 5. Kurzregeln

- Tokens statt Farbwerten — ausnahmslos.
- Kein natives `<select>`/`<input type="checkbox">` — Wrapper aus `components/ui/`.
- Neue Modals: `.dlg` auf einem Headless-UI-`Dialog`.
- Keine ungefragten Änderungen an bestehenden Ansichten.
- Jede neue `ui/`-Komponente bekommt eine `.spec.js` daneben (aktuell hat jede eine).
