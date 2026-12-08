package org.justasuite.guard

import android.content.Context
import android.content.SharedPreferences
import core.Core
import core.Guard
import core.Verdict
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import org.json.JSONArray
import org.json.JSONObject
import java.util.concurrent.atomic.AtomicLong

object GuardManager {

    private const val PREFS_NAME = "just_a_guard_state"
    private const val KEY_TOTAL = "stat_total"
    private const val KEY_SAFE = "stat_safe"
    private const val KEY_WARNING = "stat_warning"
    private const val KEY_CRITICAL = "stat_critical"
    private const val KEY_ALERTS_JSON = "recent_alerts_json"
    private const val KEY_LAST_SYNC = "last_sync_ms"
    private const val KEY_CHANNEL = "rules_channel"
    private const val MAX_RECENT_ALERTS = 5

    @Volatile
    private var instance: Guard? = null

    @Volatile
    private var initializedState = false

    private val alertIdGen = AtomicLong(System.currentTimeMillis())

    private val _stats = MutableStateFlow(ThreatStats())
    val stats: StateFlow<ThreatStats> = _stats.asStateFlow()

    private val _recentAlerts = MutableStateFlow<List<AlertRecord>>(emptyList())
    val recentAlerts: StateFlow<List<AlertRecord>> = _recentAlerts.asStateFlow()

    private val _lastSyncMs = MutableStateFlow(0L)
    val lastSyncMs: StateFlow<Long> = _lastSyncMs.asStateFlow()

    private val _rulesChannel = MutableStateFlow("main")
    val rulesChannel: StateFlow<String> = _rulesChannel.asStateFlow()

    fun getInstance(context: Context): Guard {
        val appContext = context.applicationContext
        ensureStateLoaded(appContext)
        return instance ?: synchronized(this) {
            instance ?: run {
                val storagePath = appContext.filesDir.absolutePath
                Core.newGuard(storagePath).also { g ->
                    g.setRulesChannel(_rulesChannel.value)
                    instance = g
                }
            }
        }
    }

    private fun ensureStateLoaded(context: Context) {
        if (initializedState) return
        synchronized(this) {
            if (initializedState) return
            val prefs = prefs(context)
            _stats.value = ThreatStats(
                totalAnalyzed = prefs.getInt(KEY_TOTAL, 0),
                safeCount = prefs.getInt(KEY_SAFE, 0),
                warningCount = prefs.getInt(KEY_WARNING, 0),
                criticalCount = prefs.getInt(KEY_CRITICAL, 0)
            )
            _lastSyncMs.value = prefs.getLong(KEY_LAST_SYNC, 0L)
            _rulesChannel.value = prefs.getString(KEY_CHANNEL, "main") ?: "main"
            _recentAlerts.value = loadAlertsFromPrefs(prefs)
            initializedState = true
        }
    }

    fun analyzeMessage(context: Context, sender: String, body: String): Verdict {
        val verdict = getInstance(context).analyzeIncomingMessage(sender, body)
        recordAnalysisStats(context.applicationContext, verdict.level)
        return verdict
    }

    fun updateCallState(context: Context, inCall: Boolean, isUnknownContact: Boolean): Verdict {
        val verdict = getInstance(context).updateCallState(inCall, isUnknownContact)
        if (verdict.level > Core.LevelSafe) {
            recordAnalysisStats(context.applicationContext, verdict.level)
        }
        return verdict
    }

    fun notifyAppOpened(context: Context, packageName: String): Verdict {
        val verdict = getInstance(context).notifySensitiveContext(packageName)
        if (verdict.level > Core.LevelSafe) {
            recordAnalysisStats(context.applicationContext, verdict.level)
        }
        return verdict
    }

    fun syncDefinitions(context: Context, timeoutSeconds: Int = 15): String {
        val appContext = context.applicationContext
        val version = getInstance(appContext).syncDefinitions(timeoutSeconds.toLong())
        val now = System.currentTimeMillis()
        _lastSyncMs.value = now
        prefs(appContext).edit().putLong(KEY_LAST_SYNC, now).apply()
        return version
    }

    fun setRulesChannel(context: Context, channel: String) {
        val normalized = if (channel == "dev") "dev" else "main"
        val appContext = context.applicationContext
        _rulesChannel.value = normalized
        prefs(appContext).edit().putString(KEY_CHANNEL, normalized).apply()
        getInstance(appContext).setRulesChannel(normalized)
    }

    fun saveUserRules(context: Context, jsonContent: String) {
        getInstance(context).saveUserRules(jsonContent)
    }

    fun resetUserRules(context: Context) {
        getInstance(context).resetUserRules()
    }

