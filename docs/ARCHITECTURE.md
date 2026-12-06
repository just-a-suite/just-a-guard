# 🏛️ Architecture Technique — `just-a-guard`

Ce document décrit l'architecture logicielle de `just-a-guard`, conçue autour de trois principes directeurs : **Performance**, **Portabilité multiplateforme** et **Confidentialité absolue (Privacy-by-Design)**.

---

## 1. Vue d'ensemble : "Go Core + Native Clients"

`just-a-guard` sépare strictement les capteurs système de chaque OS de l'intelligence d'analyse écrite en Go pur (`core/`), et cloisonne l'accès réseau et disque uniquement à la mise à jour asynchrone des listes publiques de menaces :

```text
+-----------------------------------------------------------------------+

|                    CLIENTS NATIFS (`clients/`)                        |
|                                                                       |
|  +-------------------------------+  +------------------------------+  |
|  |   clients/android (Kotlin)    |  | clients/desktop (Wails/Fyne) |  |
|  | - NotificationListener        |  | - Surveillance presse-pap.   |  |
|  | - TelephonyCallback           |  | - Fenêtres actives / VoIP    |  |
|  | - UsageStats / App active     |  | - Tray icon & alertes OS     |  +
|  +---------------+---------------+  +-------------+----------------+  |
+------------------|--------------------------------|-------------------+

                   | FFI via gomobile (.aar)        | Import Go direct
                   +----------------+---------------+
                                    | (Événements entrants)
                                    v
+-----------------------------------------------------------------------+

|                   CŒUR D'ANALYSE (`core/` - Go)                       |
|                                                                       |
|  [ guard.go & types.go : Façade publique agnostique de l'OS ]         |
|          |                |                               ^           |
|          |                +---------------+               |           |
|          v                                v               |           |
|  +-----------------------------+  +------------------------------+    |
|  |     internal/analyzer       |  |      internal/session        |    |
|  |  (100 % RAM / ZÉRO RÉSEAU)  |  |  (100 % RAM / ZÉRO RÉSEAU)  |    |
|  | - Extraction d'URLs/domaines|  | - Machine à états temp.      |    |
|  | - Homoglyphes / @ / IP      |  | - Corrélation Comm + Banque  |    |
|  | - Marques texte & domaines  |  | - Détection rafale OTP       |    |
|  +---^----------^-------+------+  +------^----------^-----+------+    |
|      |          |       |                |          |     |           |
|      |          |       +-------+--------+          |     |           |
|      |          |               |                   |     |           |
|      |          |               v                   |     |           |
|      |          |   +-------------------------+     |     |           |
|      |          |   | Verdict: Safe|Warn|Crit |-----+     |           |
|      |          |   | Explication claire      | (Retour)  |           |
|      |          |   +-------------------------+           |           |
|      |          |                                         |           |
|      | embed    | ApplySpec                      ApplySpec| embed     |
|      | init     | (Hot-Reload)                (Hot-Reload)| init      |
|  +---+----------+-----------+     +-----------------------+--------+  |
|  |       core/rules         |     |       internal/updater         |  |
|  |  - default_rules.json    |<----+    (Seul module avec net/http) |  |
|  |  - ParseUnified()        |     | - Sync anonyme multi-feeds    |  |
|  +--------------------------+     | - Filtrage safe_root_domains   |  |
|                                   | - Cache disque atomique        |  |
|                                   +--------------------------------+  |
+-----------------------------------------------------------------------+
```

---

## 2. Les couches et modules applicatifs

### A. Le Cerveau : `core/` (100 % Go pur)
Le module Go (`just-a-guard/core`) constitue l'intégralité de la logique métier. Il reste totalement agnostique de la plateforme hôte grâce à des abstractions d'événements génériques.

* **`core/guard.go` & `core/types.go` (Façade publique) :** Point d'entrée unique exporté vers les clients (`AnalyzeIncomingMessage`, `UpdateCallState`, `NotifySensitiveContext`, `SaveUserRules`, `SyncDefinitions`, `SetRulesChannel`). Les structures utilisent des types plats (`Verdict` avec `ReasonsJoined`) compatibles aussi bien avec `gomobile` qu'avec un import Go direct.
* **`core/rules/` (Base embarquée & Parsing unifié) :** Embarque `default_rules.json` via `//go:embed` pour garantir une protection immédiate dès l'installation hors-ligne. Centralise la validation JSON, la normalisation du texte (`NormalizeText`), le nettoyage des domaines (`CleanDomain`), le dédoublonnage et la fusion avec les éventuelles règles personnalisées de l'utilisateur (`user_rules.json`).
* **`core/internal/analyzer/` (100 % mémoire vive, zéro réseau, zéro disque) :** Extrait et analyse chaque lien (avec ou sans schéma `http://`) et le corps du message uniquement en RAM : heuristiques structurelles sur les URLs, détection de caractères homoglyphes IDN/Punycode, pièges `@`, adresses IP directes, raccourcisseurs, mots-clés d'urgence, usurpation de marque dans le texte ou l'URL, et listes noires locales. Les règles actives sont lues sans verrou via `atomic.Pointer`.
* **`core/internal/session/` (100 % mémoire vive, zéro réseau, zéro disque) :** Machine à états temporelle protégée par mutex qui croise les événements récents : communication vocale/visio active avec un numéro inconnu (y compris durant une période de rémanence *cooldown* après raccrochage) + ouverture d'une application/page bancaire ou réception d'un code OTP / 3D-Secure.
* **`core/internal/updater/` (Seul module autorisé à utiliser `net/http` et `os`) :** Télécharge périodiquement en arrière-plan le fichier de règles unifié et un ou plusieurs flux publics de domaines malveillants (ex: *OpenPhish*), filtre les domaines racines partagés (`safe_root_domains`) pour éviter les faux positifs, vérifie leur intégrité avant toute écriture atomique sur disque et recharge `analyzer` et `session` à chaud.
* **`core/cmd/cli/` :** Binaire en ligne de commande permettant d'exécuter des scénarios de test, de benchmarker l'analyseur ou d'auditer manuellement un texte sur ordinateur.

