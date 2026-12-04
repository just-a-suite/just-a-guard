package org.justasuite.guard

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.foundation.layout.*
import androidx.compose.material3.*
import androidx.compose.runtime.*
import androidx.compose.ui.Modifier
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.launch
import kotlinx.coroutines.withContext

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        // Initialise immédiatement le moteur Go au démarrage
        val guard = GuardManager.getInstance(this)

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
    val scope = rememberCoroutineScope()

    var rulesVersion by remember { mutableStateOf(initialRulesVersion) }
    var statusMessage by remember { mutableStateOf("Bouclier local prêt (100 % hors-ligne).") }
    var testInput by remember { mutableStateOf("Renouvelez votre carte vitale : https://ameli-carte-vitale.fr") }
    var testResult by remember { mutableStateOf("") }
    var isSyncing by remember { mutableStateOf(false) }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .padding(20.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        Text(
            text = "🛡️ just-a-guard",
            style = MaterialTheme.typography.headlineMedium,
            fontWeight = FontWeight.Bold
        )

        Card(modifier = Modifier.fillMaxWidth()) {
            Column(
                modifier = Modifier.padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                Text(text = "Règles actives : v$rulesVersion", fontWeight = FontWeight.SemiBold)
                Text(text = statusMessage, style = MaterialTheme.typography.bodyMedium)

                Button(
                    enabled = !isSyncing,
                    onClick = {
                        isSyncing = true
                        statusMessage = "Synchronisation en cours..."
                        scope.launch {
                            val result = withContext(Dispatchers.IO) {
                                runCatching {
                                    GuardManager.getInstance(context).syncDefinitions(15)
                                }
                            }
                            result.onSuccess { newVersion ->
                                rulesVersion = newVersion
                                statusMessage = "✅ Définitions à jour (v$newVersion)"
                            }.onFailure { err ->
                                statusMessage = "❌ Échec : ${err.message}"
                            }
                            isSyncing = false
                        }
                    }
                ) {
                    Text(if (isSyncing) "Mise à jour..." else "Mettre à jour les règles")
                }
            }
        }

        OutlinedTextField(
            value = testInput,
            onValueChange = { testInput = it },
            label = { Text("Tester un SMS suspect (local)") },
            modifier = Modifier.fillMaxWidth()
        )

        Button(
            onClick = {
                val verdict = GuardManager.analyzeMessage(context, "0612345678", testInput)
                val label = when (verdict.level) {
                    2L -> "🚨 CRITICAL (DANGER)"
                    1L -> "⚠️ WARNING (PRUDENCE)"
                    else -> "✅ SAFE (SÛR)"
                }
                testResult = "$label\n${verdict.reasonsJoined}"
            }
        ) {
            Text("Analyser le message")
        }

        if (testResult.isNotEmpty()) {
            Text(text = testResult, style = MaterialTheme.typography.bodyLarge)
        }
    }
}
