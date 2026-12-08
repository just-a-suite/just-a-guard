package org.justasuite.guard.ui

import android.Manifest
import android.app.Application
import android.content.ComponentName
import android.content.Context
import android.content.pm.PackageManager
import android.os.Build
import android.provider.Settings
import androidx.core.content.ContextCompat
import androidx.lifecycle.AndroidViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext
import org.justasuite.guard.AlertRecord
import org.justasuite.guard.AppTab
import org.justasuite.guard.BankAppMonitor
import org.justasuite.guard.GuardLogger
import org.justasuite.guard.GuardManager
import org.justasuite.guard.GuardNotificationListener
import org.justasuite.guard.GuardUiState
import org.justasuite.guard.PermissionStatus

class GuardViewModel(application: Application) : AndroidViewModel(application) {

    private val appContext: Context = application.applicationContext
    private val _uiState = MutableStateFlow(GuardUiState())
    val uiState: StateFlow<GuardUiState> = _uiState.asStateFlow()

    init {
        val guard = GuardManager.getInstance(appContext)
        _uiState.update {
            it.copy(
                rulesVersion = guard.currentRulesVersion(),
                permissions = checkPermissions()
            )
        }

        // Synchronise automatiquement les flux réactifs du GuardManager vers l'état IHM
        viewModelScope.launch {
            combine(
                GuardManager.stats,
                GuardManager.recentAlerts,
                GuardManager.lastSyncMs,
                GuardManager.rulesChannel
            ) { stats, alerts, lastSync, channel ->
                Quad(stats, alerts, lastSync, channel)
            }.collect { (stats, alerts, lastSync, channel) ->
                _uiState.update { current ->
                    current.copy(
                        stats = stats,
                        recentAlerts = alerts,
                        lastSyncTimestampMs = lastSync,
                        rulesChannel = channel
                    )
                }
            }
        }
    }

    fun selectTab(tab: AppTab) {
        _uiState.update { it.copy(activeTab = tab) }
    }

    fun openAlertFromNotification(alertId: Long?) {
        _uiState.update {
            it.copy(
                activeTab = AppTab.ALERTS,
                highlightedAlertId = alertId
            )
        }
        if (alertId != null && alertId > 0L) {
            GuardManager.markAlertAsRead(appContext, alertId)
        }
    }

    fun refreshPermissions() {
        _uiState.update { it.copy(permissions = checkPermissions()) }
    }

    fun onTestInputChanged(newValue: String) {
        _uiState.update { it.copy(testInput = newValue) }
    }

    fun runManualMessageTest() {
        val text = _uiState.value.testInput.trim()
        if (text.isEmpty()) return

        val verdict = GuardManager.analyzeMessage(appContext, "0612345678", text)
        val reasons = verdict.reasonsJoined
            .split("\n")
            .map { it.trim() }
            .filter { it.isNotEmpty() }

        val preview = AlertRecord(
            id = System.currentTimeMillis(),
            timestampMs = System.currentTimeMillis(),
            level = verdict.level.toInt(),
            sourceTitle = "Test manuel hors-ligne",
            reasons = reasons,
            isRead = true
        )
        _uiState.update { it.copy(testResultVerdict = preview) }
    }

    fun syncDefinitions() {
        if (_uiState.value.isSyncing) return
        _uiState.update {
            it.copy(
                isSyncing = true,
                syncStatusMessage = "Synchronisation anonyme en cours..."
            )
        }

        viewModelScope.launch {
            val result = withContext(Dispatchers.IO) {
                runCatching { GuardManager.syncDefinitions(appContext, 15) }
            }
            result.onSuccess { newVersion ->
                GuardLogger.i("ViewModel", "Synchronisation réussie -> v$newVersion")
                _uiState.update {
                    it.copy(
                        isSyncing = false,
                        rulesVersion = newVersion,
                        syncStatusMessage = "Définitions à jour (v$newVersion)"
                    )
                }
            }.onFailure { err ->
                GuardLogger.e("ViewModel", "Échec synchronisation", err)
                _uiState.update {
                    it.copy(
                        isSyncing = false,
                        syncStatusMessage = "Échec : ${err.message ?: "réseau indisponible"}"
                    )
                }
            }
        }
    }

    fun switchChannel(channel: String) {
        GuardManager.setRulesChannel(appContext, channel)
    }

    fun applyUserRules(jsonContent: String) {
        viewModelScope.launch {
            val result = withContext(Dispatchers.IO) {
                runCatching {
                    GuardManager.saveUserRules(appContext, jsonContent)
                    GuardManager.getInstance(appContext).currentRulesVersion()
                }
            }
            result.onSuccess { newVer ->
                _uiState.update {
                    it.copy(
                        rulesVersion = newVer,
                        userRulesStatus = "✅ Règles personnelles activées (v$newVer)"
                    )
                }
            }.onFailure { err ->
                _uiState.update {
                    it.copy(userRulesStatus = "❌ JSON invalide : ${err.message}")
                }
            }
        }
    }

    fun resetUserRules() {
        viewModelScope.launch {
            val result = withContext(Dispatchers.IO) {
                runCatching {
                    GuardManager.resetUserRules(appContext)
                    GuardManager.getInstance(appContext).currentRulesVersion()
                }
            }
            result.onSuccess { ver ->
                _uiState.update {
                    it.copy(
                        rulesVersion = ver,
                        userRulesStatus = "🔄 Règles personnelles réinitialisées (v$ver)"
                    )
                }
            }
        }
    }

    fun markAlertRead(alertId: Long) {
        GuardManager.markAlertAsRead(appContext, alertId)
    }

    fun markAllAlertsRead() {
        GuardManager.markAllAlertsAsRead(appContext)
    }

    fun deleteAlert(alertId: Long) {
        GuardManager.deleteAlert(appContext, alertId)
    }

    fun clearAllAlerts() {
        GuardManager.clearAllAlerts(appContext)
    }

    fun resetStats() {
        GuardManager.resetStats(appContext)
    }

    private fun checkPermissions(): PermissionStatus {
        val hasNotif = if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
            ContextCompat.checkSelfPermission(appContext, Manifest.permission.POST_NOTIFICATIONS) ==
                    PackageManager.PERMISSION_GRANTED
        } else {
            true
        }
        val hasSms = ContextCompat.checkSelfPermission(appContext, Manifest.permission.RECEIVE_SMS) ==
                PackageManager.PERMISSION_GRANTED
        val hasPhone = ContextCompat.checkSelfPermission(appContext, Manifest.permission.READ_PHONE_STATE) ==
                PackageManager.PERMISSION_GRANTED
        val hasUsage = BankAppMonitor.hasUsageStatsPermission(appContext)
        val hasListener = isNotificationServiceEnabled()

        return PermissionStatus(
            hasPostNotifications = hasNotif,
            hasSmsReceive = hasSms,
            hasNotificationListener = hasListener,
            hasPhoneState = hasPhone,
            hasUsageStats = hasUsage
        )
    }

    private fun isNotificationServiceEnabled(): Boolean {
        val expectedComponent = ComponentName(appContext, GuardNotificationListener::class.java).flattenToString()
        val enabledListeners = Settings.Secure.getString(
            appContext.contentResolver,
            "enabled_notification_listeners"
        ) ?: return false
        return enabledListeners.split(":").any { it.equals(expectedComponent, ignoreCase = true) }
    }

    private data class Quad<A, B, C, D>(val first: A, val second: B, val third: C, val fourth: D)
}
