# 🛡️ just-a-guard

**Juste un garde-fou local, silencieux et open-source pour protéger tout un chacun contre les arnaques numériques du quotidien.**

`just-a-guard` est un bouclier de sécurité personnel fonctionnant **100 % hors-ligne sur votre téléphone**. Il analyse localement les messages suspects (SMS, notifications) et détecte les situations de manipulation psychologique en direct (comme l'arnaque au faux conseiller bancaire pendant un appel), **sans jamais envoyer la moindre donnée sur Internet**.

---

## 🎯 Pourquoi ce projet existe ?

Les arnaques modernes ne reposent plus sur des fautes d'orthographe grossières, mais sur **l'urgence psychologique** et **l'ingénierie sociale** :
* Un SMS imitant parfaitement un organisme officiel (*Ameli, Impôts, Chronopost, Crit'Air...*) avec un lien piège.
* Un faux conseiller bancaire ou un faux policier au téléphone qui vous maintient en ligne sous pression pendant que vous ouvrez votre application bancaire ou dictez un code SMS (3D-Secure / OTP).

Les solutions classiques sont souvent payantes, complexes, ou collectent vos données personnelles dans le cloud. **`just-a-guard` fait l'inverse : il reste simple, gratuit, auditable et strictement local.**

---

## ✨ Ce que fait `just-a-guard`

1. **Analyse locale des SMS & Notifications (Anti-Phishing) :**
   * Détection des liens trompeurs (homoglyphes, domaines sosies, extensions suspectes).
   * Repérage des schémas d'urgence artificielle et de manipulation émotionnelle.
   * Explication simple en français clair (*pourquoi* le message est risqué, sans jargon technique).

2. **Garde-fou contextuel pendant les appels (Anti-Ingénierie Sociale) :**
   * Détecte la combinaison critique : **Appel en cours (numéro inconnu) + Ouverture d'une application sensible (banque, crypto) ou réception d'un code de sécurité**.
   * Déclenche une alerte visuelle immédiate pour briser l'effet de sidération et vous laisser reprendre votre souffle avant de valider quoi que ce soit.

---

## 🔒 Engagement Vie Privée (Zero-Cloud)

* **Zéro serveur distant :** Aucune base de données externe, aucune télémétrie, aucun SDK publicitaire.
* **Zéro permission Internet dans le moteur :** Le cœur d'analyse en Go n'effectue aucune requête réseau. Vos SMS et votre historique d'appels ne quittent jamais la mémoire vive de votre téléphone.
* **100 % Open-Source :** Tout le code source est librement auditable sur ce dépôt.

---

## 🏗️ Structure du projet

```text
just-a-guard/
├── core/           # Moteur d'analyse 100 % Go (indépendant de l'OS)
├── android/        # Application Android native (Kotlin + Jetpack Compose) liée au cœur Go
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
Créé par [@ysamu-dev](https://github.com).
