package org.justasuite.guard

import android.Manifest
import android.content.Context
import android.content.pm.PackageManager
import android.os.Build
import android.telephony.PhoneStateListener
import android.telephony.TelephonyCallback
import android.telephony.TelephonyManager
import androidx.core.content.ContextCompat

object CallStateTracker {

    private var isRegistered = false

    fun register(context: Context) {
        if (isRegistered) {
            GuardLogger.d("Call", "Écouteur d'appels déjà enregistré")
            return
        }
        val appContext = context.applicationContext

        val granted = ContextCompat.checkSelfPermission(
            appContext,
            Manifest.permission.READ_PHONE_STATE
        ) == PackageManager.PERMISSION_GRANTED
        if (!granted) {
            GuardLogger.w("Call", "Impossible d'enregistrer l'écouteur : permission READ_PHONE_STATE manquante")
            return
        }

        val tm = appContext.getSystemService(Context.TELEPHONY_SERVICE) as? TelephonyManager ?: return

        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.S) {
            tm.registerTelephonyCallback(
                appContext.mainExecutor,
                object : TelephonyCallback(), TelephonyCallback.CallStateListener {
                    override fun onCallStateChanged(state: Int) {
                        handleStateChange(appContext, state)
                    }
                }
            )
            isRegistered = true
            GuardLogger.i("Call", "TelephonyCallback enregistré (API 31+)")
        } else {
            @Suppress("DEPRECATION")
            tm.listen(
                object : PhoneStateListener() {
                    @Deprecated("Deprecated in Java")
                    override fun onCallStateChanged(state: Int, phoneNumber: String?) {
                        handleStateChange(appContext, state)
                    }
                },
                PhoneStateListener.LISTEN_CALL_STATE
            )
            isRegistered = true
            GuardLogger.i("Call", "PhoneStateListener enregistré (API <31)")
        }
    }

    fun handleStateChange(context: Context, state: Int) {
        val stateName = when (state) {
            TelephonyManager.CALL_STATE_IDLE -> "IDLE (0)"
            TelephonyManager.CALL_STATE_RINGING -> "RINGING (1)"
            TelephonyManager.CALL_STATE_OFFHOOK -> "OFFHOOK (2)"
            else -> "UNKNOWN ($state)"
        }
        GuardLogger.d("Call", "Changement d'état d'appel -> $stateName")

        when (state) {
            TelephonyManager.CALL_STATE_OFFHOOK -> {
                val verdict = GuardManager.updateCallState(context, inCall = true, isUnknownContact = true)
                GuardLogger.d("Call", "Appel décroché -> verdict level=${verdict.level}")
                AlertHelper.showThreatAlertIfNeeded(context, "Appel en cours", verdict)
                BankAppMonitor.startMonitoring(context)
            }
            TelephonyManager.CALL_STATE_IDLE -> {
                GuardManager.updateCallState(context, inCall = false, isUnknownContact = true)
                BankAppMonitor.resetAlertState()
                GuardLogger.d("Call", "Appel raccroché -> état d'alerte réinitialisé")
            }
        }
    }
}