### B. Les Enveloppes Natives : `clients/`
Les clients restent volontairement fins et ne contiennent **aucune règle de détection** :

1. **`clients/android/` (Kotlin / Jetpack Compose) :**
   * **`NotificationListenerService` :** Intercepte les notifications entrantes (SMS, messageries) avec le consentement explicite de l'utilisateur et transmet leur contenu en mémoire au moteur Go via l'archive `justaguard.aar` (`gomobile`).
   * **`TelephonyCallback` & Surveillance d'application :** Observe uniquement l'état des appels (en cours / raccroché, numéro inconnu) et l'ouverture d'applications listées comme sensibles.
   * **Gestionnaire d'alertes :** Déclenche une alerte visuelle et haptique immédiate si le moteur Go retourne un verdict `CRITICAL`.
2. **`clients/desktop/` (Architecture cible — Wails ou Fyne) :**
   * Application Desktop unifiée en Go (**Wails** ou **Fyne**) qui importe directement le module `core/` comme package Go standard, sans pont C ni processus réseau local.
   * Tourne discrètement dans la barre des tâches (*System Tray*) pour surveiller le presse-papiers, les fenêtres actives ou les appels VoIP (Teams, Discord, WhatsApp Desktop) et afficher des fenêtres d'alerte natives instantanées.

### C. L'Automatisation : `scripts/`
Le dossier `scripts/` centralise les commandes de compilation afin de garantir des builds reproductibles :
* **`build-android.sh` :** Exécute `gomobile bind -target=android -androidapi 26` sur `./core` et place l'archive générée (`justaguard.aar`) directement dans `clients/android/app/libs/`.
* **`build-cli.sh` :** Compile le binaire `core/cmd/cli` pour les environnements de développement et de test.

---

## 3. Garanties de sécurité et de confidentialité

| Risque potentiel | Mesure architecturale mise en place |
| :--- | :--- |
| **Fuite des messages ou liens reçus** | Les packages `internal/analyzer`, `internal/session` et `rules` sont soumis à une **liste blanche stricte d'imports AST** (`TestOfflineArchitectureIsolation`), interdisant tout package réseau (`net`, `net/http`), d'accès disque (`os`) ou d'exécution système. Aucun lien reçu par l'utilisateur n'est jamais interrogé en ligne. |
| **Traçage lors des mises à jour** | `internal/updater` effectue uniquement des requêtes `GET` anonymes avec un `User-Agent` générique vers des dépôts statiques publics, sans identifiant unique d'appareil ni télémétrie. |
| **Corruption des définitions** | Toute mise à jour distante ou surcharge utilisateur (`SaveUserRules`) est validée et appliquée en mémoire **avant** d'être écrite sur disque de manière atomique (`.tmp` + `os.Rename`), avec limite stricte de taille téléchargée (5 Mo) et vérification d'empreinte `SHA-256`. |
| **Faux positifs sur plateformes légitimes** | Les domaines racines partagés (`safe_root_domains`, comme `google.com` ou `github.io`) sont automatiquement filtrés lors de l'import des flux publics afin de ne bloquer que les sous-domaines malveillants spécifiques. |
| **Stockage persistant sensible** | Les messages, notifications et contextes analysés sont traités **uniquement en RAM** et immédiatement oubliés après le calcul du verdict. Seules les listes publiques de règles et domaines malveillants sont persistées dans le répertoire privé de l'application (`0700`). |

---

## 4. Pipeline de développement et tests

1. **Développement rapide sur PC (core/) :** Toutes les règles de détection, les fusions utilisateur et l'isolation hors-ligne AST sont validées via go test -v ./... et le simulateur CLI (core/cmd/cli).
2. **Compilation des artefacts (scripts/) :** Génération des binaires Desktop/CLI et de l'archive Android (.aar via gomobile).
3. **Intégration UI (clients/) :** Assemblage des interfaces natives (Kotlin/Compose sur Android, Wails/Fyne sur Desktop) et tests sur émulateurs ou appareils physiques.
