package org.justasuite.guard

import android.app.usage.UsageEvents
import android.app.usage.UsageStatsManager
import android.content.Context
import kotlinx.coroutines.*

object BankAppMonitor {

    private var monitorJob: Job? = null
    private val scope = CoroutineScope(Dispatchers.Default + SupervisorJob())
    private var lastAlertedPackage: String? = null
    private var lastObservedPackage: String? = null

    /**
     * Surveille l'application au premier plan pendant 12 minutes max après un appel inconnu.
     * Zéro consommation batterie le reste du temps.
     */
    fun startMonitoring(context: Context) {
        if (!hasUsageStatsPermission(context)) {
            GuardLogger.w("Bank", "Surveillance annulée : permission PACKAGE_USAGE_STATS manquante")
            return
        }
        if (monitorJob?.isActive == true) {
            GuardLogger.d("Bank", "Surveillance déjà active")
            return
        }

        val appContext = context.applicationContext
        lastAlertedPackage = null
        lastObservedPackage = null

        monitorJob = scope.launch {
            GuardLogger.i("Bank", "Surveillance des applications au premier plan démarrée (12 min)")
            val endTime = System.currentTimeMillis() + 12 * 60 * 1000L
            while (isActive && System.currentTimeMillis() < endTime) {
                val foregroundPkg = getForegroundPackageName(appContext)
                if (!foregroundPkg.isNullOrBlank() && foregroundPkg != appContext.packageName) {
                    val verdict = GuardManager.notifyAppOpened(appContext, foregroundPkg)

                    // Ne loggue que lors d'un changement d'application pour garder Logcat lisible
                    if (foregroundPkg != lastObservedPackage) {
                        lastObservedPackage = foregroundPkg
                        GuardLogger.d("Bank", "App premier plan : $foregroundPkg -> level=${verdict.level}")
                    }

                    if (verdict.isThreat && foregroundPkg != lastAlertedPackage) {
                        lastAlertedPackage = foregroundPkg
                        GuardLogger.i("Bank", "Menace détectée sur $foregroundPkg -> déclenchement alerte")
                        AlertHelper.showThreatAlertIfNeeded(
                            appContext,
                            "Alerte Faux Conseiller Bancaire",
                            verdict
                        )
                    }
                }
                delay(2000L)
            }
            GuardLogger.i("Bank", "Fenêtre de surveillance terminée")
        }
    }

    fun resetAlertState() {
        lastAlertedPackage = null
        lastObservedPackage = null
    }

    private fun getForegroundPackageName(context: Context): String? {
        val usm = context.getSystemService(Context.USAGE_STATS_SERVICE) as? UsageStatsManager ?: return null
        val now = System.currentTimeMillis()
        val events = usm.queryEvents(now - 120_000L, now) ?: return null
        val event = UsageEvents.Event()
        var lastPackage: String? = null

        while (events.hasNextEvent()) {
            events.getNextEvent(event)
            if (event.eventType == UsageEvents.Event.ACTIVITY_RESUMED) {
                lastPackage = event.packageName
            }
        }
        return lastPackage
    }

    fun hasUsageStatsPermission(context: Context): Boolean {
        val usm = context.getSystemService(Context.USAGE_STATS_SERVICE) as? UsageStatsManager ?: return false
        val now = System.currentTimeMillis()
        val stats = usm.queryUsageStats(
            UsageStatsManager.INTERVAL_DAILY,
            now - 1000L * 60 * 60 * 24,
            now
        )
        return !stats.isNullOrEmpty()
    }
}
