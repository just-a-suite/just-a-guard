package org.justasuite.guard.ui.screens

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.CheckCircle
import androidx.compose.material.icons.rounded.Error
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.Shield
import androidx.compose.material.icons.rounded.Warning
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import org.justasuite.guard.GuardUiState
import org.justasuite.guard.ShieldHealth
import org.justasuite.guard.ui.theme.GuardEmerald
import org.justasuite.guard.ui.theme.GuardForestDark
import org.justasuite.guard.ui.theme.LocalGuardColors

@Composable
fun HomeScreen(
    state: GuardUiState,
    onGoToTools: () -> Unit,
    onGoToAlerts: () -> Unit
) {
    val semantic = LocalGuardColors.current

    val (statusTitle, statusSubtitle, badgeColor, containerBg, statusIcon) = when (state.shieldHealth) {
        ShieldHealth.PROTECTED -> Tuple5(
            "Bouclier actif",
            "Votre appareil est protégé 100 % hors-ligne contre le phishing et les faux conseillers.",
            semantic.safeMain,
            semantic.safeContainer,
            Icons.Rounded.CheckCircle
        )
        ShieldHealth.PARTIAL -> Tuple5(
            "Protection partielle",
            "L'analyse des messages fonctionne, mais certaines autorisations manquent pour une protection complète.",
            semantic.warningMain,
            semantic.warningContainer,
            Icons.Rounded.Warning
        )
        ShieldHealth.DISABLED -> Tuple5(
            "Protection inactive",
            "Autorisez l'accès aux SMS ou aux notifications dans Outils pour activer le garde-fou.",
            semantic.criticalMain,
            semantic.criticalContainer,
            Icons.Rounded.Error
        )
    }

    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(18.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        // En-tête identité just-a-guard
        Row(
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(10.dp)
        ) {
            Box(
                modifier = Modifier
                    .size(38.dp)
                    .clip(RoundedCornerShape(10.dp))
                    .background(
                        Brush.linearGradient(listOf(GuardEmerald, GuardForestDark))
                    ),
                contentAlignment = Alignment.Center
            ) {
                Icon(
                    imageVector = Icons.Rounded.Shield,
                    contentDescription = null,
                    tint = Color.White,
                    modifier = Modifier.size(22.dp)
                )
            }
            Column {
                Text(
                    text = "just-a-guard",
                    style = MaterialTheme.typography.titleLarge,
                    fontWeight = FontWeight.Bold,
                    color = MaterialTheme.colorScheme.onBackground
                )
                Text(
                    text = "Garde-fou local & privé",
                    style = MaterialTheme.typography.labelMedium,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
        }

        // Carte centrale d'état du bouclier (Vert / Orange / Rouge)
        Card(
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(20.dp),
            colors = CardDefaults.cardColors(containerColor = containerBg),
            border = BorderStroke(1.5.dp, badgeColor.copy(alpha = 0.45f))
        ) {
            Column(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(20.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.spacedBy(12.dp)
            ) {
                Box(
                    modifier = Modifier
                        .size(72.dp)
                        .clip(CircleShape)
                        .background(badgeColor.copy(alpha = 0.16f)),
                    contentAlignment = Alignment.Center
                ) {
                    Icon(
                        imageVector = statusIcon,
                        contentDescription = statusTitle,
                        tint = badgeColor,
                        modifier = Modifier.size(42.dp)
                    )
                }

                Text(
                    text = statusTitle,
                    style = MaterialTheme.typography.headlineSmall,
                    fontWeight = FontWeight.Bold,
                    color = badgeColor,
                    textAlign = TextAlign.Center
                )

                Text(
                    text = statusSubtitle,
                    style = MaterialTheme.typography.bodyMedium,
                    color = MaterialTheme.colorScheme.onSurface,
                    textAlign = TextAlign.Center
                )

                if (state.shieldHealth != ShieldHealth.PROTECTED) {
                    Button(
                        onClick = onGoToTools,
                        colors = ButtonDefaults.buttonColors(containerColor = badgeColor)
                    ) {
                        Text("Configurer dans Outils", color = Color.White)
                    }
                }
            }
        }

        // Raccourci si des alertes non lues existent
        if (state.unreadAlertsCount > 0) {
            Card(
                onClick = onGoToAlerts,
                modifier = Modifier.fillMaxWidth(),
                shape = RoundedCornerShape(14.dp),
                colors = CardDefaults.cardColors(containerColor = semantic.criticalContainer),
                border = BorderStroke(1.dp, semantic.criticalMain.copy(alpha = 0.5f))
            ) {
                Row(
                    modifier = Modifier.padding(14.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(12.dp)
                ) {
                    Icon(
                        imageVector = Icons.Rounded.Warning,
                        contentDescription = null,
                        tint = semantic.criticalMain
                    )
                    Text(
                        text = "${state.unreadAlertsCount} alerte(s) récente(s) à consulter →",
                        style = MaterialTheme.typography.bodyMedium,
                        fontWeight = FontWeight.SemiBold,
                        color = semantic.criticalMain
                    )
                }
            }
        }

        // Carte Vie Privée & Base active
        Card(
            modifier = Modifier.fillMaxWidth(),
            shape = RoundedCornerShape(16.dp),
            colors = CardDefaults.cardColors(containerColor = MaterialTheme.colorScheme.surface),
            border = BorderStroke(1.dp, semantic.cardBorder)
        ) {
            Column(
                modifier = Modifier.padding(16.dp),
                verticalArrangement = Arrangement.spacedBy(8.dp)
            ) {
                Row(
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(8.dp)
                ) {
                    Icon(
                        imageVector = Icons.Rounded.Lock,
                        contentDescription = null,
                        tint = MaterialTheme.colorScheme.primary,
                        modifier = Modifier.size(18.dp)
                    )
                    Text(
                        text = "Confidentialité garantie",
                        style = MaterialTheme.typography.titleSmall,
                        fontWeight = FontWeight.SemiBold
                    )
                }
                Text(
                    text = "Vos SMS, appels et notifications sont analysés uniquement en mémoire vive. Aucune donnée personnelle ne quitte ce téléphone.",
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
                HorizontalDivider(color = semantic.cardBorder)
                Text(
                    text = "Définitions actives : v${state.rulesVersion}",
                    style = MaterialTheme.typography.labelMedium,
                    fontWeight = FontWeight.SemiBold,
                    color = MaterialTheme.colorScheme.primary
                )
            }
        }
    }
}

private data class Tuple5<A, B, C, D, E>(val first: A, val second: B, val third: C, val fourth: D, val fifth: E)
