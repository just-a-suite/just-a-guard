package org.justasuite.guard.ui.theme

import androidx.compose.foundation.isSystemInDarkTheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.Immutable
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color

// --- Palette extraite du logo just-a-guard ---
val GuardForestDark   = Color(0xFF165B33) // Quadrant haut-droite
val GuardEmerald      = Color(0xFF177E4E) // Quadrant haut-gauche
val GuardMintSoft     = Color(0xFF88C7A1) // Quadrant bas-gauche
val GuardSage         = Color(0xFF89AB8E) // Quadrant bas-droite

// Surfaces neutres teintées sauge (mode clair)
val SurfaceLightBg    = Color(0xFFF4F8F5)
val SurfaceLightCard  = Color(0xFFFFFFFF)
val SurfaceLightRail  = Color(0xFFEAF1EC)
val BorderLight       = Color(0xFFD5E2DA)

// Surfaces neutres ardoise-forêt (mode sombre)
val SurfaceDarkBg     = Color(0xFF0E1512)
val SurfaceDarkCard   = Color(0xFF16211C)
val SurfaceDarkRail   = Color(0xFF121B17)
val BorderDark        = Color(0xFF263830)

@Immutable
data class GuardSemanticColors(
    val safeMain: Color,
    val safeContainer: Color,
    val warningMain: Color,
    val warningContainer: Color,
    val criticalMain: Color,
    val criticalContainer: Color,
    val cardBorder: Color,
    val railBackground: Color
)

val LightSemanticColors = GuardSemanticColors(
    safeMain = GuardEmerald,
    safeContainer = Color(0xFFE1F3E8),
    warningMain = Color(0xFFD97706),
    warningContainer = Color(0xFFFEF3C7),
    criticalMain = Color(0xFFDC2626),
    criticalContainer = Color(0xFFFEE2E2),
    cardBorder = BorderLight,
    railBackground = SurfaceLightRail
)

val DarkSemanticColors = GuardSemanticColors(
    safeMain = GuardMintSoft,
    safeContainer = Color(0xFF143826),
    warningMain = Color(0xFFFBBF24),
    warningContainer = Color(0xFF3D2808),
    criticalMain = Color(0xFFF87171),
    criticalContainer = Color(0xFF421414),
    cardBorder = BorderDark,
    railBackground = SurfaceDarkRail
)

val LocalGuardColors = staticCompositionLocalOf { LightSemanticColors }

private val LightColorScheme = lightColorScheme(
    primary = GuardForestDark,
    onPrimary = Color.White,
    primaryContainer = Color(0xFFD6EFE0),
    onPrimaryContainer = Color(0xFF0A361D),
    secondary = GuardEmerald,
    onSecondary = Color.White,
    secondaryContainer = Color(0xFFE3F1E8),
    onSecondaryContainer = Color(0xFF113B24),
    tertiary = GuardSage,
    background = SurfaceLightBg,
    onBackground = Color(0xFF111C16),
    surface = SurfaceLightCard,
    onSurface = Color(0xFF111C16),
    surfaceVariant = Color(0xFFE5EFE9),
    onSurfaceVariant = Color(0xFF42544A),
    outline = GuardSage,
    outlineVariant = BorderLight,
    error = Color(0xFFDC2626),
    errorContainer = Color(0xFFFEE2E2)
)

private val DarkColorScheme = darkColorScheme(
    primary = GuardMintSoft,
    onPrimary = Color(0xFF09331B),
    primaryContainer = GuardForestDark,
    onPrimaryContainer = Color(0xFFD6EFE0),
    secondary = GuardSage,
    onSecondary = Color(0xFF0E2B1A),
    secondaryContainer = Color(0xFF1C3527),
    onSecondaryContainer = Color(0xFFD2E8DA),
    tertiary = GuardEmerald,
    background = SurfaceDarkBg,
    onBackground = Color(0xFFE4ECE7),
    surface = SurfaceDarkCard,
    onSurface = Color(0xFFE4ECE7),
    surfaceVariant = Color(0xFF1E2D26),
    onSurfaceVariant = Color(0xFFA7B8AE),
    outline = GuardSage,
    outlineVariant = BorderDark,
    error = Color(0xFFF87171),
    errorContainer = Color(0xFF421414)
)

@Composable
fun JustAGuardTheme(
    darkTheme: Boolean = isSystemInDarkTheme(),
    content: @Composable () -> Unit
) {
    val colorScheme = if (darkTheme) DarkColorScheme else LightColorScheme
    val semanticColors = if (darkTheme) DarkSemanticColors else LightSemanticColors

    CompositionLocalProvider(LocalGuardColors provides semanticColors) {
        MaterialTheme(
            colorScheme = colorScheme,
            content = content
        )
    }
}
