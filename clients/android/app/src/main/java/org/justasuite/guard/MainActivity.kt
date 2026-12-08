package org.justasuite.guard

import android.Manifest
import android.content.ComponentName
import android.content.Intent
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.service.notification.NotificationListenerService
import androidx.activity.ComponentActivity
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.result.contract.ActivityResultContracts
import androidx.activity.viewModels
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import org.justasuite.guard.ui.GuardViewModel
import org.justasuite.guard.ui.MainScreen
import org.justasuite.guard.ui.theme.JustAGuardTheme

class MainActivity : ComponentActivity() {

    private val viewModel: GuardViewModel by viewModels()

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        GuardLogger.i("Main", "Démarrage de MainActivity")

        GuardManager.getInstance(this)
        AlertHelper.createNotificationChannel(this)
        CallStateTracker.register(this)

        handleNavigationIntent(intent)

        setContent {
            val state by viewModel.uiState.collectAsState()
            val lifecycleOwner = LocalLifecycleOwner.current

            val notifPermissionLauncher = rememberLauncherForActivityResult(
                contract = ActivityResultContracts.RequestPermission()
            ) { viewModel.refreshPermissions() }

            val smsPermissionLauncher = rememberLauncherForActivityResult(
                contract = ActivityResultContracts.RequestPermission()
            ) { viewModel.refreshPermissions() }

            val phonePermissionLauncher = rememberLauncherForActivityResult(
                contract = ActivityResultContracts.RequestPermission()
            ) { granted ->
                viewModel.refreshPermissions()
                if (granted) CallStateTracker.register(this)
            }

            DisposableEffect(lifecycleOwner) {
                if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU && !state.permissions.hasPostNotifications) {
                    notifPermissionLauncher.launch(Manifest.permission.POST_NOTIFICATIONS)
                }

                val observer = LifecycleEventObserver { _, event ->
                    if (event == Lifecycle.Event.ON_RESUME) {
                        viewModel.refreshPermissions()
                        val updatedPerms = viewModel.uiState.value.permissions
                        if (updatedPerms.hasPhoneState) {
                            CallStateTracker.register(this@MainActivity)
                        }
                        if (updatedPerms.hasNotificationListener) {
                            NotificationListenerService.requestRebind(
                                ComponentName(this@MainActivity, GuardNotificationListener::class.java)
                            )
                        }
                    }
                }
                lifecycleOwner.lifecycle.addObserver(observer)
                onDispose { lifecycleOwner.lifecycle.removeObserver(observer) }
            }

            JustAGuardTheme {
                MainScreen(
                    state = state,
                    onSelectTab = viewModel::selectTab,
                    onRequestPostNotifications = {
                        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
                            notifPermissionLauncher.launch(Manifest.permission.POST_NOTIFICATIONS)
                        }
                    },
                    onRequestSmsPermission = {
                        smsPermissionLauncher.launch(Manifest.permission.RECEIVE_SMS)
                    },
                    onOpenNotificationListenerSettings = {
                        startActivity(Intent(Settings.ACTION_NOTIFICATION_LISTENER_SETTINGS))
                    },
                    onRequestPhonePermission = {
                        phonePermissionLauncher.launch(Manifest.permission.READ_PHONE_STATE)
                    },
                    onOpenUsageAccessSettings = {
                        startActivity(Intent(Settings.ACTION_USAGE_ACCESS_SETTINGS))
                    },
                    onSyncClick = viewModel::syncDefinitions,
                    onChannelSelected = viewModel::switchChannel,
                    onApplyUserRules = viewModel::applyUserRules,
                    onResetUserRules = viewModel::resetUserRules,
                    onTestInputChanged = viewModel::onTestInputChanged,
                    onRunTest = viewModel::runManualMessageTest,
                    onMarkAlertRead = viewModel::markAlertRead,
                    onMarkAllAlertsRead = viewModel::markAllAlertsRead,
                    onDeleteAlert = viewModel::deleteAlert,
                    onClearAllAlerts = viewModel::clearAllAlerts,
                    onResetStats = viewModel::resetStats
                )
            }
        }
    }

    override fun onNewIntent(intent: Intent) {
        super.onNewIntent(intent)
        setIntent(intent)
        handleNavigationIntent(intent)
    }

    private fun handleNavigationIntent(intent: Intent?) {
        val targetTab = intent?.getStringExtra(AlertHelper.EXTRA_OPEN_TAB)
        if (targetTab == AppTab.ALERTS.name) {
            val alertId = intent.getLongExtra(AlertHelper.EXTRA_ALERT_ID, -1L).takeIf { it > 0L }
            viewModel.openAlertFromNotification(alertId)
        }
    }
}