    /**
     * Enregistre une alerte dans la liste circulaire des 5 dernières alertes (persistée localement)
     * et retourne l'objet créé (avec son ID) pour le lier à la notification Android.
     */
    fun recordThreatAlert(context: Context, sourceTitle: String, verdict: Verdict): AlertRecord {
        val appContext = context.applicationContext
        ensureStateLoaded(appContext)

        val reasonsList = verdict.reasonsJoined
            .split("\n")
            .map { it.trim() }
            .filter { it.isNotEmpty() }

        val record = AlertRecord(
            id = alertIdGen.incrementAndGet(),
            timestampMs = System.currentTimeMillis(),
            level = verdict.level.toInt(),
            sourceTitle = sourceTitle,
            reasons = reasonsList,
            isRead = false
        )

        val updated = (listOf(record) + _recentAlerts.value).take(MAX_RECENT_ALERTS)
        _recentAlerts.value = updated
        saveAlertsToPrefs(prefs(appContext), updated)
        return record
    }

    fun markAlertAsRead(context: Context, alertId: Long) {
        val appContext = context.applicationContext
        val updated = _recentAlerts.value.map {
            if (it.id == alertId) it.copy(isRead = true) else it
        }
        _recentAlerts.value = updated
        saveAlertsToPrefs(prefs(appContext), updated)
    }

    fun markAllAlertsAsRead(context: Context) {
        val appContext = context.applicationContext
        val updated = _recentAlerts.value.map { it.copy(isRead = true) }
        _recentAlerts.value = updated
        saveAlertsToPrefs(prefs(appContext), updated)
    }

    fun deleteAlert(context: Context, alertId: Long) {
        val appContext = context.applicationContext
        val updated = _recentAlerts.value.filterNot { it.id == alertId }
        _recentAlerts.value = updated
        saveAlertsToPrefs(prefs(appContext), updated)
    }

    fun clearAllAlerts(context: Context) {
        val appContext = context.applicationContext
        _recentAlerts.value = emptyList()
        saveAlertsToPrefs(prefs(appContext), emptyList())
    }

    fun resetStats(context: Context) {
        val appContext = context.applicationContext
        val empty = ThreatStats()
        _stats.value = empty
        prefs(appContext).edit()
            .putInt(KEY_TOTAL, 0)
            .putInt(KEY_SAFE, 0)
            .putInt(KEY_WARNING, 0)
            .putInt(KEY_CRITICAL, 0)
            .apply()
    }

    private fun recordAnalysisStats(context: Context, level: Long) {
        ensureStateLoaded(context)
        val current = _stats.value
        val next = when {
            level >= Core.LevelCritical -> current.copy(
                totalAnalyzed = current.totalAnalyzed + 1,
                criticalCount = current.criticalCount + 1
            )
            level == Core.LevelWarning -> current.copy(
                totalAnalyzed = current.totalAnalyzed + 1,
                warningCount = current.warningCount + 1
            )
            else -> current.copy(
                totalAnalyzed = current.totalAnalyzed + 1,
                safeCount = current.safeCount + 1
            )
        }
        _stats.value = next
        prefs(context).edit()
            .putInt(KEY_TOTAL, next.totalAnalyzed)
            .putInt(KEY_SAFE, next.safeCount)
            .putInt(KEY_WARNING, next.warningCount)
            .putInt(KEY_CRITICAL, next.criticalCount)
            .apply()
    }

    private fun prefs(context: Context): SharedPreferences =
        context.getSharedPreferences(PREFS_NAME, Context.MODE_PRIVATE)

    private fun saveAlertsToPrefs(prefs: SharedPreferences, alerts: List<AlertRecord>) {
        val arr = JSONArray()
        for (a in alerts) {
            val reasonsArr = JSONArray()
            a.reasons.forEach { reasonsArr.put(it) }
            val obj = JSONObject().apply {
                put("id", a.id)
                put("timestampMs", a.timestampMs)
                put("level", a.level)
                put("sourceTitle", a.sourceTitle)
                put("reasons", reasonsArr)
                put("isRead", a.isRead)
            }
            arr.put(obj)
        }
        prefs.edit().putString(KEY_ALERTS_JSON, arr.toString()).apply()
    }

    private fun loadAlertsFromPrefs(prefs: SharedPreferences): List<AlertRecord> {
        val raw = prefs.getString(KEY_ALERTS_JSON, null) ?: return emptyList()
        return runCatching {
            val arr = JSONArray(raw)
            buildList {
                for (i in 0 until arr.length()) {
                    val obj = arr.getJSONObject(i)
                    val reasonsArr = obj.optJSONArray("reasons") ?: JSONArray()
                    val reasons = buildList {
                        for (j in 0 until reasonsArr.length()) {
                            add(reasonsArr.getString(j))
                        }
                    }
                    add(
                        AlertRecord(
                            id = obj.getLong("id"),
                            timestampMs = obj.getLong("timestampMs"),
                            level = obj.getInt("level"),
                            sourceTitle = obj.getString("sourceTitle"),
                            reasons = reasons,
                            isRead = obj.optBoolean("isRead", false)
                        )
                    )
                }
            }
        }.getOrDefault(emptyList())
    }
}