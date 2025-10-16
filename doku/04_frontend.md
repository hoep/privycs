# Frontend-Dokumentation

Das Frontend von Privycs ist eine moderne Single-Page-Anwendung (SPA), die mit Vue.js und dem Composition-API-Stil entwickelt wurde. Sie bietet eine benutzerfreundliche Oberfläche zur Verwaltung der VPN-Infrastruktur.

## Verzeichnisstruktur

Der Frontend-Code befindet sich im `frontend`-Verzeichnis. Die wichtigsten Verzeichnisse sind:

```
frontend/
├── src/
│   ├── components/    # Wiederverwendbare Vue-Komponenten
│   ├── views/         # Anwendungs-Ansichten (Seiten)
│   ├── router/        # Vue Router-Konfiguration
│   ├── stores/        # Pinia-Stores für das State Management
│   ├── styles/        # CSS-Stile und Tailwind-Konfiguration
│   └── ...
├── public/            # Statische Assets
└── index.html         # Haupt-HTML-Datei
```

## NPM-Pakete

Das Frontend verwendet eine Reihe von NPM-Paketen, um die Funktionalität zu implementieren. Die wichtigsten Pakete sind in der `package.json`-Datei aufgeführt:

### Dependencies

- **@headlessui/vue:** Nicht gestylte, barrierefreie UI-Komponenten.
- **@heroicons/vue:** Eine Reihe von hochwertigen SVG-Icons.
- **axios:** Ein Promise-basierter HTTP-Client für den Browser und Node.js.
- **chart.js:** Eine einfache, aber flexible JavaScript-Charting-Bibliothek.
- **date-fns:** Ein modernes JavaScript-Datum-Utility-Bibliothek.
- **echarts:** Eine leistungsstarke, interaktive Charting- und Visualisierungsbibliothek.
- **leaflet:** Eine Open-Source-JavaScript-Bibliothek für interaktive Karten.
- **pinia:** Ein intuitives, typsicheres und erweiterbares State-Management für Vue.
- **vue:** Das progressive JavaScript-Framework.
- **vue-echarts:** Eine Vue.js-Wrapper-Komponente für ECharts.
- **vue-router:** Der offizielle Router für Vue.js.

### Dev Dependencies

- **@vitejs/plugin-vue:** Das offizielle Vite-Plugin für Vue.
- **@vue/eslint-config-prettier:** ESLint-Konfiguration für Vue mit Prettier.
- **@vue/eslint-config-typescript:** ESLint-Konfiguration für Vue mit TypeScript.
- **@vue/test-utils:** Das offizielle Test-Utility-Bibliothek für Vue.
- **autoprefixer:** Ein PostCSS-Plugin zum Hinzufügen von Vendor-Präfixen zu CSS-Regeln.
- **eslint:** Ein Tool zur statischen Code-Analyse.
- **postcss:** Ein Tool zur Transformation von CSS mit JavaScript.
- **prettier:** Ein meinungsstarker Code-Formatierer.
- **tailwindcss:** Ein Utility-First-CSS-Framework.
- **typescript:** Eine typisierte Obermenge von JavaScript, die zu einfachem JavaScript kompiliert wird.
- **vite:** Ein Build-Tool, das ein schnelleres und schlankeres Entwicklungserlebnis für moderne Webprojekte bietet.
- **vitest:** Ein blitzschnelles Unit-Test-Framework, das von Vite angetrieben wird.
