import React from 'react';
import { render, screen, fireEvent } from '@testing-library/react';
import { describe, it, expect, vi } from 'vitest';
import LifestyleMatcher from './LifestyleMatcher';
import { DEFAULT_WEIGHTS, computeTopMatches } from '../utils/matcher';

const mockCities = [
    {
        geoname_id: 1,
        name: 'Zurich',
        full_name: 'Zurich, Switzerland',
        country: 'Switzerland',
        continent: 'Europe',
        population: 402762,
        urban_area_slug: 'zurich-switzerland',
        teleport_city_score: 74.0,
        scores: {
            cost_of_living: 2.0,
            taxation: 6.5,
            safety: 9.2,
            healthcare: 9.5,
            outdoors_leisure: 8.4,
            economy: 9.1,
            internet_access: 8.8,
        },
        _links: { 'city:item': { href: '/api/cities/geonameid:1/' } },
    },
    {
        geoname_id: 2,
        name: 'Chiang Mai',
        full_name: 'Chiang Mai, Thailand',
        country: 'Thailand',
        continent: 'Asia',
        population: 127240,
        urban_area_slug: 'chiang-mai-thailand',
        teleport_city_score: 56.0,
        scores: {
            cost_of_living: 9.8,
            taxation: 9.0,
            safety: 6.0,
            healthcare: 5.5,
            outdoors_leisure: 6.5,
            economy: 3.5,
            internet_access: 6.0,
        },
        _links: { 'city:item': { href: '/api/cities/geonameid:2/' } },
    },
];

describe('LifestyleMatcher', () => {
    it('renders all 7 category weight sliders and match percentage badges', () => {
        render(
            <LifestyleMatcher
                cities={mockCities}
                weights={DEFAULT_WEIGHTS}
                onChangeWeights={vi.fn()}
                onSelectCity={vi.fn()}
            />
        );

        expect(screen.getByLabelText('Cost of Living importance')).toBeInTheDocument();
        expect(screen.getByLabelText('Taxation importance')).toBeInTheDocument();
        expect(screen.getByLabelText('Safety importance')).toBeInTheDocument();
        expect(screen.getByLabelText('Healthcare importance')).toBeInTheDocument();
        expect(screen.getByLabelText('Outdoors & Leisure importance')).toBeInTheDocument();
        expect(screen.getByLabelText('Economy importance')).toBeInTheDocument();
        expect(screen.getByLabelText('Internet Access importance')).toBeInTheDocument();

        expect(screen.getByText('Zurich')).toBeInTheDocument();
        expect(screen.getByText('Chiang Mai')).toBeInTheDocument();
        expect(screen.getAllByText(/% Match/).length).toBe(2);
    });

    it('dynamically re-ranks cities when category weights change', () => {
        const budgetWeights = {
            cost_of_living: 5,
            taxation: 5,
            safety: 1,
            healthcare: 1,
            outdoors_leisure: 1,
            economy: 1,
            internet_access: 1,
        };
        const budgetRanked = computeTopMatches(mockCities, budgetWeights, 10);
        expect(budgetRanked[0].name).toBe('Chiang Mai');
        expect(budgetRanked[0].rank).toBe(1);

        const safetyTechWeights = {
            cost_of_living: 1,
            taxation: 1,
            safety: 5,
            healthcare: 5,
            outdoors_leisure: 4,
            economy: 5,
            internet_access: 5,
        };
        const techRanked = computeTopMatches(mockCities, safetyTechWeights, 10);
        expect(techRanked[0].name).toBe('Zurich');
        expect(techRanked[0].rank).toBe(1);
    });

    it('calls onChangeWeights when a slider or preset is updated', () => {
        const onChangeWeights = vi.fn();
        render(
            <LifestyleMatcher
                cities={mockCities}
                weights={DEFAULT_WEIGHTS}
                onChangeWeights={onChangeWeights}
                onSelectCity={vi.fn()}
            />
        );

        const safetySlider = screen.getByLabelText('Safety importance');
        fireEvent.change(safetySlider, { target: { value: '5' } });
        expect(onChangeWeights).toHaveBeenCalledWith(expect.objectContaining({ safety: 5 }));

        fireEvent.click(screen.getByRole('button', { name: 'Budget Nomad' }));
        expect(onChangeWeights).toHaveBeenCalledWith(expect.objectContaining({ cost_of_living: 5, taxation: 5 }));
    });

    it('calls onSelectCity when clicking a ranked city card', () => {
        const onSelectCity = vi.fn();
        render(
            <LifestyleMatcher
                cities={mockCities}
                weights={DEFAULT_WEIGHTS}
                onChangeWeights={vi.fn()}
                onSelectCity={onSelectCity}
            />
        );

        fireEvent.click(screen.getByText('Zurich'));
        expect(onSelectCity).toHaveBeenCalledTimes(1);
        expect(onSelectCity.mock.calls[0][0].name).toBe('Zurich');
    });
});
