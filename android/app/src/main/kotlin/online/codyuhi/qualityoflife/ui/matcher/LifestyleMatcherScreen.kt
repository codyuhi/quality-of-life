package online.codyuhi.qualityoflife.ui.matcher

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Button
import androidx.compose.material3.ButtonDefaults
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.FilterChip
import androidx.compose.material3.FilterChipDefaults
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.Slider
import androidx.compose.material3.SliderDefaults
import androidx.compose.material3.Text
import androidx.compose.material3.TextButton
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.hapticfeedback.HapticFeedbackType
import androidx.compose.ui.platform.LocalHapticFeedback
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.window.core.layout.WindowWidthSizeClass
import online.codyuhi.qualityoflife.domain.CityScoreSummary
import online.codyuhi.qualityoflife.domain.MatchedCity
import online.codyuhi.qualityoflife.domain.MatcherWeights
import online.codyuhi.qualityoflife.ui.components.CedarCard
import online.codyuhi.qualityoflife.ui.components.CedarPill
import online.codyuhi.qualityoflife.ui.components.LocalNetworkBanner
import online.codyuhi.qualityoflife.ui.components.Lucide
import online.codyuhi.qualityoflife.ui.components.OfflineBanner
import online.codyuhi.qualityoflife.ui.components.SablierBanner
import online.codyuhi.qualityoflife.ui.components.ThemeToggle
import online.codyuhi.qualityoflife.ui.theme.Cedar
import online.codyuhi.qualityoflife.ui.theme.CedarSerif
import online.codyuhi.qualityoflife.ui.theme.Mono
import java.util.Locale
import kotlin.math.roundToInt

private data class MatcherPreset(
    val label: String,
    val weights: MatcherWeights,
)

private val MATCHER_PRESETS = listOf(
    MatcherPreset("Balanced", MatcherWeights()),
    MatcherPreset("Remote Tech", MatcherWeights(2, 3, 4, 3, 3, 5, 5)),
    MatcherPreset("Budget Nomad", MatcherWeights(5, 5, 4, 3, 4, 2, 4)),
    MatcherPreset("Family & Safety", MatcherWeights(3, 3, 5, 5, 4, 4, 3)),
    MatcherPreset("Outdoor Explorer", MatcherWeights(3, 2, 4, 4, 5, 3, 3)),
)

private fun importanceLabel(value: Int): String = when (value) {
    1 -> "Low"
    2 -> "Mild"
    3 -> "Balanced"
    4 -> "High"
    else -> "Must-Have"
}

