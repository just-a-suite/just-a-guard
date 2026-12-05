package org.justasuite.guard

import android.Manifest
import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.net.Uri
import android.provider.ContactsContract
import android.telephony.TelephonyManager
import androidx.core.content.ContextCompat

class CallStateReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent?) {
        if (intent?.action != TelephonyManager.ACTION_PHONE_STATE_CHANGED) return

        val state = intent.getStringExtra(TelephonyManager.EXTRA_STATE) ?: return
        @Suppress("DEPRECATION")
        val incomingNumber = intent.getStringExtra(TelephonyManager.EXTRA_INCOMING_NUMBER)

        when (state) {
            TelephonyManager.EXTRA_STATE_OFFHOOK -> {
                // L'utilisateur est en communication
                val isUnknown = isNumberUnknown(context, incomingNumber)
                val verdict = GuardManager.updateCallState(context, inCall = true, isUnknownContact = isUnknown)
                AlertHelper.showThreatAlertIfNeeded(context, "Appel en cours", verdict)

                if (isUnknown) {
                    BankAppMonitor.startMonitoring(context)
                }
            }

            TelephonyManager.EXTRA_STATE_IDLE -> {
                // L'appel est raccroché (le moteur Go maintient la fenêtre de vigilance post-appel)
                GuardManager.updateCallState(context, inCall = false, isUnknownContact = true)
            }
        }
    }

    private fun isNumberUnknown(context: Context, phoneNumber: String?): Boolean {
        if (phoneNumber.isNullOrBlank()) return true

        val hasContactsPermission = ContextCompat.checkSelfPermission(
            context,
            Manifest.permission.READ_CONTACTS
        ) == PackageManager.PERMISSION_GRANTED
        if (!hasContactsPermission) return true

        val uri = Uri.withAppendedPath(
            ContactsContract.PhoneLookup.CONTENT_FILTER_URI,
            Uri.encode(phoneNumber)
        )
        return try {
            context.contentResolver.query(
                uri,
                arrayOf(ContactsContract.PhoneLookup._ID),
                null,
                null,
                null
            )?.use { cursor ->
                !cursor.moveToFirst() // True si aucun contact trouvé
            } ?: true
        } catch (_: Exception) {
            true
        }
    }
}
