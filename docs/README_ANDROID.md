# 📱 Client Android — `just-a-guard`

Application native Android écrite en **Kotlin** et **Jetpack Compose**, embarquant le moteur d'analyse Go (`justaguard.aar`) compilé via `gomobile`.

* **SDK Minimum :** API 26 (Android 8.0 Oreo)
* **SDK Cible :** API 35 (Android 15)

---

## 🧩 Structure des composants Kotlin (`org.justasuite.guard`)

| Fichier | Rôle |
| :--- | :--- |
| **`MainActivity.kt`** | Interface Jetpack Compose (état des protections, demande de permissions, mise à jour des règles, bac à sable de test hors-ligne). |
| **`GuardManager.kt`** | Singleton thread-safe faisant le pont entre Android et le moteur Go (`Core.newGuard`). |
| **`SmsReceiver.kt`** | `BroadcastReceiver` (`SMS_RECEIVED`) analysant les SMS bruts avant le masquage des notifications sensibles d'Android 15. |
| **`GuardNotificationListener.kt`** | `NotificationListenerService` analysant en arrière-plan les notifications des messageries tierces (WhatsApp, Telegram, etc.). |
| **`CallStateTracker.kt`** | Écoute l'état des appels (`TelephonyCallback` sur API 31+, `PhoneStateListener` sur API 26–30) pour démarrer la vigilance bancaire lors d'un appel actif (`OFFHOOK`). |
| **`BankAppMonitor.kt`** | Surveille l'application au premier plan via `UsageStatsManager` pendant la fenêtre d'appel / post-appel (12 min max, zéro consommation au repos). |
| **`AlertHelper.kt`** | Gère les canaux de notification haute priorité (`just_a_guard_critical` et `just_a_guard_warning`) et l'affichage des alertes. |
| **`BootReceiver.kt`** | Relie automatiquement `GuardNotificationListener` après un redémarrage du téléphone (`BOOT_COMPLETED`) ou une mise à jour (`MY_PACKAGE_REPLACED`). |
| **`GuardLogger.kt`** | Logger centralisé (préfixe `JAG_`) activé uniquement en mode `debug` (`BuildConfig.DEBUG`) et coupé en `release`. |

---

## 🛠️ Guide de développement et de test sur émulateur

### 1. Débloquer les paramètres restreints (Android 13 / 14 / 15)
Lorsqu'une application est installée directement depuis Android Studio (hors Google Play), Android restreint certaines autorisations sensibles par défaut :
1. Ouvrir **Paramètres -> Applications -> Voir toutes les applications -> just-a-guard**.
2. Cliquer sur le menu **`⋮`** en haut à droite -> **Autoriser les paramètres restreints**.
3. Accorder ensuite les autorisations depuis les cartes de l'écran principal de `just-a-guard` :
   * **Notifications** (`POST_NOTIFICATIONS`)
   * **Lecture directe des SMS** (`RECEIVE_SMS`)
   * **Accès aux notifications** (`NotificationListenerService`)
   * **État des appels** (`READ_PHONE_STATE`)
   * **Accès aux données d'utilisation** (`PACKAGE_USAGE_STATS`)

### 2. Tester la détection de SMS frauduleux
1. Revenir sur l'écran d'accueil de l'émulateur.
2. Ouvrir les contrôles étendus (**`...`** dans la barre latérale de l'émulateur) -> onglet **Phone**.
3. Envoyer un SMS contenant un lien suspect (ex. `Renouvelez votre carte vitale : https://ameli-carte-vitale.fr`).

### 3. Tester la protection "Faux Conseiller Bancaire"
1. Depuis les contrôles étendus (**`...`** -> **Phone**), simuler un appel entrant (**Call Device**) et décrocher (**Answer**).
2. Ouvrir une application figurant dans `session.sensitive_packages` de `core/rules/default_rules.json` (ex. BoursoBank, BNP, Revolut...).
3. L'alerte **🚨 DANGER ÉLEVÉ — Alerte Faux Conseiller Bancaire** s'affiche dans les 2 secondes.

### 4. Filtrer les logs de diagnostic dans Logcat
Dans Android Studio -> onglet **Logcat**, utiliser le filtre :
```text
tag:JAG_
```
Les composants journalisent sous `JAG_Main`, `JAG_SMS`, `JAG_Notif`, `JAG_Call`, `JAG_Bank` et `JAG_Alert`.
