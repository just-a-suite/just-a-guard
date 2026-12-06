package org.justasuite.guard

import android.Manifest
import android.content.ComponentName
import android.content.Context
import android.content.Intent
import android.content.pm.PackageManager
import android.os.Build
import android.os.Bundle
import android.provider.Settings
import android.service.notification.NotificationListenerService
import androidx.activity.ComponentActivity
import androidx.activity.compose.rememberLauncherForActivityResult
import androidx.activity.compose.setContent
import androidx.activity.result.contract.ActivityResultContracts
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.core.content.ContextCompat
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.LifecycleEventObserver
import androidx.lifecycle.compose.LocalLifecycleOwner
import core.Core
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        GuardLogger.i("Main", "Démarrage de MainActivity (logs actifs=${GuardLogger.isEnabled})")

        val guard = GuardManager.getInstance(this)
        AlertHelper.createNotificationChannel(this)
        CallStateTracker.register(this)

        if (isNotificationServiceEnabled(this)) {
            GuardLogger.d("Main", "Service de notifications autorisé -> demande de rebind")
            NotificationListenerService.requestRebind(
                ComponentName(this, GuardNotificationListener::class.java)
            )
        } else {
            GuardLogger.w("Main", "Service de notifications non encore autorisé par l'utilisateur")
        }

        setContent {
            MaterialTheme {
                Surface(
                    modifier = Modifier.fillMaxSize(),
                    color = MaterialTheme.colorScheme.background
                ) {
                    GuardHomeScreen(initialRulesVersion = guard.currentRulesVersion())
                }
            }
        }
    }
}

