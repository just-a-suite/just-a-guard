# 🏛️ Architecture Technique — `just-a-guard`

Ce document décrit l'architecture logicielle de `just-a-guard`, conçue autour de trois principes directeurs : **Performance**, **Portabilité multiplateforme** et **Confidentialité absolue (Privacy-by-Design)**.

---

## 1. Vue d'ensemble : "Go Core + Native Clients"

`just-a-guard` sépare strictement les capteurs système de chaque OS de l'intelligence d'analyse écrite en Go pur (`core/`), et cloisonne l'accès réseau uniquement à la mise à jour asynchrone des listes publiques de menaces :

```text
+----------------------------------------------------------------------+
|                    CLIENTS NATIFS (`clients/`)                       |
|                                                                      |
|  +-------------------------------+  +-----------------------------+  |
|  |   clients/android (Kotlin)    |  | clients/desktop (Wails/Fyne)|  |
|  | - NotificationListener        |  | - Surveillance presse-pap.  |  |
|  | - TelephonyCallback           |  | - Fenêtres actives / VoIP   |  |
|  | - UsageStats / App active     |  | - Tray icon & alertes OS    |  |
|  +---------------+---------------+  +-------------+---------------+  |
+------------------|--------------------------------|------------------+
                   | FFI via gomobile (.aar)        | Import Go direct
                   +----------------+---------------+
                                    v
+----------------------------------------------------------------------+
|                   CŒUR D'ANALYSE (`core/` - Go)                      |
|                                                                      |
|  [ guard.go & types.go : Façade publique agnostique de l'OS ]        |
|                                   |                                  |
|                 +-----------------+-----------------+                |
|                 v                                   v                |
|  +-----------------------------+     +----------------------------+  |
|  |     internal/analyzer       |     |     internal/session       |  |
|  |     (100 % HORS-LIGNE)      |     |     (100 % HORS-LIGNE)     |  |
|  | - Extraction d'URLs         |     | - Machine à états temp.    |  |
|  | - Homoglyphes / IDN         |     | - Corrélation Comm+Banque  |  |
|  | - Règles sémantiques        |     | - Détection rafale OTP     |  |
|  +--------------+--------------+     +-------------+--------------+  |
|                 ^                                  |                 |
|                 | Lecture base locale              |                 |
|  +--------------+--------------+                   |                 |
|  |     internal/updater        |                   |                 |
|  |    (Réseau cloisonné)       |                   |                 |
|  | - Sync quotidienne          |                   |                 |
|  |   des listes publiques      |                   |                 |
|  +-----------------------------+                   |                 |
|                                                    v                 |
|                 [ Verdict : Safe | Warning | Critical ]              |
|                 [ Explication en langage naturel claire ]            |
+----------------------------------------------------------------------+
```

---

## 2. Les couches et modules applicatifs

### A. Le Cerveau : `core/` (100 % Go pur)
Le module Go (`://github.com`) constitue l'intégralité de la logique métier. Il reste totalement agnostique de la plateforme hôte grâce à des abstractions d'événements génériques.

