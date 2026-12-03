export const MATCHER_CATEGORIES = [
    { key: 'cost_of_living', label: 'Cost of Living', icon: 'fa-dollar', description: 'Everyday affordability & consumer prices' },
    { key: 'taxation', label: 'Taxation', icon: 'fa-percent', description: 'Favorable income & business tax rates' },
    { key: 'safety', label: 'Safety', icon: 'fa-shield', description: 'Low crime & personal security' },
    { key: 'healthcare', label: 'Healthcare', icon: 'fa-medkit', description: 'Medical quality & access to care' },
    { key: 'outdoors_leisure', label: 'Outdoors & Leisure', icon: 'fa-tree', description: 'Parks, nature, recreation & culture' },
    { key: 'economy', label: 'Economy', icon: 'fa-line-chart', description: 'Job market, GDP & economic stability' },
    { key: 'internet_access', label: 'Internet Access', icon: 'fa-wifi', description: 'Broadband speed & connectivity' },
];

export const IMPORTANCE_LABELS = {
    1: 'Low',
    2: 'Mild',
    3: 'Balanced',
    4: 'High',
    5: 'Must-Have',
};

export const DEFAULT_WEIGHTS = {
    cost_of_living: 3,
    taxation: 3,
    safety: 3,
    healthcare: 3,
    outdoors_leisure: 3,
    economy: 3,
    internet_access: 3,
};

export const MATCHER_PRESETS = [
    {
        id: 'balanced',
        label: 'Balanced',
        weights: { ...DEFAULT_WEIGHTS },
    },
    {
        id: 'remote-tech',
        label: 'Remote Tech',
        weights: {
            cost_of_living: 2,
            taxation: 3,
            safety: 4,
            healthcare: 3,
            outdoors_leisure: 3,
            economy: 5,
            internet_access: 5,
        },
    },
    {
        id: 'budget-nomad',
        label: 'Budget Nomad',
        weights: {
            cost_of_living: 5,
            taxation: 5,
            safety: 4,
            healthcare: 3,
            outdoors_leisure: 4,
            economy: 2,
            internet_access: 4,
        },
    },
    {
        id: 'family-safety',
        label: 'Family & Safety',
        weights: {
            cost_of_living: 3,
            taxation: 3,
            safety: 5,
            healthcare: 5,
            outdoors_leisure: 4,
            economy: 4,
            internet_access: 3,
        },
    },
    {
        id: 'outdoor-explorer',
        label: 'Outdoor Explorer',
        weights: {
            cost_of_living: 3,
            taxation: 2,
            safety: 4,
            healthcare: 4,
            outdoors_leisure: 5,
            economy: 3,
            internet_access: 3,
        },
    },
];

export function computeTopMatches(cities, weights, limit = 10) {
    if (!Array.isArray(cities) || cities.length === 0) {
        return [];
    }

    const totalWeight = MATCHER_CATEGORIES.reduce(
        (sum, cat) => sum + (Number(weights?.[cat.key]) || 3),
        0
    );

    if (totalWeight <= 0) {
        return [];
    }

    const ranked = cities.map((city) => {
        const scores = city.scores || {};
        let weightedSum = 0;
        for (const cat of MATCHER_CATEGORIES) {
            const w = Number(weights?.[cat.key]) || 3;
            const s = Number(scores[cat.key]) || 0;
            weightedSum += s * w;
        }
        const weightedScore = Math.round((weightedSum / totalWeight) * 100) / 100;
        const matchPercentage = Math.round(weightedScore * 100) / 10;

        return {
            ...city,
            weighted_score: weightedScore,
            match_percentage: matchPercentage,
        };
    });

    ranked.sort((a, b) => {
        if (b.weighted_score !== a.weighted_score) {
            return b.weighted_score - a.weighted_score;
        }
        if ((b.teleport_city_score || 0) !== (a.teleport_city_score || 0)) {
            return (b.teleport_city_score || 0) - (a.teleport_city_score || 0);
        }
        return (a.name || '').localeCompare(b.name || '');
    });

    return ranked.slice(0, limit).map((city, idx) => ({
        ...city,
        rank: idx + 1,
    }));
}
