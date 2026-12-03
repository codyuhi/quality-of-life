package online.codyuhi.qualityoflife

import online.codyuhi.qualityoflife.data.repository.CityRepository
import online.codyuhi.qualityoflife.domain.CityScoreSummary
import online.codyuhi.qualityoflife.domain.LifestyleMatcherEngine
import online.codyuhi.qualityoflife.domain.MatcherWeights
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class LifestyleMatcherEngineTest {
    private val zurich = CityScoreSummary(
        geonameId = 1,
        name = "Zurich",
        fullName = "Zurich, Switzerland",
        country = "Switzerland",
        continent = "Europe",
        population = 402762,
        urbanAreaSlug = "zurich-switzerland",
        teleportCityScore = 74.0,
        costOfLiving = 2.0,
        taxation = 6.5,
        safety = 9.2,
        healthcare = 9.5,
        outdoorsLeisure = 8.4,
        economy = 9.1,
        internetAccess = 8.8,
    )

    private val chiangMai = CityScoreSummary(
        geonameId = 2,
        name = "Chiang Mai",
        fullName = "Chiang Mai, Thailand",
        country = "Thailand",
        continent = "Asia",
        population = 127240,
        urbanAreaSlug = "chiang-mai-thailand",
        teleportCityScore = 56.0,
        costOfLiving = 9.8,
        taxation = 9.0,
        safety = 6.0,
        healthcare = 5.5,
        outdoorsLeisure = 6.5,
        economy = 3.5,
        internetAccess = 6.0,
    )

    @Test
    fun `budget weights rank high cost-of-living and taxation city first`() {
        val weights = MatcherWeights(
            costOfLiving = 5,
            taxation = 5,
            safety = 1,
            healthcare = 1,
            outdoorsLeisure = 1,
            economy = 1,
            internetAccess = 1,
        )
        val ranked = LifestyleMatcherEngine.computeTopMatches(listOf(zurich, chiangMai), weights, 10)
        assertEquals(2, ranked.size)
        assertEquals("Chiang Mai", ranked[0].city.name)
        assertEquals(1, ranked[0].rank)
        assertTrue(ranked[0].matchPercentage > ranked[1].matchPercentage)
    }

    @Test
    fun `safety and economy weights rank zurich first`() {
        val weights = MatcherWeights(
            costOfLiving = 1,
            taxation = 1,
            safety = 5,
            healthcare = 5,
            outdoorsLeisure = 4,
            economy = 5,
            internetAccess = 5,
        )
        val ranked = LifestyleMatcherEngine.computeTopMatches(listOf(zurich, chiangMai), weights, 10)
        assertEquals("Zurich", ranked[0].city.name)
        assertEquals(1, ranked[0].rank)
    }

    @Test
    fun `utah proximity distance puts portland closer than wroclaw`() {
        val utahLat = 40.7608
        val utahLon = -111.8910
        val portlandDist = CityRepository.calculateDistanceKm(utahLat, utahLon, 45.5167, -122.6667)
        val wroclawDist = CityRepository.calculateDistanceKm(utahLat, utahLon, 51.1079, 17.0385)
        assertTrue("Portland ($portlandDist km) must be closer than Wroclaw ($wroclawDist km)", portlandDist < wroclawDist)
    }
}
