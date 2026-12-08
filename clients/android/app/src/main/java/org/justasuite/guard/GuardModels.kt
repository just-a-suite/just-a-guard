package org.justasuite.guard

enum class AppTab(val label: String) {
    HOME("Accueil"),
    DASHBOARD("Bilan"),
    ALERTS("Alertes"),
    TOOLS("Outils")
}

enum class ShieldHealth {
    PROTECTED, // Vert : SMS/Notif + Appels/Banque actifs et règles à jour
    PARTIAL,   // Orange : Protection de base active mais une option/sync manque
    DISABLED   // Rouge : Aucune protection SMS ni Notification active
}

data class PermissionStatus(
    val hasPostNotifications: Boolean = false,
    val hasSmsReceive: Boolean = false,
    val hasNotificationListener: Boolean = false,
    val hasPhoneState: Boolean = false,
    val hasUsageStats: Boolean = false
) {
    val isMessageProtectionActive: Boolean
        get() = hasSmsReceive || hasNotificationListener

    val isFullyProtected: Boolean
        get() = hasPostNotifications && hasSmsReceive && hasNotificationListener && hasPhoneState && hasUsageStats
}

data class AlertRecord(
    val id: Long,
    val timestampMs: Long,
    val level: Int,
    val sourceTitle: String,
    val reasons: List<String>,
    val isRead: Boolean = false
)

data class ThreatStats(
    val totalAnalyzed: Int = 0,
    val safeCount: Int = 0,
    val warningCount: Int = 0,
    val criticalCount: Int = 0
)

data class GuardUiState(
    val activeTab: AppTab = AppTab.HOME,
    val highlightedAlertId: Long? = null,
    val rulesVersion: String = "...",
    val rulesChannel: String = "main",
    val lastSyncTimestampMs: Long = 0L,
    val isSyncing: Boolean = false,
    val syncStatusMessage: String = "Bouclier local prêt (100 % hors-ligne).",
    val permissions: PermissionStatus = PermissionStatus(),
    val stats: ThreatStats = ThreatStats(),
    val recentAlerts: List<AlertRecord> = emptyList(),
    val testInput: String = "Renouvelez votre carte vitale : https://ameli-carte-vitale.fr",
    val testResultVerdict: AlertRecord? = null,
    val userRulesStatus: String? = null
) {
    val shieldHealth: ShieldHealth
        get() = when {
            !permissions.isMessageProtectionActive -> ShieldHealth.DISABLED
            !permissions.isFullyProtected -> ShieldHealth.PARTIAL
            else -> ShieldHealth.PROTECTED
        }

    val unreadAlertsCount: Int
        get() = recentAlerts.count { !it.isRead }
}
