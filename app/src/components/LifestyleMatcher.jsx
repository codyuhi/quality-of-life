import React, { useMemo } from 'react';
import {
    MATCHER_CATEGORIES,
    IMPORTANCE_LABELS,
    DEFAULT_WEIGHTS,
    MATCHER_PRESETS,
    computeTopMatches,
} from '../utils/matcher';

export default function LifestyleMatcher({
    cities = [],
    loading = false,
    error = '',
    weights = DEFAULT_WEIGHTS,
    onChangeWeights,
    onSelectCity,
    onRetry,
}) {
    const topMatches = useMemo(
        () => computeTopMatches(cities, weights, 10),
        [cities, weights]
    );

    const handleSliderChange = (key, value) => {
        if (!onChangeWeights) return;
        onChangeWeights({
            ...weights,
            [key]: Number(value),
        });
    };

    const handleReset = () => {
        if (onChangeWeights) {
            onChangeWeights({ ...DEFAULT_WEIGHTS });
        }
    };

    const isPresetActive = (presetWeights) =>
        MATCHER_CATEGORIES.every((cat) => Number(weights[cat.key]) === Number(presetWeights[cat.key]));

    const getMatchBadgeClass = (pct) => {
        if (pct >= 75) return 'Matcher-Badge-High';
        if (pct >= 60) return 'Matcher-Badge-Mid';
        return 'Matcher-Badge-Low';
    };

    return (
        <section className="Lifestyle-Matcher" aria-label="Lifestyle Matcher">
            <div className="Matcher-Header glass-panel">
                <div className="Matcher-Header-Text">
                    <h2>
                        <i className="fa fa-sliders" aria-hidden="true"></i> Find Your Ideal City
                    </h2>
                    <p>
                        Set your priority (1–5) for each lifestyle category to dynamically re-rank all{' '}
                        <strong>{cities.length || 266}</strong> global cities.
                    </p>
                </div>
                <div className="Matcher-Presets" role="group" aria-label="Lifestyle presets">
                    {MATCHER_PRESETS.map((preset) => (
                        <button
                            key={preset.id}
                            type="button"
                            className={`Matcher-Preset-Btn ${isPresetActive(preset.weights) ? 'active' : ''}`}
                            onClick={() => onChangeWeights && onChangeWeights({ ...preset.weights })}
                        >
                            {preset.label}
                        </button>
                    ))}
                </div>
            </div>

            <div className="Matcher-Layout">
                <div className="Matcher-Controls glass-panel">
                    <div className="Matcher-Controls-Top">
                        <h3>Category Priorities</h3>
                        <button
                            type="button"
                            className="Matcher-Reset-Btn"
                            onClick={handleReset}
                        >
                            <i className="fa fa-undo" aria-hidden="true"></i> Reset
                        </button>
                    </div>

                    <div className="Matcher-Sliders-List">
                        {MATCHER_CATEGORIES.map((cat) => {
                            const val = Number(weights[cat.key]) || 3;
                            const inputId = `matcher-slider-${cat.key}`;
                            return (
                                <div key={cat.key} className="Matcher-Slider-Row">
                                    <div className="Matcher-Slider-Meta">
                                        <label htmlFor={inputId} className="Matcher-Slider-Label">
                                            <i className={`fa ${cat.icon}`} aria-hidden="true"></i>
                                            <span>{cat.label}</span>
                                        </label>
                                        <span className="Matcher-Slider-Value">
                                            <strong>{val}</strong>/5 · {IMPORTANCE_LABELS[val]}
                                        </span>
                                    </div>
                                    <p className="Matcher-Slider-Desc">{cat.description}</p>
                                    <input
                                        id={inputId}
                                        type="range"
                                        min="1"
                                        max="5"
                                        step="1"
                                        value={val}
                                        onChange={(e) => handleSliderChange(cat.key, e.target.value)}
                                        className="Matcher-Range-Input"
                                        aria-label={`${cat.label} importance`}
                                    />
                                    <div className="Matcher-Slider-Ticks" aria-hidden="true">
                                        <span>1</span>
                                        <span>2</span>
                                        <span>3</span>
                                        <span>4</span>
                                        <span>5</span>
                                    </div>
                                </div>
                            );
                        })}
                    </div>
                </div>

                <div className="Matcher-Results">
                    <div className="Matcher-Results-Header">
                        <h3>Top 10 Matching Cities</h3>
                        <span className="Matcher-Results-Count">
                            Evaluated {cities.length || 0} cities
                        </span>
                    </div>

                    {loading ? (
                        <div className="Cities-Loading-State glass-panel">
                            <i className="fa fa-spinner fa-spin" aria-hidden="true"></i>
                            <span>Loading city scores across all 266 cities...</span>
                        </div>
                    ) : error ? (
                        <div className="Matcher-Error-State glass-panel">
                            <p>{error}</p>
                            {onRetry && (
                                <button type="button" className="Matcher-Retry-Btn" onClick={onRetry}>
                                    <i className="fa fa-refresh" aria-hidden="true"></i> Retry
                                </button>
                            )}
                        </div>
                    ) : (
                        <ol className="Matcher-Leaderboard">
                            {topMatches.map((city) => {
                                const topCategories = MATCHER_CATEGORIES
                                    .map((cat) => ({
                                        label: cat.label,
                                        score: Number(city.scores?.[cat.key]) || 0,
                                        weight: Number(weights[cat.key]) || 3,
                                    }))
                                    .sort((a, b) => (b.score * b.weight) - (a.score * a.weight))
                                    .slice(0, 3);

                                const handleOpen = () => {
                                    if (onSelectCity) {
                                        onSelectCity(city);
                                    }
                                };

                                return (
                                    <li key={city.geoname_id} className="Matcher-Leaderboard-Item">
                                        <div
                                            className="Matcher-City-Card glass-panel"
                                            role="button"
                                            tabIndex={0}
                                            onClick={handleOpen}
                                            onKeyDown={(e) => {
                                                if (e.key === 'Enter' || e.key === ' ') {
                                                    e.preventDefault();
                                                    handleOpen();
                                                }
                                            }}
                                            aria-label={`Rank ${city.rank}: ${city.name}, ${city.country}, ${city.match_percentage.toFixed(1)}% match`}
                                        >
                                            <div className={`Matcher-Rank-Badge ${city.rank <= 3 ? `rank-${city.rank}` : ''}`}>
                                                #{city.rank}
                                            </div>

                                            <div className="Matcher-City-Main">
                                                <div className="Matcher-City-Title-Row">
                                                    <div>
                                                        <h4 className="Matcher-City-Name">{city.name}</h4>
                                                        <span className="Matcher-City-Location">
                                                            {city.country} · {city.continent}
                                                        </span>
                                                    </div>
                                                    <div className="Matcher-Score-Cluster">
                                                        <span className={`Matcher-Match-Badge ${getMatchBadgeClass(city.match_percentage)}`}>
                                                            {city.match_percentage.toFixed(1)}% Match
                                                        </span>
                                                        <span className="Matcher-Weighted-Score">
                                                            {city.weighted_score.toFixed(2)} / 10
                                                        </span>
                                                    </div>
                                                </div>

                                                <div className="Matcher-Strengths">
                                                    {topCategories.map((cat) => (
                                                        <span key={cat.label} className="Matcher-Strength-Pill">
                                                            {cat.label}: <strong>{cat.score.toFixed(1)}</strong>
                                                        </span>
                                                    ))}
                                                    <span className="Matcher-Card-Action">
                                                        Details <i className="fa fa-chevron-right" aria-hidden="true"></i>
                                                    </span>
                                                </div>
                                            </div>
                                        </div>
                                    </li>
                                );
                            })}
                        </ol>
                    )}
                </div>
            </div>
        </section>
    );
}
