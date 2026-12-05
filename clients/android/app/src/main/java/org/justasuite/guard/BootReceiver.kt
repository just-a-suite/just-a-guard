package org.justasuite.guard

import android.content.BroadcastReceiver
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.provider.Settings
import android.service.notification.NotificationListenerService

class BootReceiver : BroadcastReceiver() {
    override fun onReceive(context: Context, intent: Intent?) {
        if (intent?.action == Intent.ACTION_BOOT_COMPLETED ||
            intent?.action == Intent.ACTION_MY_PACKAGE_REPLACED
        ) {
            val expected = ComponentName(context, GuardNotificationListener::class.java).flattenToString()
            val enabled = Settings.Secure.getString(
                context.contentResolver,
                "enabled_notification_listeners"
            )?.split(":")?.any { it.equals(expected, ignoreCase = true) } == true

            if (enabled) {
                NotificationListenerService.requestRebind(
                    ComponentName(context, GuardNotificationListener::class.java)
                )
            }
        }
    }
}
