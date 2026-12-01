# 🛡️ just-a-guard

**Juste un garde-fou local, silencieux et open-source pour protéger tout un chacun contre les arnaques numériques du quotidien.**

`just-a-guard` est un bouclier de sécurité personnel fonctionnant **100 % hors-ligne lors de l'analyse**. Il inspecte localement les messages suspects (SMS, notifications) et détecte les situations de manipulation psychologique en direct (comme l'arnaque au faux conseiller bancaire pendant un appel), **sans jamais envoyer vos messages ou vos liens sur Internet**.

---

## 🎯 Pourquoi ce projet existe ?

Les arnaques modernes ne reposent plus sur des fautes d'orthographe grossières, mais sur **l'urgence psychologique** et **l'ingénierie sociale** :
* Un SMS imitant parfaitement un organisme officiel (*Ameli, Impôts, Chronopost, Crit'Air...*) avec un lien piège.
* Un faux conseiller bancaire ou un faux policier au téléphone qui vous maintient en ligne sous pression pendant que vous ouvrez votre application bancaire ou dictez un code SMS (3D-Secure / OTP).

Les solutions classiques sont souvent payantes, complexes, ou interrogent des serveurs cloud à chaque message reçu. **`just-a-guard` fait l'inverse : il reste simple, gratuit, auditable et protège votre vie privée par conception.**

---

## ✨ Ce que fait `just-a-guard`

1. **Analyse locale temps réel des SMS & Notifications (Anti-Phishing) :**
   * Détection structurelle des liens trompeurs (homoglyphes, domaines sosies, raccourcisseurs d'URL, extensions à risque).
   * Comparaison instantanée avec une base locale de domaines officiels et de menaces connues.
   * Repérage des schémas d'urgence artificielle et explication simple en français clair (*pourquoi* le message est risqué).

2. **Garde-fou contextuel pendant les appels (Anti-Ingénierie Sociale) :**
   * Détecte la combinaison critique : **Appel en cours (numéro inconnu) + Ouverture d'une application sensible (banque, crypto) ou réception d'un code de sécurité**.
   * Déclenche une alerte visuelle immédiate pour briser l'effet de sidération et vous laisser reprendre votre souffle avant de valider quoi que ce soit.

---

## 🔒 Engagement Vie Privée (Analyse Hors-Ligne & Cloisonnement)

* **Zéro fuite lors de l'analyse :** Lorsqu'un SMS ou une notification arrive, **aucune requête réseau n'est émise**. Le moteur d'analyse (`analyzer`) n'importe aucune bibliothèque réseau : vos messages et vos liens ne quittent jamais la mémoire vive de votre téléphone.
* **Mises à jour anonymes des définitions :** Un module cloisonné (`updater`) télécharge périodiquement en arrière-plan (et uniquement si vous l'autorisez) les listes publiques de nouveaux domaines malveillants (type *OpenPhish* / *URLhaus*), exactement comme un antivirus met à jour sa base de signatures sans jamais révéler ce qu'il analyse chez vous.
* **Zéro compte, zéro télémétrie, zéro publicité :** Tout le code source est librement auditable sur ce dépôt.

---

## 🏗️ Structure du projet

```text
just-a-guard/
├── core/                        # Moteur d'analyse 100 % Go (indépendant de l'OS)
│   ├── guard.go                 # Façade publique exposée vers Android (gomobile)
│   ├── cmd/cli/                 # Outil en ligne de commande pour tests sur PC
│   └── internal/
│       ├── analyzer/            # Analyse temps réel 100 % hors-ligne (zéro réseau)
│       ├── session/             # Machine à états (Appel en cours + Action sensible)
│       └── updater/             # Téléchargement cloisonné des listes de menaces publiques
├── android/                     # Application Android native (Kotlin + Jetpack Compose)
└── docs/
    └── ARCHITECTURE.md
```

Pour comprendre le fonctionnement interne et les choix techniques, consultez [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md).

---

## 🚀 Démarrer en local (Développeurs)

### Prérequis
* **Go 1.22+**
* **Android Studio / SDK + `gomobile`** (uniquement pour compiler l'APK Android)

### Tester le moteur Go sur PC (Windows / Linux / macOS)
```bash
cd core
go test ./...
go run ./cmd/cli
```

---

## ⚠️ Avertissement

`just-a-guard` est un outil d'assistance et de prévention conçu pour réduire les risques d'erreur humaine. Il ne remplace pas la vigilance personnelle ni les mécanismes de sécurité officiels de votre banque.

---

## 📄 Licence

Distribué sous licence **MIT** — libre d'utilisation, d'audit et d'amélioration.  
Créé par [@ysamu-dev](https://github.com) — membre de la famille **just-a-suite**.
