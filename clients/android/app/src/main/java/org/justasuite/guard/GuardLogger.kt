package org.justasuite.guard

import android.util.Log

object GuardLogger {

    // Par défaut : actif en mode Debug (Android Studio), désactivé en Release (APK final)
    @Volatile
    var isEnabled: Boolean = BuildConfig.DEBUG

    fun d(component: String, message: String) {
        if (isEnabled) {
            Log.d("JAG_$component", message)
        }
    }

    fun i(component: String, message: String) {
        if (isEnabled) {
            Log.i("JAG_$component", message)
        }
    }

    fun w(component: String, message: String, throwable: Throwable? = null) {
        if (isEnabled) {
            if (throwable != null) {
                Log.w("JAG_$component", message, throwable)
            } else {
                Log.w("JAG_$component", message)
            }
        }
    }

    fun e(component: String, message: String, throwable: Throwable? = null) {
        if (isEnabled) {
            if (throwable != null) {
                Log.e("JAG_$component", message, throwable)
            } else {
                Log.e("JAG_$component", message)
            }
        }
    }
}
