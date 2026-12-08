package org.justasuite.guard.ui

import androidx.compose.animation.Crossfade
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.outlined.BarChart
import androidx.compose.material.icons.outlined.Build
import androidx.compose.material.icons.outlined.Notifications
import androidx.compose.material.icons.outlined.Shield
import androidx.compose.material.icons.rounded.BarChart
import androidx.compose.material.icons.rounded.Build
import androidx.compose.material.icons.rounded.Notifications
import androidx.compose.material.icons.rounded.Shield
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import org.justasuite.guard.AppTab
import org.justasuite.guard.GuardUiState
import org.justasuite.guard.ui.screens.AlertsScreen
import org.justasuite.guard.ui.screens.DashboardScreen
import org.justasuite.guard.ui.screens.HomeScreen
import org.justasuite.guard.ui.screens.ToolsScreen
import org.justasuite.guard.ui.theme.LocalGuardColors

@Composable
fun MainScreen(
    state: GuardUiState,
    onSelectTab: (AppTab) -> Unit,
    onRequestPostNotifications: () -> Unit,
    onRequestSmsPermission: () -> Unit,
    onOpenNotificationListenerSettings: () -> Unit,
    onRequestPhonePermission: () -> Unit,
    onOpenUsageAccessSettings: () -> Unit,
    onSyncClick: () -> Unit,
    onChannelSelected: (String) -> Unit,
    onApplyUserRules: (String) -> Unit,
    onResetUserRules: () -> Unit,
    onTestInputChanged: (String) -> Unit,
    onRunTest: () -> Unit,
    onMarkAlertRead: (Long) -> Unit,
    onMarkAllAlertsRead: () -> Unit,
    onDeleteAlert: (Long) -> Unit,
    onClearAllAlerts: () -> Unit,
    onResetStats: () -> Unit
) {
    val semanticColors = LocalGuardColors.current

    Row(
        modifier = Modifier
            .fillMaxSize()
            .background(MaterialTheme.colorScheme.background)
            .statusBarsPadding()
            .navigationBarsPadding()
    ) {
        // Zone principale de contenu à gauche
        Box(
            modifier = Modifier
                .weight(1f)
                .fillMaxHeight()
        ) {
            Crossfade(targetState = state.activeTab, label = "tab_transition") { tab ->
                when (tab) {
                    AppTab.HOME -> HomeScreen(
                        state = state,
                        onGoToTools = { onSelectTab(AppTab.TOOLS) },
                        onGoToAlerts = { onSelectTab(AppTab.ALERTS) }
                    )
                    AppTab.DASHBOARD -> DashboardScreen(
                        stats = state.stats,
                        onResetStats = onResetStats
                    )
                    AppTab.ALERTS -> AlertsScreen(
                        alerts = state.recentAlerts,
                        highlightedAlertId = state.highlightedAlertId,
                        onMarkRead = onMarkAlertRead,
                        onMarkAllRead = onMarkAllAlertsRead,
                        onDelete = onDeleteAlert,
                        onClearAll = onClearAllAlerts
                    )
                    AppTab.TOOLS -> ToolsScreen(
                        state = state,
                        onRequestPostNotifications = onRequestPostNotifications,
                        onRequestSmsPermission = onRequestSmsPermission,
                        onOpenNotificationListenerSettings = onOpenNotificationListenerSettings,
                        onRequestPhonePermission = onRequestPhonePermission,
                        onOpenUsageAccessSettings = onOpenUsageAccessSettings,
                        onSyncClick = onSyncClick,
                        onChannelSelected = onChannelSelected,
                        onApplyUserRules = onApplyUserRules,
                        onResetUserRules = onResetUserRules,
                        onTestInputChanged = onTestInputChanged,
                        onRunTest = onRunTest
                    )
                }
            }
        }

        // Séparateur vertical subtil
        VerticalDivider(
            thickness = 1.dp,
            color = semanticColors.cardBorder
        )

        // Panneau latéral droit à icônes (NavigationRail)
        NavigationRail(
            modifier = Modifier.fillMaxHeight(),
            containerColor = semanticColors.railBackground,
            contentColor = MaterialTheme.colorScheme.onSurfaceVariant
        ) {
            Spacer(modifier = Modifier.height(16.dp))

            AppTab.entries.forEach { tab ->
                val selected = state.activeTab == tab
                NavigationRailItem(
                    selected = selected,
                    onClick = { onSelectTab(tab) },
                    icon = {
                        if (tab == AppTab.ALERTS && state.unreadAlertsCount > 0) {
                            BadgedBox(
                                badge = {
                                    Badge(
                                        containerColor = semanticColors.criticalMain,
                                        contentColor = MaterialTheme.colorScheme.onPrimary
                                    ) {
                                        Text("${state.unreadAlertsCount}")
                                    }
                                }
                            ) {
                                TabIcon(tab = tab, selected = selected)
                            }
                        } else {
                            TabIcon(tab = tab, selected = selected)
                        }
                    },
                    label = {
                        Text(
                            text = tab.label,
                            style = MaterialTheme.typography.labelSmall,
                            fontWeight = if (selected) FontWeight.Bold else FontWeight.Medium
                        )
                    },
                    colors = NavigationRailItemDefaults.colors(
                        selectedIconColor = MaterialTheme.colorScheme.primary,
                        selectedTextColor = MaterialTheme.colorScheme.primary,
                        indicatorColor = MaterialTheme.colorScheme.primaryContainer,
                        unselectedIconColor = MaterialTheme.colorScheme.onSurfaceVariant,
                        unselectedTextColor = MaterialTheme.colorScheme.onSurfaceVariant
                    )
                )
                Spacer(modifier = Modifier.height(8.dp))
            }
        }
    }
}

@Composable
private fun TabIcon(tab: AppTab, selected: Boolean) {
    val imageVector = when (tab) {
        AppTab.HOME -> if (selected) Icons.Rounded.Shield else Icons.Outlined.Shield
        AppTab.DASHBOARD -> if (selected) Icons.Rounded.BarChart else Icons.Outlined.BarChart
        AppTab.ALERTS -> if (selected) Icons.Rounded.Notifications else Icons.Outlined.Notifications
        AppTab.TOOLS -> if (selected) Icons.Rounded.Build else Icons.Outlined.Build
    }
    Icon(
        imageVector = imageVector,
        contentDescription = tab.label,
        modifier = Modifier.size(24.dp)
    )
}