@Composable
fun LifestyleMatcherScreen(
    viewModel: LifestyleMatcherViewModel,
    windowWidthSizeClass: WindowWidthSizeClass,
    isDarkTheme: Boolean,
    onToggleTheme: () -> Unit,
    localNetworkGranted: Boolean,
    onRequestLocalNetwork: () -> Unit,
    onBackToExplore: () -> Unit,
    onSelectCity: (CityScoreSummary) -> Unit,
    modifier: Modifier = Modifier,
) {
    val state by viewModel.uiState.collectAsStateWithLifecycle()
    val isWideScreen = windowWidthSizeClass != WindowWidthSizeClass.COMPACT
    val haptics = LocalHapticFeedback.current

    Row(modifier = modifier.fillMaxSize().background(Cedar.colors.canvas)) {
        // Slim Icon Rail on Wide screens
        if (isWideScreen) {
            Column(
                modifier = Modifier
                    .width(72.dp)
                    .fillMaxHeight()
                    .background(Cedar.colors.surface)
                    .border(width = 1.dp, color = Cedar.colors.line, shape = RoundedCornerShape(0.dp))
                    .padding(vertical = 16.dp),
                horizontalAlignment = Alignment.CenterHorizontally,
                verticalArrangement = Arrangement.SpaceBetween,
            ) {
                Column(horizontalAlignment = Alignment.CenterHorizontally) {
                    Box(
                        modifier = Modifier
                            .size(44.dp)
                            .clip(RoundedCornerShape(8.dp))
                            .background(Cedar.colors.spruce),
                        contentAlignment = Alignment.Center,
                    ) {
                        Icon(
                            imageVector = Lucide.HeartPulse,
                            contentDescription = "Quality of Life",
                            tint = Cedar.colors.onSpruce,
                            modifier = Modifier.size(24.dp),
                        )
                    }
                    Spacer(Modifier.height(24.dp))
                    IconButton(
                        onClick = onBackToExplore,
                        modifier = Modifier
                            .size(44.dp)
                            .clip(CircleShape),
                    ) {
                        Icon(
                            imageVector = Lucide.Globe,
                            contentDescription = "Explore Cities",
                            tint = Cedar.colors.ink3,
                            modifier = Modifier.size(20.dp),
                        )
                    }
                    Spacer(Modifier.height(12.dp))
                    IconButton(
                        onClick = { },
                        modifier = Modifier
                            .size(44.dp)
                            .clip(CircleShape)
                            .background(Cedar.colors.hover),
                    ) {
                        Icon(
                            imageVector = Lucide.SlidersHorizontal,
                            contentDescription = "Lifestyle Matcher",
                            tint = Cedar.colors.brand,
                            modifier = Modifier.size(20.dp),
                        )
                    }
                }

                ThemeToggle(isDark = isDarkTheme, onToggle = onToggleTheme)
            }
        }

        Column(
            modifier = Modifier
                .weight(1f)
                .fillMaxHeight()
                .padding(horizontal = if (isWideScreen) 24.dp else 16.dp),
        ) {
            // Top Bar
            Row(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(top = 16.dp, bottom = 8.dp),
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.SpaceBetween,
            ) {
                Row(verticalAlignment = Alignment.CenterVertically) {
                    if (!isWideScreen) {
                        IconButton(onClick = onBackToExplore) {
                            Icon(
                                imageVector = Lucide.ArrowLeft,
                                contentDescription = "Back to Explore",
                                tint = Cedar.colors.ink,
                                modifier = Modifier.size(20.dp),
                            )
                        }
                    }
                    Text(
                        text = "Lifestyle Matcher",
                        fontFamily = CedarSerif,
                        fontWeight = FontWeight.Bold,
                        fontSize = if (isWideScreen) 26.sp else 22.sp,
                        color = Cedar.colors.ink,
                    )
                }

                Row(verticalAlignment = Alignment.CenterVertically) {
                    TextButton(onClick = { viewModel.resetWeights() }) {
                        Text("Reset", color = Cedar.colors.brand, fontWeight = FontWeight.SemiBold)
                    }
                    if (!isWideScreen) {
                        ThemeToggle(isDark = isDarkTheme, onToggle = onToggleTheme)
                    }
                }
            }

            // Banners
            if (!localNetworkGranted) {
                LocalNetworkBanner(
                    onRequestPermission = onRequestLocalNetwork,
                    modifier = Modifier.padding(bottom = 8.dp),
                )
            }
            if (!state.isOnline) {
                OfflineBanner(
                    onRetry = { viewModel.loadScores() },
                    modifier = Modifier.padding(bottom = 8.dp),
                )
            }
            if (state.isWakingUp) {
                SablierBanner(modifier = Modifier.padding(bottom = 8.dp))
            }

            // Preset Chips
            LazyRow(
                modifier = Modifier
                    .fillMaxWidth()
                    .padding(bottom = 10.dp),
                horizontalArrangement = Arrangement.spacedBy(8.dp),
            ) {
                items(MATCHER_PRESETS) { preset ->
                    val selected = state.weights == preset.weights
                    FilterChip(
                        selected = selected,
                        onClick = {
                            haptics.performHapticFeedback(HapticFeedbackType.LongPress)
                            viewModel.updateWeights(preset.weights)
                        },
                        label = { Text(preset.label, fontSize = 12.sp) },
                        colors = FilterChipDefaults.filterChipColors(
                            selectedContainerColor = Cedar.colors.spruce,
                            selectedLabelColor = Cedar.colors.onSpruce,
                        ),
                    )
                }
            }

            if (isWideScreen) {
                // Wide screen (Fold unfolded): Sliders column + wide Top 10 Leaderboard
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .weight(1f),
                    horizontalArrangement = Arrangement.spacedBy(20.dp),
                ) {
                    LazyColumn(
                        modifier = Modifier
                            .width(280.dp)
                            .fillMaxHeight(),
                        contentPadding = PaddingValues(bottom = 24.dp),
                        verticalArrangement = Arrangement.spacedBy(8.dp),
                    ) {
                        item {
                            MatcherSlidersCard(
                                weights = state.weights,
                                onChange = { viewModel.updateWeights(it) },
                            )
                        }
                    }

                    MatcherLeaderboardSection(
                        state = state,
                        onRetry = { viewModel.loadScores() },
                        onSelectCity = {
                            haptics.performHapticFeedback(HapticFeedbackType.LongPress)
                            onSelectCity(it)
                        },
                        modifier = Modifier
                            .weight(1f)
                            .fillMaxHeight(),
                    )
                }
            } else {
                // Compact screen: Single scrolling list with sliders then Top 10
                LazyColumn(
                    modifier = Modifier
                        .fillMaxWidth()
                        .weight(1f),
                    contentPadding = PaddingValues(bottom = 24.dp),
                    verticalArrangement = Arrangement.spacedBy(10.dp),
                ) {
                    item {
                        MatcherSlidersCard(
                            weights = state.weights,
                            onChange = { viewModel.updateWeights(it) },
                        )
                    }

                    item {
                        Row(
                            modifier = Modifier
                                .fillMaxWidth()
                                .padding(top = 6.dp),
                            horizontalArrangement = Arrangement.SpaceBetween,
                            verticalAlignment = Alignment.CenterVertically,
                        ) {
                            Text(
                                text = "Top 10 Matching Cities",
                                fontFamily = CedarSerif,
                                fontWeight = FontWeight.Bold,
                                fontSize = 18.sp,
                                color = Cedar.colors.ink,
                            )
                            Text(
                                text = "${state.totalEvaluated} evaluated",
                                fontSize = 12.sp,
                                style = Mono,
                                color = Cedar.colors.ink3,
                            )
                        }
                    }

                    if (state.isLoading) {
                        item {
                            Box(
                                modifier = Modifier
                                    .fillMaxWidth()
                                    .padding(32.dp),
                                contentAlignment = Alignment.Center,
                            ) {
                                CircularProgressIndicator(color = Cedar.colors.brand)
                            }
                        }
                    } else if (state.error != null) {
                        item {
                            CedarCard {
                                Text(state.error ?: "Error loading scores", color = Cedar.colors.ink2, fontSize = 14.sp)
                                Spacer(Modifier.height(8.dp))
                                Button(
                                    onClick = { viewModel.loadScores() },
                                    colors = ButtonDefaults.buttonColors(containerColor = Cedar.colors.spruce),
                                ) {
                                    Text("Retry", color = Cedar.colors.onSpruce)
                                }
                            }
                        }
                    } else {
                        items(state.matches, key = { it.city.geonameId }) { matched ->
                            MatchedCityCard(
                                matched = matched,
                                onClick = {
                                    haptics.performHapticFeedback(HapticFeedbackType.LongPress)
                                    onSelectCity(matched.city)
                                },
                            )
                        }
                    }
                }
            }
        }
    }
}