* **`core/guard.go` & `core/types.go` (Façade publique) :** Point d'entrée unique exporté vers les clients (`AnalyzeText`, `UpdateCommunicationState`, `NotifySensitiveContext`, `SyncDefinitions`). Les structures de données utilisent des types simples compatibles aussi bien avec un import Go natif qu'avec `gomobile`.
* **`core/internal/analyzer/` (Zéro réseau) :** Analyse chaque contenu textuel (SMS, notification, email, presse-papiers) uniquement en mémoire vive : heuristiques structurelles sur les URLs, détection de caractères homoglyphes, mots-clés d'urgence psychologique et comparaison avec la base locale.
* **`core/internal/session/` (Zéro réseau) :** Machine à états temporelle protégée contre les accès concurrents qui croise les événements récents (communication vocale/visio active + accès à une application/site bancaire ou réception d'un code OTP).
* **`core/internal/updater/` (Seul module autorisé à utiliser `net/http`) :** Télécharge périodiquement en arrière-plan des listes open-source statiques de domaines malveillants (ex: *OpenPhish*, *URLhaus*) et les stocke localement après vérification d'intégrité.
* **`core/cmd/cli/` :** Binaire en ligne de commande permettant d'exécuter des scénarios de test, de benchmarker l'analyseur ou d'auditer manuellement un texte sur ordinateur.

### B. Les Enveloppes Natives : `clients/`
Les clients restent volontairement fins et ne contiennent **aucune règle de détection** :

1. **`clients/android/` (Kotlin / Jetpack Compose) :**
   * **`NotificationListenerService` :** Intercepte les notifications entrantes (SMS, messageries) avec le consentement explicite de l'utilisateur et transmet leur contenu en mémoire au moteur Go via l'archive `justaguard.aar` (`gomobile`).
   * **`TelephonyCallback` & Surveillance d'application :** Observe uniquement l'état des appels (en cours / raccroché, numéro inconnu) et l'ouverture d'applications listées comme sensibles.
   * **Gestionnaire d'alertes :** Déclenche une alerte visuelle et haptique immédiate si le moteur Go retourne un verdict `CRITICAL`.
2. **`clients/desktop/` (Architecture cible — Wails ou Fyne) :**
   * Application Desktop unifiée en Go (**Wails** ou **Fyne**) qui importe directement le module `core/` comme package Go standard, sans pont C ni processus séparé.
   * Tourne discrètement dans la barre des tâches (*System Tray*) pour surveiller le presse-papiers, les fenêtres actives ou les appels VoIP (Teams, Discord, WhatsApp Desktop) et afficher des fenêtres d'alerte natives instantanées.

### C. L'Automatisation : `scripts/`
Le dossier `scripts/` centralise les commandes de compilation afin de garantir des builds reproductibles :
* **`build-android.sh` :** Exécute `gomobile bind -target=android -androidapi 26` sur `./core` et place l'archive générée (`justaguard.aar`) directement dans `clients/android/app/libs/`.
* **`build-cli.sh` :** Compile le binaire `core/cmd/cli` pour les environnements de développement et de test.

---

## 3. Garanties de sécurité et de confidentialité

| Risque potentiel | Mesure architecturale mise en place |
| :--- | :--- |
| **Fuite des messages ou liens reçus** | Les packages `internal/analyzer` et `internal/session` n'importent **aucun package réseau** (`net`, `net/http`). Aucun lien reçu par l'utilisateur n'est jamais interrogé en ligne en temps réel (ce qui évite également de déclencher des tokens de pistage contenus dans les URLs de phishing). |
| **Traçage lors des mises à jour** | `internal/updater` effectue uniquement des requêtes `GET` anonymes vers des dépôts statiques publics, sans identifiant unique d'appareil ni télémétrie. |
| **Stockage persistant sensible** | Les messages, notifications et contextes analysés sont traités **uniquement en RAM** et immédiatement oubliés après le calcul du verdict. Seules les listes publiques de domaines malveillants sont persistées sur disque. |
| **Boîte noire opaque** | L'analyse repose sur des règles déterministes et explicables, garantissant une consommation ressource négligeable et un audit simple du code source. |

---

## 4. Pipeline de développement et tests

1. **Développement rapide sur PC (`core/`) :** Toutes les règles de détection sont développées et validées via des tests unitaires Go standards (`go test -v ./...`) et le simulateur CLI (`core/cmd/cli`).
2. **Compilation des artefacts (`scripts/`) :** Génération des binaires Desktop/CLI et de l'archive Android (`.aar` via `gomobile`).
3. **Intégration UI (`clients/`) :** Assemblage des interfaces natives (Kotlin/Compose sur Android, Wails/Fyne sur Desktop) et tests sur émulateurs ou appareils physiques.
