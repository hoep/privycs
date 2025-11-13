# Anleitung zur Erstellung eines neuen Releases

Dieses Dokument beschreibt den Prozess zur Erstellung eines neuen, versionierten Releases für das PrivyCS-Projekt. Der Prozess ist automatisiert und wird durch das Erstellen und Pushen eines Git-Tags ausgelöst.

## Zusammenfassung

Der Release-Prozess wird von einem GitHub Actions Workflow gesteuert, der automatisch:
1.  Das **Frontend** baut und als `.tar.gz`-Archiv paketiert.
2.  Das **Backend** (`agent` und `gateway`) für Linux (amd64, arm64) baut.
3.  Installationspakete für das Backend erstellt: `.deb` (Debian/Ubuntu), `.rpm` (Fedora/CentOS) und `.tar.gz`-Archive.
4.  Ein **GitHub Release** erstellt, das alle oben genannten Artefakte sowie einen automatisch generierten Changelog enthält.

## Voraussetzungen

- Sie benötigen Schreibrechte für das GitHub-Repository, um Tags pushen zu können.
- Stellen Sie sicher, dass Ihr lokaler `main`-Branch auf dem neuesten Stand ist.
  ```bash
  git checkout main
  git pull origin main
  ```

## Schritt-für-Schritt-Anleitung

Um ein neues Release zu erstellen, müssen Sie einen **annotierten Git-Tag** erstellen und diesen an das GitHub-Repository pushen.

### 1. Version auswählen

Wählen Sie eine Versionsnummer, die dem [Semantic Versioning](https://semver.org/) (SemVer) Standard folgt. Das Format ist `vMAJOR.MINOR.PATCH` (z.B. `v1.2.3`). Das `v` am Anfang ist obligatorisch, um den Workflow auszulösen.

### 2. Annotierten Tag erstellen

Erstellen Sie den Tag mit dem folgenden Befehl. Die `-a` Flag steht für "annotiert", was wichtig ist, um eine Release-Nachricht hinzuzufügen.

```bash
git tag -a v<VERSION> -m "Zusammenfassung der Änderungen für dieses Release"
```

**Beispiel für Version `v1.4.2`:**
```bash
git tag -a v1.4.2 -m "Release v1.4.2: Behebt den Login-Bug und fügt das neue Dashboard-Widget hinzu."
```
Die Nachricht (`-m`) sollte eine kurze, prägnante Zusammenfassung der wichtigsten Änderungen sein. Sie wird für den Titel des GitHub Releases verwendet.

### 3. Tag an das Repository pushen

Pushen Sie den neu erstellten Tag an das `origin`-Remote (GitHub):

```bash
git push origin v<VERSION>
```

**Beispiel:**
```bash
git push origin v1.4.2
```

## Was passiert als Nächstes?

Sobald der Tag gepusht wurde, passiert Folgendes automatisch:

1.  Ein neuer GitHub Actions Workflow startet. Sie können den Fortschritt im "Actions"-Tab Ihres GitHub-Repositorys verfolgen.
2.  Nach erfolgreichem Abschluss des Workflows (ca. 5-10 Minuten) finden Sie das neue Release auf der **"Releases"**-Seite Ihres Repositorys (rechts in der Seitenleiste).
3.  Das Release enthält:
    - Den Tag-Namen als Titel.
    - Einen automatisch generierten Changelog mit den Commits seit dem letzten Release.
    - Alle Artefakte (`.deb`, `.rpm`, `.tar.gz` für Agent und Gateway sowie das Frontend-Archiv) zum Herunterladen.

---
**Wichtig:** Erstellen Sie Tags nur für stabile und veröffentlichungsreife Commits auf dem `main`-Branch.
