package org.justasuite.guard

import android.Manifest
import android.app.NotificationChannel
import android.app.NotificationManager
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.core.content.ContextCompat
import core.Core
import core.Verdict
import java.util.concurrent.atomic.AtomicInteger

object AlertHelper {

    const val EXTRA_OPEN_TAB = "extra_open_tab"
    const val EXTRA_ALERT_ID = "extra_alert_id"

    private const val CHANNEL_CRITICAL_ID = "just_a_guard_critical"
    private const val CHANNEL_WARNING_ID = "just_a_guard_warning"
    private const val GROUP_ALERTS = "org.justasuite.guard.ALERTS"
    private val idCounter = AtomicInteger(1000)

    private var lastAlertSignature: String = ""
    private var lastAlertTimestamp: Long = 0L

    fun createNotificationChannel(context: Context) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.O) {
            val manager = context.getSystemService(Context.NOTIFICATION_SERVICE) as NotificationManager

            val criticalChannel = NotificationChannel(
                CHANNEL_CRITICAL_ID,
                "Alertes de danger élevé",
                NotificationManager.IMPORTANCE_HIGH
            ).apply {
                description = "Alerte immédiate en cas de phishing avéré ou d'arnaque en direct."
                enableVibration(true)
                vibrationPattern = longArrayOf(0, 400, 200, 400)
            }

            val warningChannel = NotificationChannel(
                CHANNEL_WARNING_ID,
                "Avertissements de prudence",
                NotificationManager.IMPORTANCE_HIGH
            ).apply {
                description = "Signalement de liens raccourcis ou de messages suspects."
                enableVibration(true)
            }

            manager.createNotificationChannel(criticalChannel)
            manager.createNotificationChannel(warningChannel)
        }
    }

    @Synchronized
    fun showThreatAlertIfNeeded(context: Context, sourceTitle: String, verdict: Verdict) {
        if (verdict.level <= Core.LevelSafe) return

        // Anti-doublon (évite la double notification entre SmsReceiver et NotificationListener)
        val signature = "${verdict.level}|${verdict.reasonsJoined}"
        val now = System.currentTimeMillis()
        if (signature == lastAlertSignature && (now - lastAlertTimestamp) < 5000L) {
            GuardLogger.d("Alert", "Alerte doublon ignorée (< 5s)")
            return
        }
        lastAlertSignature = signature
        lastAlertTimestamp = now

        // Enregistre systématiquement dans les 5 dernières alertes (même si la notif système est masquée)
        val record = GuardManager.recordThreatAlert(context, sourceTitle, verdict)

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            val granted = ContextCompat.checkSelfPermission(
                context,
                Manifest.permission.POST_NOTIFICATIONS
            ) == PackageManager.PERMISSION_GRANTED
            if (!granted) {
                GuardLogger.w("Alert", "Notification bloquée : permission POST_NOTIFICATIONS manquante")
                return
            }
        }

        createNotificationChannel(context)

        val isCritical = verdict.level >= Core.LevelCritical
        val channelId = if (isCritical) CHANNEL_CRITICAL_ID else CHANNEL_WARNING_ID
        val title = if (isCritical) {
            "🚨 DANGER ÉLEVÉ — $sourceTitle"
        } else {
            "⚠️ PRUDENCE — $sourceTitle"
        }

        val notificationId = idCounter.incrementAndGet()

        val intent = Intent(context, MainActivity::class.java).apply {
            flags = Intent.FLAG_ACTIVITY_NEW_TASK or Intent.FLAG_ACTIVITY_SINGLE_TOP or Intent.FLAG_ACTIVITY_CLEAR_TOP
            putExtra(EXTRA_OPEN_TAB, AppTab.ALERTS.name)
            putExtra(EXTRA_ALERT_ID, record.id)
        }
        val pendingIntent = PendingIntent.getActivity(
            context,
            notificationId,
            intent,
            PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT
        )

        val notification = NotificationCompat.Builder(context, channelId)
            .setSmallIcon(android.R.drawable.ic_dialog_alert)
            .setContentTitle(title)
            .setContentText(verdict.reasonsJoined)
            .setStyle(NotificationCompat.BigTextStyle().bigText(verdict.reasonsJoined))
            .setPriority(if (isCritical) NotificationCompat.PRIORITY_MAX else NotificationCompat.PRIORITY_HIGH)
            .setCategory(if (isCritical) NotificationCompat.CATEGORY_ALARM else NotificationCompat.CATEGORY_RECOMMENDATION)
            .setDefaults(NotificationCompat.DEFAULT_ALL)
            .setOnlyAlertOnce(false)
            .setGroup(GROUP_ALERTS)
            .setAutoCancel(true)
            .setContentIntent(pendingIntent)
            .build()

        GuardLogger.i("Alert", "Affichage notification ID=$notificationId | alertId=${record.id} | titre='$title'")
        NotificationManagerCompat.from(context).notify(notificationId, notification)
    }
}