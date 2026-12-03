package online.codyuhi.qualityoflife.ui.matcher

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.launch
import online.codyuhi.qualityoflife.di.AppContainer
import online.codyuhi.qualityoflife.domain.CityScoreSummary
import online.codyuhi.qualityoflife.domain.LifestyleMatcherEngine
import online.codyuhi.qualityoflife.domain.MatchedCity
import online.codyuhi.qualityoflife.domain.MatcherWeights

data class MatcherUiState(
    val weights: MatcherWeights = MatcherWeights(),
    val matches: List<MatchedCity> = emptyList(),
    val totalEvaluated: Int = 0,
    val isLoading: Boolean = true,
    val error: String? = null,
    val isOnline: Boolean = true,
    val isWakingUp: Boolean = false,
)

class LifestyleMatcherViewModel(private val container: AppContainer) : ViewModel() {
    private val _weights = MutableStateFlow(MatcherWeights())
    private val _allCities = MutableStateFlow<List<CityScoreSummary>>(emptyList())
    private val _isLoading = MutableStateFlow(true)
    private val _error = MutableStateFlow<String?>(null)

    private val statusFlow = combine(
        container.isOnline,
        container.cityRepository.isWakingUp,
    ) { online, wakingUp ->
        Pair(online, wakingUp)
    }

    val uiState: StateFlow<MatcherUiState> = combine(
        _weights,
        _allCities,
        _isLoading,
        _error,
        statusFlow,
    ) { weights, cities, loading, error, (online, wakingUp) ->
        MatcherUiState(
            weights = weights,
            matches = LifestyleMatcherEngine.computeTopMatches(cities, weights, limit = 10),
            totalEvaluated = cities.size,
            isLoading = loading,
            error = error,
            isOnline = online,
            isWakingUp = wakingUp,
        )
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5000), MatcherUiState())

    init {
        loadScores()
    }

    fun loadScores() {
        viewModelScope.launch {
            _isLoading.value = true
            _error.value = null
            val cities = container.cityRepository.getAllCityScores()
            if (cities.isEmpty()) {
                _error.value = "Could not load city scores. Check your connection and retry."
            } else {
                _allCities.value = cities
            }
            _isLoading.value = false
        }
    }

    fun updateWeights(weights: MatcherWeights) {
        _weights.value = weights
    }

    fun resetWeights() {
        _weights.value = MatcherWeights()
    }
}