@Composable
private fun MatcherLeaderboardSection(
    state: MatcherUiState,
    onRetry: () -> Unit,
    onSelectCity: (CityScoreSummary) -> Unit,
    modifier: Modifier = Modifier,
) {
    LazyColumn(
        modifier = modifier,
        contentPadding = PaddingValues(bottom = 24.dp),
        verticalArrangement = Arrangement.spacedBy(10.dp),
    ) {
        item {
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.SpaceBetween,
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    text = "Top 10 Matching Cities",
                    fontFamily = CedarSerif,
                    fontWeight = FontWeight.Bold,
                    fontSize = 19.sp,
                    color = Cedar.colors.ink,
                )
                Text(
                    text = "Evaluated ${state.totalEvaluated} cities",
                    fontSize = 12.sp,
                    style = Mono,
                    color = Cedar.colors.ink3,
                )
            }
        }

        if (state.isLoading) {
            item {
                Box(
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(32.dp),
                    contentAlignment = Alignment.Center,
                ) {
                    CircularProgressIndicator(color = Cedar.colors.brand)
                }
            }
        } else if (state.error != null) {
            item {
                CedarCard {
                    Text(state.error, color = Cedar.colors.ink2, fontSize = 14.sp)
                    Spacer(Modifier.height(8.dp))
                    Button(
                        onClick = onRetry,
                        colors = ButtonDefaults.buttonColors(containerColor = Cedar.colors.spruce),
                    ) {
                        Text("Retry", color = Cedar.colors.onSpruce)
                    }
                }
            }
        } else {
            items(state.matches, key = { it.city.geonameId }) { matched ->
                MatchedCityCard(
                    matched = matched,
                    onClick = { onSelectCity(matched.city) },
                )
            }
        }
    }
}

