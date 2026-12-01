# 🏛️ Architecture Technique — `just-a-guard`

Ce document décrit l'architecture logicielle de `just-a-guard`, conçue autour de trois principes directeurs : **Performance**, **Portabilité** et **Confidentialité absolue (Privacy-by-Design)**.

---

## 1. Vue d'ensemble : "Go Core + Native Android Shell"

`just-a-guard` sépare strictement les capteurs système Android de l'intelligence d'analyse écrite en Go pur, et cloisonne l'accès réseau uniquement à la mise à jour asynchrone des listes publiques de menaces :

```text
+---------------------------------------------------------------------+
|                        SYSTÈME ANDROID (OS)                         |
|                                                                     |
|  [NotificationListener]   [TelephonyCallback]   [UsageStats/App]    |
+------------+-----------------------+--------------------+-----------+
             | Texte brut            | État d'appel       | App active
             v                       v                    v
+---------------------------------------------------------------------+
|               ENVELOPPE NATIVE ANDROID (Kotlin)                     |
|  - Capture des événements système en arrière-plan                   |
|  - Affichage des alertes prioritaires (Overlay / Notifications)     |
+---------------------------------+-----------------------------------+
                                  | Appel FFI via gomobile (.aar)
                                  v
+---------------------------------------------------------------------+
|                   CŒUR D'ANALYSE (`core/` - Go)                     |
|                                                                     |
|  +-----------------------+     +-------------------------------+    |
|  |   internal/analyzer   |     |       internal/session        |    |
|  |  (100 % HORS-LIGNE)   |     |      (100 % HORS-LIGNE)       |    |
|  | - Extraction d'URLs   |     | - Machine à états temporelle  |    |
|  | - Homoglyphes / IDN   |     | - Corrélation Appel + Banque  |    |
|  | - Règles sémantiques  |     | - Détection rafale OTP/SMS    |    |
|  +-----------+-----------+     +---------------+---------------+    |
|              ^                                 |                    |
|              | Lecture base locale             |                    |
|  +-----------+-----------+                     |                    |
|  |   internal/updater    |                     |                    |
|  | (Réseau cloisonné)    |                     |                    |
|  | - Sync quotidienne    |                     |                    |
|  |   des listes publiques|                     |                    |
|  +-----------------------+                     |                    |
|                                                v                    |
|               [ Décision : Safe | Warning | Critical ]              |
|               [ Explication en langage naturel claire ]             |
+---------------------------------------------------------------------+
```

---

## 2. Les couches et modules applicatifs

### A. Le Cerveau : `core/` (100 % Go pur)
Le module Go constitue l'intégralité de la logique métier et reste totalement agnostique de la plateforme hôte.

* **`core/guard.go` (Façade publique) :** Point d'entrée unique exporté vers Android via `gomobile bind` (`AnalyzeMessage`, `UpdateCallState`, `NotifyForegroundApp`, `SyncDefinitions`).
* **`core/internal/analyzer/` (Zéro réseau) :** Analyse chaque message et lien uniquement en mémoire vive (heuristiques structurelles sur les URLs, détection de caractères homoglyphes, mots-clés d'urgence psychologique, comparaison avec la base locale embarquée/mise à jour).
* **`core/internal/session/` (Zéro réseau) :** Machine à états temporelle qui croise les événements récents (appel actif avec un numéro inconnu + ouverture d'une application bancaire ou réception d'un code OTP).
* **`core/internal/updater/` (Seul module autorisé à utiliser `net/http`) :** Télécharge périodiquement en arrière-plan (en Wi-Fi) des listes open-source statiques de domaines malveillants (ex: *OpenPhish*, *URLhaus*) et les stocke localement après vérification d'intégrité.

### B. Le Corps : `android/` (Kotlin / Jetpack Compose)
L'application Android reste volontairement fine et ne contient **aucune règle de détection** :
1. **`NotificationListenerService` :** Intercepte les notifications entrantes (SMS, messageries) avec le consentement explicite de l'utilisateur et transmet leur contenu en mémoire au moteur Go.
2. **`TelephonyCallback` & Surveillance de contexte :** Observe uniquement l'état de l'appel (en cours / raccroché, numéro présent dans les contacts ou non) et l'ouverture d'applications listées comme sensibles.
3. **Gestionnaire d'alertes :** Si le moteur Go retourne un verdict `CRITICAL`, l'application déclenche une alerte visuelle et haptique immédiate pour interrompre l'action en cours.

---

## 3. Garanties de sécurité et de confidentialité

| Risque potentiel | Mesure architecturale mise en place |
| :--- | :--- |
| **Fuite des SMS ou liens reçus** | Les packages `internal/analyzer` et `internal/session` n'importent **aucun package réseau** (`net`, `net/http`). Aucun lien reçu par l'utilisateur n'est jamais interrogé en ligne en temps réel (ce qui évite également de déclencher des tokens de pistage contenus dans les URLs de phishing). |
| **Traçage lors des mises à jour** | `internal/updater` effectue uniquement des requêtes `GET` anonymes vers des dépôts statiques publics, sans identifiant unique d'appareil ni télémétrie. |
| **Stockage persistant sensible** | Les SMS et notifications analysés sont traités **uniquement en RAM** et immédiatement oubliés après le calcul du verdict. Seules les listes publiques de domaines malveillants sont persistées sur disque. |
| **Boîte noire opaque** | L'analyse repose sur des règles déterministes et explicables, garantissant une consommation batterie négligeable (< 1 %) et un audit simple du code source. |

---

## 4. Pipeline de développement et tests

1. **Développement rapide sur PC (`core/`) :** Toutes les règles de détection sont développées et validées via des tests unitaires Go standards (`go test -v ./...`) et un simulateur CLI (`core/cmd/cli`).
2. **Compilation croisée :** Exécution de `gomobile bind -target=android -androidapi 26 ./core` pour produire la bibliothèque native (`justaguard.aar`).
3. **Intégration UI (`android/`) :** Assemblage de l'interface Jetpack Compose et tests sur émulateur Android / appareil physique.
