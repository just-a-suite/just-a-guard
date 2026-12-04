package org.justasuite.guard

import android.app.Notification
import android.service.notification.NotificationListenerService
import android.service.notification.StatusBarNotification

class GuardNotificationListener : NotificationListenerService() {

    override fun onListenerConnected() {
        super.onListenerConnected()
        // Préchauffe le moteur Go en mémoire dès que le service démarre
        GuardManager.getInstance(this)
        AlertHelper.createNotificationChannel(this)
    }

    override fun onNotificationPosted(sbn: StatusBarNotification?) {
        val notification = sbn?.notification ?: return

        // 1. Ne jamais s'auto-analyser (évite toute boucle infinie)
        if (sbn.packageName == packageName) return

        // 2. Ignorer les notifications persistantes en cours (lecteur musique, téléchargement, etc.)
        if ((notification.flags and Notification.FLAG_ONGOING_EVENT) != 0) return

        val extras = notification.extras ?: return
        val sender = extras.getCharSequence(Notification.EXTRA_TITLE)?.toString()?.trim().orEmpty()
        val bigText = extras.getCharSequence(Notification.EXTRA_BIG_TEXT)?.toString()?.trim().orEmpty()
        val text = extras.getCharSequence(Notification.EXTRA_TEXT)?.toString()?.trim().orEmpty()

        // Privilégier EXTRA_BIG_TEXT car les SMS longs y figurent en entier (sans troncature "...")
        val body = bigText.ifEmpty { text }
        if (body.isBlank()) return

        // 3. Analyse 100 % hors-ligne en RAM via le moteur Go
        val verdict = GuardManager.analyzeMessage(this, sender.ifEmpty { sbn.packageName }, body)

        // 4. Déclenchement d'une alerte immédiate si menace détectée
        val label = sender.ifEmpty { "Message suspect" }
        AlertHelper.showThreatAlertIfNeeded(this, label, verdict)
    }
}