@Composable
private fun MatcherSlidersCard(
    weights: MatcherWeights,
    onChange: (MatcherWeights) -> Unit,
) {
    CedarCard {
        Text(
            text = "Category Priorities (1–5)",
            fontFamily = CedarSerif,
            fontWeight = FontWeight.SemiBold,
            fontSize = 16.sp,
            color = Cedar.colors.ink,
        )
        Spacer(Modifier.height(8.dp))

        PrioritySliderRow("Cost of Living", weights.costOfLiving) {
            onChange(weights.copy(costOfLiving = it))
        }
        PrioritySliderRow("Taxation", weights.taxation) {
            onChange(weights.copy(taxation = it))
        }
        PrioritySliderRow("Safety", weights.safety) {
            onChange(weights.copy(safety = it))
        }
        PrioritySliderRow("Healthcare", weights.healthcare) {
            onChange(weights.copy(healthcare = it))
        }
        PrioritySliderRow("Outdoors & Leisure", weights.outdoorsLeisure) {
            onChange(weights.copy(outdoorsLeisure = it))
        }
        PrioritySliderRow("Economy", weights.economy) {
            onChange(weights.copy(economy = it))
        }
        PrioritySliderRow("Internet Access", weights.internetAccess) {
            onChange(weights.copy(internetAccess = it))
        }
    }
}

@Composable
private fun PrioritySliderRow(
    label: String,
    value: Int,
    onValueChange: (Int) -> Unit,
) {
    Column(modifier = Modifier.fillMaxWidth().padding(vertical = 2.dp)) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            horizontalArrangement = Arrangement.SpaceBetween,
            verticalAlignment = Alignment.CenterVertically,
        ) {
            Text(
                text = label,
                fontSize = 13.sp,
                fontWeight = FontWeight.SemiBold,
                color = Cedar.colors.ink,
            )
            Text(
                text = "$value/5 · ${importanceLabel(value)}",
                fontSize = 11.sp,
                style = Mono,
                color = Cedar.colors.brand,
            )
        }
        Slider(
            value = value.toFloat(),
            onValueChange = { onValueChange(it.roundToInt().coerceIn(1, 5)) },
            valueRange = 1f..5f,
            steps = 3,
            colors = SliderDefaults.colors(
                thumbColor = Cedar.colors.spruce,
                activeTrackColor = Cedar.colors.spruce,
                inactiveTrackColor = Cedar.colors.line,
            ),
        )
    }
}

@Composable
private fun MatchedCityCard(
    matched: MatchedCity,
    onClick: () -> Unit,
) {
    val pctColor = when {
        matched.matchPercentage >= 75.0 -> Cedar.colors.scoreHigh
        matched.matchPercentage >= 60.0 -> Cedar.colors.scoreMid
        else -> Cedar.colors.scoreLow
    }

    CedarCard(
        accent = Cedar.colors.brand,
        onClick = onClick,
    ) {
        Row(
            modifier = Modifier.fillMaxWidth(),
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            Box(
                modifier = Modifier
                    .size(36.dp)
                    .clip(RoundedCornerShape(6.dp))
                    .background(if (matched.rank == 1) Cedar.colors.spruce else Cedar.colors.inset)
                    .border(1.dp, Cedar.colors.line, RoundedCornerShape(6.dp)),
                contentAlignment = Alignment.Center,
            ) {
                Text(
                    text = "#${matched.rank}",
                    fontSize = 13.sp,
                    fontWeight = FontWeight.Bold,
                    style = Mono,
                    color = if (matched.rank == 1) Cedar.colors.onSpruce else Cedar.colors.ink2,
                )
            }

            Column(modifier = Modifier.weight(1f)) {
                Text(
                    text = matched.city.name,
                    fontFamily = CedarSerif,
                    fontWeight = FontWeight.SemiBold,
                    fontSize = 17.sp,
                    color = Cedar.colors.ink,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
                Text(
                    text = "${matched.city.country} · ${matched.city.continent}",
                    fontSize = 12.sp,
                    color = Cedar.colors.ink3,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis,
                )
            }

            Column(horizontalAlignment = Alignment.End) {
                CedarPill(
                    text = String.format(Locale.US, "%.1f%% Match", matched.matchPercentage),
                    color = pctColor.copy(alpha = 0.16f),
                    textColor = pctColor,
                )
                Spacer(Modifier.height(2.dp))
                Text(
                    text = String.format(Locale.US, "%.2f / 10", matched.weightedScore),
                    fontSize = 11.sp,
                    style = Mono,
                    color = Cedar.colors.ink3,
                )
            }
        }
    }
}