@Composable
fun GuardHomeScreen(initialRulesVersion: String) {
    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val scope = rememberCoroutineScope()

    var rulesVersion by remember { mutableStateOf(initialRulesVersion) }
    var statusMessage by remember { mutableStateOf("Bouclier local prêt (100 % hors-ligne).") }
    var testInput by remember { mutableStateOf("Renouvelez votre carte vitale : https://ameli-carte-vitale.fr") }
    var testResult by remember { mutableStateOf("") }
    var isSyncing by remember { mutableStateOf(false) }

    var isListenerEnabled by remember { mutableStateOf(isNotificationServiceEnabled(context)) }
    var hasPostNotifPermission by remember { mutableStateOf(hasNotificationPermission(context)) }
    var hasSmsPermission by remember { mutableStateOf(hasSmsReceivePermission(context)) }
    var hasPhonePermission by remember { mutableStateOf(hasPhoneStatePermission(context)) }
    var hasUsageAccess by remember { mutableStateOf(BankAppMonitor.hasUsageStatsPermission(context)) }

    val notifPermissionLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.RequestPermission()
    ) { granted ->
        hasPostNotifPermission = granted
        GuardLogger.i("Main", "Permission POST_NOTIFICATIONS : granted=$granted")
    }

    val smsPermissionLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.RequestPermission()
    ) { granted ->
        hasSmsPermission = granted
        GuardLogger.i("Main", "Permission RECEIVE_SMS : granted=$granted")
    }

    val phonePermissionLauncher = rememberLauncherForActivityResult(
        contract = ActivityResultContracts.RequestPermission()
    ) { granted ->
        hasPhonePermission = granted
        GuardLogger.i("Main", "Permission READ_PHONE_STATE : granted=$granted")
        if (granted) {
            CallStateTracker.register(context)
        }
    }

    DisposableEffect(lifecycleOwner) {
        if (Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU && !hasPostNotifPermission) {
            notifPermissionLauncher.launch(Manifest.permission.POST_NOTIFICATIONS)
        }

        val observer = LifecycleEventObserver { _, event ->
            if (event == Lifecycle.Event.ON_RESUME) {
                isListenerEnabled = isNotificationServiceEnabled(context)
                hasPostNotifPermission = hasNotificationPermission(context)
                hasSmsPermission = hasSmsReceivePermission(context)
                hasPhonePermission = hasPhoneStatePermission(context)
                hasUsageAccess = BankAppMonitor.hasUsageStatsPermission(context)

                GuardLogger.d(
                    "Main",
                    "ON_RESUME -> sms=$hasSmsPermission, notifListener=$isListenerEnabled, postNotif=$hasPostNotifPermission, phone=$hasPhonePermission, usageStats=$hasUsageAccess"
                )

                if (hasPhonePermission) {
                    CallStateTracker.register(context)
                }

                if (isListenerEnabled) {
                    NotificationListenerService.requestRebind(
                        ComponentName(context, GuardNotificationListener::class.java)
                    )
                }
            }
        }
        lifecycleOwner.lifecycle.addObserver(observer)
        onDispose { lifecycleOwner.lifecycle.removeObserver(observer) }
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(20.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        Text(
            text = "🛡️ just-a-guard",
            style = MaterialTheme.typography.headlineMedium,
            fontWeight = FontWeight.Bold
        )

        // Carte 1 : Protection SMS & Notifications
        Card(modifier = Modifier.fillMaxWidth()) {
            Column(
                modifier = Modifier.padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                Text(
                    text = "Protection SMS & Notifications",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold
                )

                val isSmsAndNotifReady = hasSmsPermission && isListenerEnabled
                Text(
                    text = when {
                        isSmsAndNotifReady -> "✅ Analyse SMS directe et écoute des notifications actives (100 % local)"
                        hasSmsPermission -> "✅ Analyse directe des SMS active (notifications tierces en option)"
                        isListenerEnabled -> "⚠️ Notifications actives, mais autorisez la lecture directe des SMS pour Android 15+"
                        else -> "⚠️ Inactive : autorisez la lecture des SMS et l'accès aux notifications."
                    },
                    style = MaterialTheme.typography.bodyMedium
                )

                if (!hasPostNotifPermission && Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
                    OutlinedButton(
                        onClick = { notifPermissionLauncher.launch(Manifest.permission.POST_NOTIFICATIONS) }
                    ) {
                        Text("Autoriser l'affichage des alertes")
                    }
                }

                if (!hasSmsPermission) {
                    Button(
                        onClick = { smsPermissionLauncher.launch(Manifest.permission.RECEIVE_SMS) }
                    ) {
                        Text("1. Autoriser la lecture directe des SMS")
                    }
                }

                Button(
                    onClick = {
                        context.startActivity(Intent(Settings.ACTION_NOTIFICATION_LISTENER_SETTINGS))
                    }
                ) {
                    Text(if (isListenerEnabled) "Gérer l'accès aux notifications" else "2. Activer l'écoute des notifications")
                }
            }
        }

        // Carte 2 : Protection Faux Conseiller Bancaire (Appels + Apps)
        Card(modifier = Modifier.fillMaxWidth()) {
            Column(
                modifier = Modifier.padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                Text(
                    text = "Protection Faux Conseiller Bancaire",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold
                )

                val isCallGuardReady = hasPhonePermission && hasUsageAccess
                Text(
                    text = if (isCallGuardReady) {
                        "✅ Détection active : alerte si une app bancaire s'ouvre pendant un appel."
                    } else {
                        "⚠️ Inactive : protège contre l'ouverture d'une app bancaire sous la pression d'un appel."
                    },
                    style = MaterialTheme.typography.bodyMedium
                )

                if (!hasPhonePermission) {
                    OutlinedButton(
                        onClick = { phonePermissionLauncher.launch(Manifest.permission.READ_PHONE_STATE) }
                    ) {
                        Text("1. Autoriser la détection d'appel")
                    }
                }

                Button(
                    onClick = {
                        context.startActivity(Intent(Settings.ACTION_USAGE_ACCESS_SETTINGS))
                    }
                ) {
                    Text(
                        if (hasUsageAccess) {
                            "Gérer l'accès aux données d'utilisation"
                        } else {
                            "2. Autoriser la détection d'app bancaire"
                        }
                    )
                }
            }
        }

        // Carte 3 : Base de définitions et mise à jour
        Card(modifier = Modifier.fillMaxWidth()) {
            Column(
                modifier = Modifier.padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                Text(
                    text = "Règles actives : v$rulesVersion",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold
                )
                Text(text = statusMessage, style = MaterialTheme.typography.bodyMedium)
                Button(
                    enabled = !isSyncing,
                    onClick = {
                        isSyncing = true
                        statusMessage = "Synchronisation en cours..."
                        GuardLogger.i("Main", "Démarrage synchronisation des règles...")
                        scope.launch {
                            val result = withContext(Dispatchers.IO) {
                                runCatching {
                                    GuardManager.getInstance(context).syncDefinitions(15)
                                }
                            }
                            result.onSuccess { newVersion ->
                                rulesVersion = newVersion
                                statusMessage = "✅ Définitions à jour (v$newVersion)"
                                GuardLogger.i("Main", "Synchronisation réussie -> v$newVersion")
                            }.onFailure { err ->
                                statusMessage = "❌ Échec : ${err.message}"
                                GuardLogger.e("Main", "Échec synchronisation", err)
                            }
                            isSyncing = false
                        }
                    }
                ) {
                    Text(if (isSyncing) "Mise à jour..." else "Mettre à jour les règles")
                }
            }
        }

        // Carte 4 : Test manuel hors-ligne
        Card(modifier = Modifier.fillMaxWidth()) {
            Column(
                modifier = Modifier.padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                Text(
                    text = "Test manuel hors-ligne",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold
                )
                OutlinedTextField(
                    value = testInput,
                    onValueChange = { testInput = it },
                    label = { Text("Coller un message suspect") },
                    modifier = Modifier.fillMaxWidth()
                )
                Button(
                    onClick = {
                        val verdict = GuardManager.analyzeMessage(context, "0612345678", testInput)
                        val label = when (verdict.level) {
                            Core.LevelCritical -> "🚨 CRITICAL (DANGER)"
                            Core.LevelWarning -> "⚠️ WARNING (PRUDENCE)"
                            else -> "✅ SAFE (SÛR)"
                        }
                        testResult = "$label\n${verdict.reasonsJoined}"
                        GuardLogger.d("Main", "Test manuel -> level=${verdict.level}")
                    }
                ) {
                    Text("Analyser le message")
                }
                if (testResult.isNotEmpty()) {
                    Text(text = testResult, style = MaterialTheme.typography.bodyMedium)
                }
            }
        }
    }
}
private fun isNotificationServiceEnabled(context: Context): Boolean {
    val expectedComponent = ComponentName(context, GuardNotificationListener::class.java).flattenToString()
    val enabledListeners = Settings.Secure.getString(
        context.contentResolver,
        "enabled_notification_listeners"
    ) ?: return false
    return enabledListeners.split(":").any { it.equals(expectedComponent, ignoreCase = true) }
}
private fun hasNotificationPermission(context: Context): Boolean {
    if (Build.VERSION.SDK_INT < Build.VERSION_CODES.TIRAMISU) return true
    return ContextCompat.checkSelfPermission(
        context,
        Manifest.permission.POST_NOTIFICATIONS
    ) == PackageManager.PERMISSION_GRANTED
}

private fun hasSmsReceivePermission(context: Context): Boolean {
    return ContextCompat.checkSelfPermission(
        context,
        Manifest.permission.RECEIVE_SMS
    ) == PackageManager.PERMISSION_GRANTED
}

private fun hasPhoneStatePermission(context: Context): Boolean {
    return ContextCompat.checkSelfPermission(
        context,
        Manifest.permission.READ_PHONE_STATE
    ) == PackageManager.PERMISSION_GRANTED
}