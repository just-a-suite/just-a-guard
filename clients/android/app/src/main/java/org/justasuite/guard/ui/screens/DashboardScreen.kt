package org.justasuite.guard.ui.screens

import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import org.justasuite.guard.ThreatStats
import org.justasuite.guard.ui.theme.LocalGuardColors

@Composable
fun DashboardScreen(
    stats: ThreatStats,
    onResetStats: () -> Unit
) {
    val semantic = LocalGuardColors.current

    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(18.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp)
    ) {
        Text(
            text = "Tableau de bord",
            style = MaterialTheme.typography.headlineSmall,
            fontWeight = FontWeight.Bold
        )
        Text(
            text = "Compteurs locaux anonymes (aucun message n'est conservé).",
            style = MaterialTheme.typography.bodySmall,
            color = MaterialTheme.colorScheme.onSurfaceVariant
        )

        // Carte Critique
        StatCard(
            title = "Menaces critiques bloquées",
            subtitle = "Phishing avéré, domaines sosies, faux conseillers",
            count = stats.criticalCount,
            accentColor = semantic.criticalMain,
            containerColor = semantic.criticalContainer
        )

        // Carte Avertissement
        StatCard(
            title = "Avertissements de prudence",
            subtitle = "Liens raccourcis, sentiment d'urgence, rafales OTP",
            count = stats.warningCount,
            accentColor = semantic.warningMain,
            containerColor = semantic.warningContainer
        )

        // Carte Analyses Sûres
        StatCard(
            title = "Messages vérifiés sans risque",
            subtitle = "Analyzes locales légitimes (SAFE)",
            count = stats.safeCount,
            accentColor = semantic.safeMain,
            containerColor = semantic.safeContainer
        )

        // Barre de répartition globale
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
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    horizontalArrangement = Arrangement.SpaceBetween
                ) {
                    Text(
                        text = "Total analysé",
                        style = MaterialTheme.typography.titleSmall,
                        fontWeight = FontWeight.SemiBold
                    )
                    Text(
                        text = "${stats.totalAnalyzed}",
                        style = MaterialTheme.typography.titleSmall,
                        fontWeight = FontWeight.Bold,
                        color = MaterialTheme.colorScheme.primary
                    )
                }

                if (stats.totalAnalyzed > 0) {
                    val total = stats.totalAnalyzed.toFloat()
                    Row(
                        modifier = Modifier
                            .fillMaxWidth()
                            .height(10.dp)
                            .clip(RoundedCornerShape(5.dp))
                    ) {
                        if (stats.safeCount > 0) {
                            Box(
                                Modifier
                                    .weight(stats.safeCount / total)
                                    .fillMaxHeight()
                                    .background(semantic.safeMain)
                            )
                        }
                        if (stats.warningCount > 0) {
                            Box(
                                Modifier
                                    .weight(stats.warningCount / total)
                                    .fillMaxHeight()
                                    .background(semantic.warningMain)
                            )
                        }
                        if (stats.criticalCount > 0) {
                            Box(
                                Modifier
                                    .weight(stats.criticalCount / total)
                                    .fillMaxHeight()
                                    .background(semantic.criticalMain)
                            )
                        }
                    }
                }

                if (stats.totalAnalyzed > 0) {
                    OutlinedButton(
                        onClick = onResetStats,
                        modifier = Modifier.align(Alignment.End)
                    ) {
                        Text("Réinitialiser les compteurs")
                    }
                }
            }
        }
    }
}

@Composable
private fun StatCard(
    title: String,
    subtitle: String,
    count: Int,
    accentColor: Color,
    containerColor: Color
) {
    Card(
        modifier = Modifier.fillMaxWidth(),
        shape = RoundedCornerShape(16.dp),
        colors = CardDefaults.cardColors(containerColor = containerColor),
        border = BorderStroke(1.dp, accentColor.copy(alpha = 0.35f))
    ) {
        Row(
            modifier = Modifier
                .fillMaxWidth()
                .padding(16.dp),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.SpaceBetween
        ) {
            Column(modifier = Modifier.weight(1f)) {
                Text(
                    text = title,
                    style = MaterialTheme.typography.titleMedium,
                    fontWeight = FontWeight.SemiBold,
                    color = MaterialTheme.colorScheme.onSurface
                )
                Spacer(modifier = Modifier.height(2.dp))
                Text(
                    text = subtitle,
                    style = MaterialTheme.typography.bodySmall,
                    color = MaterialTheme.colorScheme.onSurfaceVariant
                )
            }
            Spacer(modifier = Modifier.width(12.dp))
            Text(
                text = "$count",
                style = MaterialTheme.typography.headlineMedium,
                fontWeight = FontWeight.Bold,
                color = accentColor
            )
        }
    }
}
