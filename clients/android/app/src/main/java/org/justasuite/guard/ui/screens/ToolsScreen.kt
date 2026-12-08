package org.justasuite.guard.ui.screens

import android.os.Build
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import core.Core
import org.justasuite.guard.GuardUiState
import org.justasuite.guard.ui.theme.LocalGuardColors

@Composable
fun ToolsScreen(
    state: GuardUiState,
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
    onRunTest: () -> Unit
) {
    val semantic = LocalGuardColors.current
    var userRulesInput by remember { mutableStateOf("") }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(18.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        Text(
            text = "Outils & Réglages",
            style = MaterialTheme.typography.headlineSmall,
            fontWeight = FontWeight.Bold
        )

        // 1. Permissions SMS & Notifications
        Card(
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(16.dp),
            colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
            border = BorderStroke(1.dp, semantic.cardBorder)
        ) {
            Column(
                modifier = Modifier.padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                Text(
                    text = "Protection SMS & Notifications",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold
                )

                PermissionRow("Affichage des alertes", state.permissions.hasPostNotifications)
                PermissionRow("Lecture directe des SMS", state.permissions.hasSmsReceive)
                PermissionRow("Écoute des notifications", state.permissions.hasNotificationListener)

                if (!state.permissions.hasPostNotifications && Build.VERSION.SDK_INT >= Build.VERSION_CODES.TIRAMISU) {
                    OutlinedButton(onClick = onRequestPostNotifications) {
                        Text("Autoriser les alertes")
                    }
                }
                if (!state.permissions.hasSmsReceive) {
                    Button(onClick = onRequestSmsPermission) {
                        Text("Autoriser la lecture des SMS")
                    }
                }
                OutlinedButton(onClick = onOpenNotificationListenerSettings) {
                    Text(
                        if (state.permissions.hasNotificationListener)
                            "Gérer l'accès aux notifications"
                        else
                            "Activer l'écoute des notifications"
                    )
                }
            }
        }

        // 2. Permissions Faux Conseiller Bancaire
        Card(
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(16.dp),
            colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
            border = BorderStroke(1.dp, semantic.cardBorder)
        ) {
            Column(
                modifier = Modifier.padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                Text(
                    text = "Protection Faux Conseiller",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold
                )

                PermissionRow("Détection d'appel actif", state.permissions.hasPhoneState)
                PermissionRow("Détection d'app bancaire", state.permissions.hasUsageStats)

                if (!state.permissions.hasPhoneState) {
                    Button(onClick = onRequestPhonePermission) {
                        Text("Autoriser l'état des appels")
                    }
                }
                OutlinedButton(onClick = onOpenUsageAccessSettings) {
                    Text(
                        if (state.permissions.hasUsageStats)
                            "Gérer l'accès aux données d'utilisation"
                        else
                            "Autoriser la détection d'app bancaire"
                    )
                }
            }
        }

        // 3. Synchronisation & Règles personnelles
        Card(
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(16.dp),
            colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
            border = BorderStroke(1.dp, semantic.cardBorder)
        ) {
            Column(
                modifier = Modifier.padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(10.dp)
            ) {
                Text(
                    text = "Base de définitions : v${state.rulesVersion}",
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold
                )
                Text(
                    text = state.syncStatusMessage,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )

                // Sélecteur de canal main / dev
                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
                    FilterChip(
                        selected = state.rulesChannel == "main",
                        onClick = { onChannelSelected("main") },
                        label = { Text("Canal Stable (main)") }
                    )
                    FilterChip(
                        selected = state.rulesChannel == "dev",
                        onClick = { onChannelSelected("dev") },
                        label = { Text("Canal Bêta (dev)") }
                    )
                }

                Button(
                    enabled = !state.isSyncing,
                    onClick = onSyncClick
                ) {
                    Text(if (state.isSyncing) "Mise à jour..." else "Mettre à jour les règles")
                }

//                HorizontalDivider(color = semantic.cardBorder)
//
//                Text(
//                    text = "Surcharge JSON personnelle (optionnel)",
//                    style = MaterialTheme.typography.labelLarge,
//                    fontWeight = FontWeight.SemiBold
//                )
//                OutlinedTextField(
//                    value = userRulesInput,
//                    onValueChange = { userRulesInput = it },
//                    placeholder = { Text("{\"analyzer\":{\"protected_brands\":{\"mabanque\":[\"mabanque.fr\"]}}}") },
//                    modifier = Modifier.fillMaxWidth(),
//                    minLines = 2
//                )
//                Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
//                    OutlinedButton(
//                        enabled = userRulesInput.isNotBlank(),
//                        onClick = { onApplyUserRules(userRulesInput) }
//                    ) {
//                        Text("Appliquer")
//                    }
//                    TextButton(onClick = onResetUserRules) {
//                        Text("Réinitialiser")
//                    }
//                }
//                state.userRulesStatus?.let {
//                    Text(text = it, style = MaterialTheme.typography.bodySmall)
//                }
            }
        }

        // 4. Bac à sable de test hors-ligne
//        Card(
//            modifier = Modifier.fillMaxWidth(),
//            shape = RoundedCornerShape(16.dp),
//            colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
//            border = BorderStroke(1.dp, semantic.cardBorder)
//        ) {
//            Column(
//                modifier = Modifier.padding(16.dp),
//                verticalArrangement = Arrangement.spacedBy(10.dp)
//            ) {
//                Text(
//                    text = "Test manuel hors-ligne",
//                    style = MaterialTheme.typography.titleMedium,
//                    fontWeight = FontWeight.SemiBold
//                )
//                OutlinedTextField(
//                    value = state.testInput,
//                    onValueChange = onTestInputChanged,
//                    label = { Text("Coller un message suspect") },
//                    modifier = Modifier.fillMaxWidth()
//                )
//                Button(onClick = onRunTest) {
//                    Text("Analyser le message")
//                }
//
//                state.testResultVerdict?.let { verdict ->
//                    val label = when {
//                        verdict.level >= Core.LevelCritical.toInt() -> "🚨 CRITICAL (DANGER)"
//                        verdict.level == Core.LevelWarning.toInt() -> "⚠️ WARNING (PRUDENCE)"
//                        else -> "✅ SAFE (SÛR)"
//                    }
//                    Text(
//                        text = label,
//                        style = MaterialTheme.typography.titleSmall,
//                        fontWeight = FontWeight.Bold
//                    )
//                    verdict.reasons.forEach { reason ->
//                        Text(text = "• $reason", style = MaterialTheme.typography.bodySmall)
//                    }
//                }
//            }
//        }
    }
}
@Composable
private fun PermissionRow(label: String, granted: Boolean) {
    Row(
        modifier = Modifier.fillMaxWidth(),
        horizontalArrangement = Arrangement.SpaceBetween
    ) {
        Text(text = label, style = MaterialTheme.typography.bodyMedium)
        Text(
            text = if (granted) "✅ Actif" else "⚠️ Requis",
            style = MaterialTheme.typography.labelMedium,
            fontWeight = FontWeight.SemiBold,
            color = if (granted) MaterialTheme.colorScheme.primary else MaterialTheme.colorScheme.error
        )
    }
}