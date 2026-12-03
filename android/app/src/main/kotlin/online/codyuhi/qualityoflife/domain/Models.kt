package online.codyuhi.qualityoflife.domain

import kotlinx.serialization.Serializable

@Serializable
data class City(
    val geonameId: Int,
    val name: String,
    val fullName: String,
    val country: String,
    val continent: String,
    val population: Int,
    val latitude: Double,
    val longitude: Double,
    val urbanAreaSlug: String,
    val distanceKm: Double? = null,
)

@Serializable
data class CityDetails(
    val geonameId: Int,
    val name: String,
    val fullName: String,
    val country: String,
    val timezone: String,
    val urbanAreaSlug: String?,
    val urbanAreaName: String?,
    val latitude: Double,
    val longitude: Double,
    val population: Int,
)

@Serializable
data class ScoreCategory(
    val name: String,
    val color: String,
    val score: Float,
)

@Serializable
data class ScoresData(
    val urbanAreaSlug: String,
    val categories: List<ScoreCategory>,
    val summary: String,
    val teleportCityScore: Float,
)

@Serializable
data class StatItem(
    val id: String,
    val label: String,
    val type: String,
    val value: String,
)

@Serializable
data class StatCategory(
    val id: String,
    val label: String,
    val data: List<StatItem>,
)

@Serializable
data class UrbanAreaDetails(
    val urbanAreaSlug: String,
    val categories: List<StatCategory>,
)

@Serializable
data class CityImage(
    val urbanAreaSlug: String,
    val mobileUrl: String?,
    val webUrl: String?,
    val photographer: String?,
    val source: String?,
)

enum class ThemeMode { System, Light, Dark }

enum class CitySortMode { Distance, Population, Alphabetical }

@Serializable
data class MatcherWeights(
    val costOfLiving: Int = 3,
    val taxation: Int = 3,
    val safety: Int = 3,
    val healthcare: Int = 3,
    val outdoorsLeisure: Int = 3,
    val economy: Int = 3,
    val internetAccess: Int = 3,
)

@Serializable
data class CityScoreSummary(
    val geonameId: Int,
    val name: String,
    val fullName: String,
    val country: String,
    val continent: String,
    val population: Int,
    val urbanAreaSlug: String,
    val teleportCityScore: Double,
    val costOfLiving: Double,
    val taxation: Double,
    val safety: Double,
    val healthcare: Double,
    val outdoorsLeisure: Double,
    val economy: Double,
    val internetAccess: Double,
)

data class MatchedCity(
    val rank: Int,
    val city: CityScoreSummary,
    val weightedScore: Double,
    val matchPercentage: Double,
)

object LifestyleMatcherEngine {
    fun computeTopMatches(
        cities: List<CityScoreSummary>,
        weights: MatcherWeights,
        limit: Int = 10,
    ): List<MatchedCity> {
        if (cities.isEmpty()) return emptyList()
        val totalWeight = (
            weights.costOfLiving +
                weights.taxation +
                weights.safety +
                weights.healthcare +
                weights.outdoorsLeisure +
                weights.economy +
                weights.internetAccess
            ).toDouble()
        if (totalWeight <= 0.0) return emptyList()

        return cities.map { c ->
            val weighted = (
                c.costOfLiving * weights.costOfLiving +
                    c.taxation * weights.taxation +
                    c.safety * weights.safety +
                    c.healthcare * weights.healthcare +
                    c.outdoorsLeisure * weights.outdoorsLeisure +
                    c.economy * weights.economy +
                    c.internetAccess * weights.internetAccess
                ) / totalWeight
            val roundedScore = kotlin.math.round(weighted * 100.0) / 100.0
            val matchPct = kotlin.math.round(weighted * 100.0) / 10.0
            Triple(c, roundedScore, matchPct)
        }.sortedWith(
            compareByDescending<Triple<CityScoreSummary, Double, Double>> { it.second }
                .thenByDescending { it.first.teleportCityScore }
                .thenBy { it.first.name }
        ).take(limit).mapIndexed { index, (city, score, pct) ->
            MatchedCity(
                rank = index + 1,
                city = city,
                weightedScore = score,
                matchPercentage = pct,
            )
        }
    }
}
