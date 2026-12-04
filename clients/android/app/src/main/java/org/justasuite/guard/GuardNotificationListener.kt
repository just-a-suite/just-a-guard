package org.justasuite.guard

import android.app.Notification
import android.os.Build
import android.os.Bundle
import android.service.notification.NotificationListenerService
import android.service.notification.StatusBarNotification
import android.util.Log
import androidx.core.os.BundleCompat

class GuardNotificationListener : NotificationListenerService() {

    override fun onListenerConnected() {
        super.onListenerConnected()
        Log.i(TAG, "Service connecté et actif")
        GuardManager.getInstance(this)
        AlertHelper.createNotificationChannel(this)
    }

    override fun onNotificationPosted(sbn: StatusBarNotification?) {
        val notification = sbn?.notification ?: return
        Log.d(TAG, "Notif reçue de : ${sbn.packageName}")

        // 1. Ne jamais s'auto-analyser (évite toute boucle infinie)
        if (sbn.packageName == packageName) return

        // 2. Ignorer les notifications persistantes en cours (lecteur musique, téléchargement, etc.)
        if ((notification.flags and Notification.FLAG_ONGOING_EVENT) != 0) return

        val extras = notification.extras ?: return
        val sender = extras.getCharSequence(Notification.EXTRA_TITLE)?.toString()?.trim().orEmpty()
        val bigText = extras.getCharSequence(Notification.EXTRA_BIG_TEXT)?.toString()?.trim().orEmpty()
        val text = extras.getCharSequence(Notification.EXTRA_TEXT)?.toString()?.trim().orEmpty()

        // 3. Fallback moderne sans deprecation pour les conversations groupées (MessagingStyle / Google Messages)
        val messagesText = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.N) {
            BundleCompat.getParcelableArray(extras, Notification.EXTRA_MESSAGES, Bundle::class.java)
                ?.mapNotNull { (it as? Bundle)?.getCharSequence("text")?.toString() }
                ?.joinToString("\n")
                .orEmpty()
        } else {
            ""
        }

        val body = bigText.ifEmpty { text }.ifEmpty { messagesText }
        Log.d(TAG, "Sender='$sender' | Body='$body'")
        if (body.isBlank()) return

        // 4. Analyse 100 % hors-ligne en RAM via le moteur Go
        val verdict = GuardManager.analyzeMessage(this, sender.ifEmpty { sbn.packageName }, body)
        Log.d(TAG, "Verdict level=${verdict.level} | reasons=${verdict.reasonsJoined}")

        // 5. Déclenchement d'une alerte immédiate si menace détectée
        val label = sender.ifEmpty { "Message suspect" }
        AlertHelper.showThreatAlertIfNeeded(this, label, verdict)
    }

    companion object {
        private const val TAG = "GuardListener"
    }
}
