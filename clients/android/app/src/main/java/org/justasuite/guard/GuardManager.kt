package org.justasuite.guard

import android.content.Context
import core.Core
import core.Guard
import core.Verdict

/**
 * Singleton qui maintient une instance unique du moteur Go `core.Guard`
 * pendant toute la durée de vie de l'application Android.
 */
object GuardManager {

    @Volatile
    private var instance: Guard? = null

    /**
     * Initialise le moteur Go avec le répertoire privé interne de l'application (filesDir).
     * Peut être appelé plusieurs fois sans risque (idempotent).
     */
    fun getInstance(context: Context): Guard {
        return instance ?: synchronized(this) {
            instance ?: run {
                val storagePath = context.applicationContext.filesDir.absolutePath
                Core.newGuard(storagePath).also { instance = it }
            }
        }
    }

    /**
     * Raccourci pratique pour analyser un message/SMS entrant.
     */
    fun analyzeMessage(context: Context, sender: String, body: String): Verdict {
        return getInstance(context).analyzeIncomingMessage(sender, body)
    }

    /**
     * Raccourci pratique pour notifier un changement d'état d'appel.
     */
    fun updateCallState(context: Context, inCall: Boolean, isUnknownContact: Boolean): Verdict {
        return getInstance(context).updateCallState(inCall, isUnknownContact)
    }

    /**
     * Raccourci pratique pour notifier l'ouverture d'une application au premier plan.
     */
    fun notifyAppOpened(context: Context, packageName: String): Verdict {
        return getInstance(context).notifySensitiveContext(packageName)
    }
}
