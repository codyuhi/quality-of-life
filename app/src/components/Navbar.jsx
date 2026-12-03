import React, { useState } from 'react';
import '../App.css';
import ThemeToggle from 'components/ThemeToggle';

export default function Navbar({
    searchHistoryOpen,
    updateSearchHistoryOpen,
    updateSearchTerm,
    updateCityList,
    updateActiveCity,
    updateCityImg,
    updateAdvancedCityData,
    search,
    searchTerm,
    onOpenCompare,
    comparisonActive,
    onExitCompare,
    activeTab = 'explore',
    onSelectTab
}) {
    const [mobileNavOpen, setMobileNavOpen] = useState(false);

    const toggleMobileNav = () => {
        if (searchHistoryOpen) {
            updateSearchHistoryOpen(false);
        }
        setMobileNavOpen(!mobileNavOpen);
    };

    const setSearchTerm = (e) => {
        updateSearchTerm(e.target.value);
    };

    const checkEnterPressed = (e) => {
        if (e.key === 'Enter' || e.keyCode === 13) {
            search();
            setMobileNavOpen(false);
        }
    };

    const clearCurrentSearch = () => {
        updateSearchTerm('');
        updateCityList(null);
        updateActiveCity(null);
        updateCityImg(null);
        updateAdvancedCityData(null);
        if (onExitCompare) onExitCompare();
        if (onSelectTab) onSelectTab('explore');
    };

    const updateSearchHistory = () => {
        updateSearchHistoryOpen(!searchHistoryOpen);
    };

    const mobileClearSearch = () => {
        clearCurrentSearch();
        setMobileNavOpen(false);
    };

    const mobileSearchHistory = () => {
        updateSearchHistory();
        setMobileNavOpen(false);
    };

    const mobileSearch = () => {
        search();
        setMobileNavOpen(false);
    };

    const handleCompareClick = () => {
        if (onOpenCompare) onOpenCompare();
    };

    const mobileCompareClick = () => {
        if (onOpenCompare) onOpenCompare();
        setMobileNavOpen(false);
    };

    const handleMatcherClick = () => {
        if (onSelectTab) onSelectTab('matcher');
    };

    const mobileMatcherClick = () => {
        if (onSelectTab) onSelectTab('matcher');
        setMobileNavOpen(false);
    };

    return (
        <div className="Navbar-Container">
            <div className="Navbar center">
                <div className="Navbar-Left-Aligned-Items">
                    <h1 onClick={clearCurrentSearch} className="Navbar-Title">
                        <i className="fa fa-heartbeat"></i> Quality Of Life
                    </h1>
                </div>
                <div className="Navbar-Right-Aligned-Items">
                    <div className="Navbar-Search">
                        <button
                            type="button"
                            className={`Navbar-Compare-Button ${activeTab === 'matcher' && !comparisonActive ? 'active' : ''}`}
                            onClick={handleMatcherClick}
                            aria-label="Lifestyle Matcher navigation"
                        >
                            <i className="fa fa-sliders"></i> Lifestyle Matcher
                        </button>
                        <button
                            type="button"
                            className={`Navbar-Compare-Button ${comparisonActive ? 'active' : ''}`}
                            onClick={handleCompareClick}
                            aria-label="Compare cities navigation"
                        >
                            <i className="fa fa-balance-scale"></i> Compare
                        </button>
                        <p>|</p>
                        <span onClick={clearCurrentSearch}>Clear Current Search</span>
                        <p>|</p>
                        <span onClick={updateSearchHistory}>Search History</span>
                        <input
                            type="text"
                            value={searchTerm}
                            onChange={setSearchTerm}
                            onKeyDown={checkEnterPressed}
                            placeholder="Search"
                        />
                        <button onClick={search}>Search</button>
                    </div>
                    <ThemeToggle />
                    <div className="Navbar-Mobile-Search">
                        <button 
                            id="Mobile-Nav-Button" 
                            className={mobileNavOpen ? 'open' : 'closed'} 
                            onClick={toggleMobileNav}
                            aria-label="Toggle mobile menu"
                            type="button"
                        >
                            <span></span>
                            <span></span>
                            <span></span>
                        </button>
                        <div id="Navbar-Mobile-Search-Dropdown" className={mobileNavOpen ? 'open' : 'closed'}>
                            <button
                                type="button"
                                className="Mobile-Compare-Button"
                                onClick={mobileMatcherClick}
                            >
                                <i className="fa fa-sliders"></i> Lifestyle Matcher
                            </button>
                            <button
                                type="button"
                                className="Mobile-Compare-Button"
                                onClick={mobileCompareClick}
                            >
                                <i className="fa fa-balance-scale"></i> Compare Cities
                            </button>
                            <hr />
                            <span onClick={mobileClearSearch}>Clear Current Search</span>
                            <hr />
                            <span onClick={mobileSearchHistory}>Search History</span>
                            <input
                                type="text"
                                value={searchTerm}
                                onChange={setSearchTerm}
                                onKeyDown={checkEnterPressed}
                                placeholder="Search city..."
                            />
                            <button onClick={mobileSearch}>Search</button>
                        </div>
                    </div>
                </div>
            </div>
        </div>
    );
}