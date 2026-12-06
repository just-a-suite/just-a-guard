package org.justasuite.guard

import android.app.Notification
import android.os.Build
import android.os.Bundle
import android.service.notification.NotificationListenerService
import android.service.notification.StatusBarNotification
import androidx.core.os.BundleCompat

class GuardNotificationListener : NotificationListenerService() {

    override fun onListenerConnected() {
        super.onListenerConnected()
        GuardLogger.i("Notif", "Service d'écoute connecté")
        GuardManager.getInstance(this)
        AlertHelper.createNotificationChannel(this)
        CallStateTracker.register(this)
    }

    override fun onListenerDisconnected() {
        super.onListenerDisconnected()
        GuardLogger.w("Notif", "Service d'écoute déconnecté par le système")
    }

    override fun onNotificationPosted(sbn: StatusBarNotification?) {
        val notification = sbn?.notification ?: return

        // 1. Ne jamais s'auto-analyser (évite toute boucle infinie)
        if (sbn.packageName == packageName) return

        // 2. Ignorer les notifications persistantes en cours
        if ((notification.flags and Notification.FLAG_ONGOING_EVENT) != 0) return

        val extras = notification.extras ?: return
        val sender = extras.getCharSequence(Notification.EXTRA_TITLE)?.toString()?.trim().orEmpty()
        val bigText = extras.getCharSequence(Notification.EXTRA_BIG_TEXT)?.toString()?.trim().orEmpty()
        val text = extras.getCharSequence(Notification.EXTRA_TEXT)?.toString()?.trim().orEmpty()

        val messagesText = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
            BundleCompat.getParcelableArray(extras, Notification.EXTRA_MESSAGES, Bundle::class.java)
                ?.mapNotNull { (it as? Bundle)?.getCharSequence("text")?.toString() }
                ?.joinToString("\n")
                .orEmpty()
        } else {
            ""
        }

        val body = bigText.ifEmpty { text }.ifEmpty { messagesText }
        if (body.isBlank()) {
            GuardLogger.d("Notif", "Notification ignorée (texte vide) depuis ${sbn.packageName}")
            return
        }

        val verdict = GuardManager.analyzeMessage(this, sender.ifEmpty { sbn.packageName }, body)
        GuardLogger.d(
            "Notif",
            "Verdict pour ${sbn.packageName} -> level=${verdict.level}, reasons='${verdict.reasonsJoined}'"
        )

        val label = sender.ifEmpty { "Message suspect" }
        AlertHelper.showThreatAlertIfNeeded(this, label, verdict)
    }
}
