package org.justasuite.guard

import android.content.BroadcastReceiver
import android.content.Context
import android.content.Intent
import android.provider.Telephony

class SmsReceiver : BroadcastReceiver() {

    override fun onReceive(context: Context, intent: Intent?) {
        if (intent?.action != Telephony.Sms.Intents.SMS_RECEIVED_ACTION) return

        val messages = Telephony.Sms.Intents.getMessagesFromIntent(intent)
        if (messages.isNullOrEmpty()) return

        // Regroupe les morceaux d'un SMS long (multipart) par expéditeur
        val groupedBySender = mutableMapOf<String, StringBuilder>()
        for (sms in messages) {
            val sender = sms.displayOriginatingAddress ?: sms.originatingAddress ?: "Inconnu"
            val bodyPart = sms.displayMessageBody ?: sms.messageBody ?: ""
            groupedBySender.getOrPut(sender) { StringBuilder() }.append(bodyPart)
        }

        for ((sender, fullBodyBuilder) in groupedBySender) {
            val body = fullBodyBuilder.toString().trim()
            if (body.isBlank()) continue

            GuardLogger.d("SMS", "SMS brut reçu (longueur=${body.length})")
            val verdict = GuardManager.analyzeMessage(context, sender, body)
            GuardLogger.d("SMS", "Verdict SMS -> level=${verdict.level}, isThreat=${verdict.isThreat}")

            AlertHelper.showThreatAlertIfNeeded(context, sender, verdict)
        }
    }
}
