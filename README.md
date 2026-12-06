[![Just-a-Guard CI/CD](https://github.com/just-a-suite/just-a-guard/actions/workflows/ci-cd.yml/badge.svg)](https://github.com/just-a-suite/just-a-guard/actions/workflows/ci-cd.yml)

# 🛡️ just-a-guard

**Juste un garde-fou local, silencieux et open-source pour protéger tout un chacun contre les arnaques numériques du quotidien.**

`just-a-guard` est un bouclier de sécurité personnel fonctionnant **100 % hors-ligne lors de l'analyse**. Il inspecte localement les messages suspects (SMS, notifications, emails) et détecte les situations de manipulation psychologique en direct (comme l'arnaque au faux conseiller bancaire pendant un appel), **sans jamais envoyer vos messages ou vos liens sur Internet**.

---

## 🎯 Pourquoi ce projet existe ?

Les arnaques modernes ne reposent plus sur des fautes d'orthographe grossières, mais sur **l'urgence psychologique** et **l'ingénierie sociale** :
* Un message imitant parfaitement un organisme officiel (*Ameli, Impôts, Chronopost, Crit'Air...*) avec un lien piège.
* Un faux conseiller bancaire ou un faux support technique au téléphone qui vous maintient en ligne sous pression pendant que vous ouvrez votre espace bancaire ou dictez un code de sécurité (3D-Secure / OTP).

Les solutions classiques sont souvent payantes, complexes, ou interrogent des serveurs cloud à chaque événement. **`just-a-guard` fait l'inverse : il reste simple, gratuit, auditable et protège votre vie privée par conception.**

---

## ✨ Ce que fait `just-a-guard`

1. **Analyse locale temps réel des messages & liens (Anti-Phishing) :**
   * Extraction intelligente des liens (avec ou sans `http://` / `www.`) et détection structurelle des pièges (homoglyphes IDN/Punycode, redirections `@`, adresses IP brutes, domaines sosies, raccourcisseurs d'URL, extensions à risque).
   * Comparaison instantanée avec une base locale de domaines officiels et de menaces connues, protégée par une liste blanche de domaines racines partagés (`safe_root_domains`) pour éviter les faux positifs.
   * Détection des usurpations de marque citées dans le texte du message et explication simple en français clair (*pourquoi* le message est risqué).

2. **Garde-fou contextuel en direct (Anti-Ingénierie Sociale) :**
   * Détecte la combinaison critique : **Communication active (appel inconnu / visioconférence) + Accès à un contexte sensible (banque, crypto, code OTP)**.
   * Maintient une fenêtre de vigilance post-appel (*cooldown*) même si l'interlocuteur fait raccrocher brièvement avant l'ouverture de l'application bancaire.
   * Déclenche une alerte visuelle immédiate pour briser l'effet de sidération et vous laisser reprendre votre souffle avant de valider quoi que ce soit.

---

## 🔒 Engagement Vie Privée (Analyse Hors-Ligne & Cloisonnement)

* **Zéro fuite lors de l'analyse (vérifié par liste blanche AST) :** Lorsqu'un message ou un événement arrive, **aucune requête réseau ni aucun accès disque n'est émis**. Les packages `analyzer`, `session` et `rules` sont soumis à une liste blanche stricte d'imports vérifiée automatiquement par analyse statique AST dans nos tests unitaires (autorisant uniquement les packages de calcul pur en mémoire) : vos données ne quittent jamais la mémoire vive de votre appareil.
* **Mises à jour anonymes des définitions :** Un module cloisonné (`updater`) télécharge périodiquement en arrière-plan (et uniquement si vous l'autorisez) le fichier de définitions communautaires (`default_rules.json`) et les listes publiques de domaines malveillants (type *OpenPhish* et flux additionnels), puis recharge le moteur à chaud sans redémarrage.
* **Zéro compte, zéro télémétrie, zéro publicité :** Tout le code source est librement auditable sur ce dépôt.

---

## 🏗️ Structure du projet

Le dépôt est organisé en monorepo autour d'un moteur Go unique et portable, alimentant différents clients natifs :

```text
just-a-guard/
├── core/                         # Moteur d'analyse 100 % Go (agnostique de l'OS)
│   ├── go.mod                    # Module autonome : just-a-guard/core
│   ├── guard.go                  # Façade publique FFI exposée aux clients (gomobile / Go)
│   ├── types.go                  # Structures d'entrée/sortie plates (Verdict, ThreatLevel...)
│   ├── guard_test.go             # Tests de bout en bout + vérification AST liste blanche
│   ├── rules/                    # Définitions partagées (embarquées via //go:embed)
│   │   ├── default_rules.json    # Fichier maître des règles (marques, banques, mots-clés, safe roots)
│   │   ├── rules.go              # Parsing unifié, normalisation et fusion règles utilisateur
│   │   └── rules_test.go         # Validation de l'intégrité du JSON embarqué et des fusions
│   ├── cmd/
│   │   └── cli/                  # Outil en ligne de commande pour tests et audits sur PC
│   └── internal/
│       ├── analyzer/             # Analyse temps réel 100 % hors-ligne (zéro réseau, zéro disque)
│       ├── session/              # Machine à états contextuelle (communication + action sensible)
│       └── updater/              # Téléchargement cloisonné multi-feeds et cache disque atomique
├── clients/                      # Enveloppes natives spécifiques à chaque plateforme
│   ├── android/                  # Application Android native (Kotlin + Jetpack Compose)
│   └── desktop/                  # [À venir] Agent Desktop (Wails / Fyne — Windows / Linux / macOS)
├── scripts/                      # Automatisation des builds multi-cibles
│   ├── build-android.sh          # Génère l'archive native Android (.aar via gomobile)
│   └── build-cli.sh              # Compile la CLI multiplateforme
└── docs/
    └── ARCHITECTURE.md
```

Pour comprendre le fonctionnement interne et les choix techniques, consultez [ARCHITECTURE.md](docs/ARCHITECTURE.md).

---

## 🚀 Démarrer en local (Développeurs)

### Prérequis
* **Go 1.22+**
* **Android Studio / SDK + `gomobile`** (uniquement pour compiler le client Android)

### Tester le moteur Go sur PC (Windows / Linux / macOS)
```bash
cd core
go test -v ./...
go run ./cmd/cli
```

### Compiler les cibles via les scripts
```bash
# Compiler la CLI
./scripts/build-cli.sh

# Générer la bibliothèque native Android (.aar)
./scripts/build-android.sh
```

### Contribuer aux règles de détection
Vous souhaitez ajouter un organisme français fréquemment usurpé ou une application bancaire à protéger ? Modifiez simplement [`core/rules/default_rules.json`](core/rules/default_rules.json) et lancez `go test -v ./rules` pour valider automatiquement l'intégrité du fichier JSON avant d'ouvrir une Pull Request.

---

## ⚠️ Avertissement

`just-a-guard` est un outil d'assistance et de prévention conçu pour réduire les risques d'erreur humaine. Il ne remplace pas la vigilance personnelle ni les mécanismes de sécurité officiels de votre banque.

---

## 📄 Licence

Distribué sous licence **MIT** — libre d'utilisation, d'audit et d'amélioration.
Créé par [@ysamu-dev](https://github.com) — membre de la famille **just-a-suite**.

