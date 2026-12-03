import { useState, useEffect, useRef } from 'react'
import axios from 'axios'
import 'App.css';
import Navbar from 'components/Navbar';
import Sidebar from 'components/Sidebar';
import Content from 'components/Content';
import CityPickerModal from 'components/CityPickerModal';
import { DEFAULT_WEIGHTS } from './utils/matcher';

const getApiBaseUrl = () => {
    if (typeof import.meta !== 'undefined' && import.meta.env) {
        if (import.meta.env.VITE_API_URL !== undefined) return import.meta.env.VITE_API_URL;
        if (import.meta.env.DEV) return 'http://localhost:5001';
    }
    if (typeof process !== 'undefined' && process.env) {
        if (process.env.REACT_APP_API_URL !== undefined) return process.env.REACT_APP_API_URL;
        if (process.env.NODE_ENV === 'development') return 'http://localhost:5001';
    }
    return '';
};

function App() {
    const [searchTerm, setSearchTerm] = useState('')
    const [searchHistory, setSearchHistory] = useState([])
    const [searchHistoryOpen, toggleSearchHistory] = useState(false)
    const [cityList, setCityList] = useState(null)
    const [activeCity, setActiveCity] = useState(null)
    const [advancedCityData, setAdvancedCityData] = useState(null)
    const [urbanCityDetails, setUrbanCityDetails] = useState(null)
    const [cityImg, setCityImg] = useState(null)
    const [cityImgLoading, setCityImgLoading] = useState(false)
    const [activeError, setActiveError] = useState('')
    const [suggestedCities, setSuggestedCities] = useState([])
    const [citiesPagination, setCitiesPagination] = useState(null)
    const [citiesLoading, setCitiesLoading] = useState(false)
    const [userLocation, setUserLocation] = useState(null)
    const [locationStatus, setLocationStatus] = useState('prompting')

    // Comparison Mode States
    const [compareModalOpen, setCompareModalOpen] = useState(false)
    const [comparisonActive, setComparisonActive] = useState(false)
    const [compareCityA, setCompareCityA] = useState(null)
    const [compareCityB, setCompareCityB] = useState(null)

    // Lifestyle Matcher States
    const [activeTab, setActiveTab] = useState('explore')
    const [matcherWeights, setMatcherWeights] = useState({ ...DEFAULT_WEIGHTS })
    const [allCityScores, setAllCityScores] = useState([])
    const [matcherLoading, setMatcherLoading] = useState(false)
    const [matcherError, setMatcherError] = useState('')

    const isMountedRef = useRef(true);
    useEffect(() => {
        isMountedRef.current = true;
        return () => {
            isMountedRef.current = false;
        };
    }, []);

    const fetchSuggestedCities = (page = 1, coords = userLocation) => {
        setCitiesLoading(true);
        const API_BASE_URL = getApiBaseUrl();

        let url = `${API_BASE_URL}/api/cities?page=${page}&limit=12`;
        if (coords && coords.lat != null && coords.lon != null) {
            url += `&lat=${coords.lat}&lon=${coords.lon}`;
        }

        axios.get(url)
            .then((response) => {
                if (!isMountedRef.current) return;
                if (response.data && response.data.cities) {
                    setSuggestedCities(response.data.cities);
                    setCitiesPagination(response.data.pagination);
                }
                setCitiesLoading(false);
            })
            .catch((err) => {
                if (!isMountedRef.current) return;
                console.error('Error fetching suggested cities:', err);
                setCitiesLoading(false);
            });
    };

    useEffect(() => {
        try {
            if (typeof window !== 'undefined' && window.localStorage && window.localStorage.history) {
                setSearchHistory(() => JSON.parse(window.localStorage.history))
            }
        } catch (e) {
            console.warn('Could not read search history from localStorage:', e);
        }

        if (typeof navigator !== 'undefined' && 'geolocation' in navigator) {
            navigator.geolocation.getCurrentPosition(
                (pos) => {
                    const coords = {
                        lat: pos.coords.latitude,
                        lon: pos.coords.longitude
                    };
                    setUserLocation(coords);
                    setLocationStatus('granted');
                    fetchSuggestedCities(1, coords);
                },
                (err) => {
                    console.warn('Geolocation denied or unavailable:', err.message);
                    setLocationStatus('denied');
                    fetchSuggestedCities(1, null);
                },
                { timeout: 6000, enableHighAccuracy: false }
            );
        } else {
            setLocationStatus('unavailable');
            fetchSuggestedCities(1, null);
        }
        // eslint-disable-next-line react-hooks/exhaustive-deps
    }, [])

    const handlePageChange = (newPage) => {
        fetchSuggestedCities(newPage, userLocation);
        window.scrollTo({ top: 0, behavior: 'smooth' });
    };

    const fetchAllCityScores = () => {
        setMatcherLoading(true);
        setMatcherError('');
        const API_BASE_URL = getApiBaseUrl();
        axios.get(`${API_BASE_URL}/api/cities/scores`)
            .then((response) => {
                if (!isMountedRef.current) return;
                if (response.data && Array.isArray(response.data.cities)) {
                    setAllCityScores(response.data.cities);
                } else {
                    setMatcherError('Could not load city scores.');
                }
                setMatcherLoading(false);
            })
            .catch((err) => {
                if (!isMountedRef.current) return;
                console.error('Error fetching city scores for matcher:', err);
                setMatcherError('Failed to load city scores. Please try again.');
                setMatcherLoading(false);
            });
    };

    const handleSelectTab = (tab) => {
        setActiveTab(tab);
        setComparisonActive(false);
        setActiveCity(null);
        setCityList(null);
        if (tab === 'matcher' && allCityScores.length === 0 && !matcherLoading) {
            fetchAllCityScores();
        }
    };

    const handleSelectMatcherCity = (city) => {
        const href = city?._links?.['city:item']?.href || `${getApiBaseUrl()}/api/cities/geonameid:${city.geoname_id}/`;
        getCityInfo(href);
    };

    // Heartbeat to keep backend alive under Sablier when tab is open (every 10 minutes)
    useEffect(() => {
        const HEARTBEAT_INTERVAL_MS = 10 * 60 * 1000;
        let lastHeartbeat = Date.now();
        const API_BASE_URL = getApiBaseUrl();

        const sendHeartbeat = () => {
            fetch(`${API_BASE_URL}/healthz`, { method: 'GET', cache: 'no-store' })
                .then(() => {
                    lastHeartbeat = Date.now();
                })
                .catch(() => {});
        };

        const intervalId = setInterval(sendHeartbeat, HEARTBEAT_INTERVAL_MS);

        const handleVisibilityChange = () => {
            if (document.visibilityState === 'visible' && Date.now() - lastHeartbeat >= HEARTBEAT_INTERVAL_MS) {
                sendHeartbeat();
            }
        };

        document.addEventListener('visibilitychange', handleVisibilityChange);

        return () => {
            clearInterval(intervalId);
            document.removeEventListener('visibilitychange', handleVisibilityChange);
        };
    }, []);

    const search = (term) => {
        const queryTerm = typeof term === 'string' ? term : searchTerm;
        if (!queryTerm) {
            return;
        }
        setComparisonActive(false);
        setActiveCity(null)
        const API_BASE_URL = getApiBaseUrl();
        axios.get(`${API_BASE_URL}/api/cities/?search=${encodeURIComponent(queryTerm)}`)
            .then((response) => {
                return response.data;
            })
            .then((data) => {
                if (data.count < 1) {
                    throw Error(`No cities found with the name "${queryTerm}"`)
                }
                let history = [];
                try {
                    const storage = typeof window !== 'undefined' ? window.localStorage : null;
                    if (storage && storage.history) {
                        history = JSON.parse(storage.history);
                    }
                } catch (e) {}
                if (history.includes(queryTerm)) {
                    history.splice(history.indexOf(queryTerm), 1);
                }
                history.push(queryTerm);
                try {
                    const storage = typeof window !== 'undefined' ? window.localStorage : null;
                    if (storage) {
                        storage.history = JSON.stringify(history);
                    }
                } catch (e) {}
                setSearchHistory(history);
                setCityList(data);
                setActiveError('');
            })
            .catch((err) => {
                const error = err;
                console.error(error);
                setActiveError(typeof (error) === 'string' ? error : error.toString());
            })
    }

    const getCityInfo = (cityUrl) => {
        setComparisonActive(false);
        setCityImg(null);
        setAdvancedCityData(null);
        setUrbanCityDetails(null);
        setCityImgLoading(true);

        axios.get(cityUrl)
            .then((response) => {
                return response.data;
            })
            .then((data) => {
                setActiveCity(data);
                if (data._links && data._links['city:urban_area']) {
                    const urbanAreaHref = data._links['city:urban_area'].href;
                    getCityImg(urbanAreaHref);
                    getAdvancedCityInfo(urbanAreaHref);
                    getUrbanCityDetails(urbanAreaHref);
                } else {
                    setCityImgLoading(false);
                }
            })
            .catch((err) => {
                setCityImgLoading(false);
                const error = err;
                console.error(error);
                setActiveError(typeof (error) === 'string' ? error : error.toString());
            })
    }

    const getAdvancedCityInfo = (urbanAreaUrl) => {
        const url = urbanAreaUrl.endsWith('/') ? `${urbanAreaUrl}scores` : `${urbanAreaUrl}/scores`;
        axios.get(url)
            .then((response) => {
                return response.data;
            })
            .then((data) => {
                setAdvancedCityData(data)
            })
            .catch((err) => {
                const error = err;
                console.error(error);
                setActiveError(typeof (error) === 'string' ? error : error.toString());
            })
    }

    const getUrbanCityDetails = (urbanAreaUrl) => {
        const url = urbanAreaUrl.endsWith('/') ? `${urbanAreaUrl}details` : `${urbanAreaUrl}/details`;
        axios.get(url)
            .then((response) => {
                return response.data;
            })
            .then((data) => {
                setUrbanCityDetails(data);
            })
            .catch((err) => {
                const error = err;
                console.error(error);
                setActiveError(typeof (error) === 'string' ? error : error.toString())
            })
    }

    const getCityImg = (urbanAreaUrl) => {
        setCityImgLoading(true);
        const url = urbanAreaUrl.endsWith('/') ? `${urbanAreaUrl}images` : `${urbanAreaUrl}/images`;
        axios.get(url)
            .then((response) => {
                return response.data;
            })
            .then((data) => {
                setCityImg(data);
                setCityImgLoading(false);
            })
            .catch((err) => {
                setCityImg(null);
                setCityImgLoading(false);
                console.error(err);
            })
    }

    const handleOpenCompare = (initialA = null, initialB = null) => {
        if (initialA) setCompareCityA(initialA);
        if (initialB) setCompareCityB(initialB);
        setCompareModalOpen(true);
    };

    const handleCompareFromCity = (city) => {
        if (!city) return;
        const formatted = {
            name: city.name,
            full_name: city.full_name || city.name,
            href: city._links?.['city:item']?.href || city._links?.self?.href || `${getApiBaseUrl()}/api/cities/geonameid:${city.geoname_id}/`,
            rawItem: city
        };
        setCompareCityA(formatted);
        setCompareModalOpen(true);
    };

    const handleStartCompare = (cityA, cityB) => {
        setCompareCityA(cityA);
        setCompareCityB(cityB);
        setComparisonActive(true);
        setActiveCity(null);
        setCityList(null);
        setCompareModalOpen(false);
    };

    const handleExitCompare = () => {
        setComparisonActive(false);
    };

    const handleSwapCompare = () => {
        const temp = compareCityA;
        setCompareCityA(compareCityB);
        setCompareCityB(temp);
    };

    return (
        <div className="App">
            <Navbar
                updateSearchTerm={setSearchTerm}
                searchHistoryOpen={searchHistoryOpen}
                updateSearchHistoryOpen={toggleSearchHistory}
                updateCityList={setCityList}
                updateActiveCity={setActiveCity}
                updateCityImg={setCityImg}
                updateAdvancedCityData={setAdvancedCityData}
                searchTerm={searchTerm}
                search={search}
                onOpenCompare={handleOpenCompare}
                comparisonActive={comparisonActive}
                onExitCompare={handleExitCompare}
                activeTab={activeTab}
                onSelectTab={handleSelectTab}
            />
            <Sidebar
                searchHistory={searchHistory}
                clearSearchHistory={setSearchHistory}
                updateSearchHistoryOpen={toggleSearchHistory}
                searchHistoryOpen={searchHistoryOpen}
                search={search}
                updateSearchTerm={setSearchTerm}
            />
            <Content
                updateSearchTerm={setSearchTerm}
                searchTerm={searchTerm}
                search={search}
                cityList={cityList}
                getCityInfo={getCityInfo}
                activeCity={activeCity}
                updateActiveCity={setActiveCity}
                urbanCityDetails={urbanCityDetails}
                cityImg={cityImg}
                cityImgLoading={cityImgLoading}
                advancedCityData={advancedCityData}
                activeError={activeError}
                suggestedCities={suggestedCities}
                citiesPagination={citiesPagination}
                citiesLoading={citiesLoading}
                locationStatus={locationStatus}
                onPageChange={handlePageChange}
                onOpenCompare={handleOpenCompare}
                onCompareFromCity={handleCompareFromCity}
                comparisonActive={comparisonActive}
                compareCityA={compareCityA}
                compareCityB={compareCityB}
                onExitCompare={handleExitCompare}
                onSwapCompare={handleSwapCompare}
                onChangeCompareCities={handleOpenCompare}
                activeTab={activeTab}
                onSelectTab={handleSelectTab}
                matcherCities={allCityScores}
                matcherLoading={matcherLoading}
                matcherError={matcherError}
                matcherWeights={matcherWeights}
                onChangeMatcherWeights={setMatcherWeights}
                onSelectMatcherCity={handleSelectMatcherCity}
                onRetryMatcher={fetchAllCityScores}
            />
            <CityPickerModal
                isOpen={compareModalOpen}
                onClose={() => setCompareModalOpen(false)}
                onCompare={handleStartCompare}
                initialCityA={compareCityA}
                initialCityB={compareCityB}
                getApiBaseUrl={getApiBaseUrl}
            />
        </div>
    );
}

export default App;