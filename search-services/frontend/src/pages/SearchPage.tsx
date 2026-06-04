import { useState, useEffect } from 'react';
import { useAuth } from '../contexts/AuthContext';
import { apiClient } from '../api/client';
import type { Comic } from '../types';
import './SearchPage.css';

function ComicsGrid({ comics, onComicClick }: { comics: Comic[], onComicClick: (index: number) => void }) {
    const [columns, setColumns] = useState(3);

    useEffect(() => {
        const updateColumns = () => {
            setColumns(window.innerWidth <= 480 ? 1 : window.innerWidth <= 768 ? 2 : 3);
        };

        updateColumns();
        window.addEventListener('resize', updateColumns);
        return () => window.removeEventListener('resize', updateColumns);
    }, []);

    return (
        <div className="comics-grid">
            {Array.from({ length: columns }, (_, col) => (
                <div key={col} className="comics-column">
                    {comics
                        .filter((_, index) => index % columns === col)
                        .map((comic, index) => {
                            const originalIndex = col + index * columns;
                            return (
                                <div
                                    key={comic.id}
                                    className="comic-card"
                                    onClick={() => onComicClick(originalIndex)}
                                >
                                    <div className="comic-id">#{comic.id}</div>
                                    <img
                                        src={comic.url}
                                        alt={`XKCD Comic ${comic.id}`}
                                        className="comic-image"
                                        loading="lazy"
                                    />
                                    <div className="comic-overlay">
                                        <span className="view-original">
                                            Click to enlarge
                                        </span>
                                    </div>
                                </div>
                            );
                        })}
                </div>
            ))}
        </div>
    );
}

export function SearchPage() {
    const [phrase, setPhrase] = useState('');
    const [limit, setLimit] = useState('10');
    const [comics, setComics] = useState<Comic[]>([]);
    const [total, setTotal] = useState(0);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');
    const [normalizedWords, setNormalizedWords] = useState<string[]>([]);
    const [selectedComicIndex, setSelectedComicIndex] = useState<number | null>(null);
    const { isAuthenticated } = useAuth();
    const [favoriteIds, setFavoriteIds] = useState<Set<number>>(new Set());

    useEffect(() => {
        if (isAuthenticated) {
            loadFavoriteIds();
        }
    }, [isAuthenticated]);

    const loadFavoriteIds = async () => {
        try {
            const result = await apiClient.getFavorites();
            setFavoriteIds(new Set(result.comics.map((c: Comic) => c.id)));

        } catch (err) {
            console.error('Failed to load favorites:', err);
        }
    };

    const [favoriteMessage, setFavoriteMessage] = useState<{ type: 'success' | 'error', text: string } | null>(null);

    const handleToggleFavorite = async (comicId: number) => {
        if (!isAuthenticated) {
            setFavoriteMessage({ type: 'error', text: 'Please login first' });
            return;
        }

        try {
            if (favoriteIds.has(comicId)) {
                await apiClient.removeFromFavorites(comicId);
                setFavoriteIds(prev => {
                    const next = new Set(prev);
                    next.delete(comicId);
                    return next;
                });
                setFavoriteMessage({ type: 'success', text: 'Comic removed from favorites' });
            } else {
                try {
                    await apiClient.addToFavorites(comicId);
                    setFavoriteIds(prev => new Set(prev).add(comicId));
                    setFavoriteMessage({ type: 'success', text: 'Comic added to favorites' });
                } catch (err: any) {
                    if (err.response?.status === 409) {
                        setFavoriteMessage({ type: 'error', text: 'Comic already in favorites' });
                    } else {
                        throw err;
                    }
                }
            }
        } catch (err: any) {
            setFavoriteMessage({ type: 'error', text: err instanceof Error ? err.message : 'Operation failed' });
        }

        setTimeout(() => setFavoriteMessage(null), 3000);
    };

    const handleSearch = async (indexed: boolean = false) => {
        if (!phrase.trim()) {
            setError('Please enter a search phrase');
            return;
        }

        setLoading(true);
        setError('');

        try {
            const results = indexed
                ? await apiClient.searchComicsIndexed(phrase, limit === 'all' ? 'all' : limit)
                : await apiClient.searchComics(phrase, limit === 'all' ? 'all' : limit);
            setComics(results.comics);
            setTotal(results.total);

            try {
                const wordsResult = await apiClient.normalizePhrase(phrase);
                setNormalizedWords(wordsResult.words);
            } catch (err) {
                console.error('Failed to normalize phrase:', err);
            }
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Search failed');
            setComics([]);
            setTotal(0);
        } finally {
            setLoading(false);
        }
    };

    const openModal = (index: number) => {
        setSelectedComicIndex(index);
        document.body.style.overflow = 'hidden';
    };

    const closeModal = () => {
        setSelectedComicIndex(null);
        document.body.style.overflow = 'auto';
    };

    const goToPrevious = () => {
        if (selectedComicIndex !== null && selectedComicIndex > 0) {
            setSelectedComicIndex(selectedComicIndex - 1);
        }
    };

    const goToNext = () => {
        if (selectedComicIndex !== null && selectedComicIndex < comics.length - 1) {
            setSelectedComicIndex(selectedComicIndex + 1);
        }
    };

    // Keyboard navigation
    const handleKeyDown = (e: React.KeyboardEvent) => {
        if (e.key === 'ArrowLeft') {
            goToPrevious();
        } else if (e.key === 'ArrowRight') {
            goToNext();
        } else if (e.key === 'Escape') {
            closeModal();
        }
    };

    const selectedComic = selectedComicIndex !== null ? comics[selectedComicIndex] : null;

    return (
        <div className="search-page">
            <h1>Search XKCD Comics</h1>

            <div className="search-controls">
                <div className="search-input-group">
                    <div className="search-input-wrapper">
                        <input
                            type="text"
                            value={phrase}
                            onChange={(e) => setPhrase(e.target.value)}
                            placeholder="Enter search phrase (e.g., linux, python, science)"
                            className="search-input"
                            onKeyPress={(e) => e.key === 'Enter' && handleSearch()}
                        />
                        {phrase && (
                            <button
                                className="search-input-clear"
                                onClick={() => setPhrase('')}
                                type="button"
                            >
                                ✕
                            </button>
                        )}
                    </div>

                    <select
                        value={limit}
                        onChange={(e) => setLimit(e.target.value)}
                        className="limit-select"
                    >
                        <option value="5">5 results</option>
                        <option value="10">10 results</option>
                        <option value="20">20 results</option>
                        <option value="50">50 results</option>
                        <option value="all">All results</option>
                    </select>
                </div>

                <div className="search-buttons">
                    <button
                        onClick={() => handleSearch(false)}
                        disabled={loading}
                        className="search-btn"
                    >
                        {loading ? 'Searching...' : 'Search'}
                    </button>
                    <button
                        onClick={() => handleSearch(true)}
                        disabled={loading}
                        className="search-btn indexed"
                    >
                        {loading ? 'Searching...' : 'Indexed Search'}
                    </button>
                </div>
            </div>

            {error && <div className="error-message">{error}</div>}

            {normalizedWords.length > 0 && (
                <div className="normalized-words">
                    <strong>Normalized words:</strong> {normalizedWords.join(', ')}
                </div>
            )}

            {total > 0 && (
                <div className="results-count">
                    Found {total} comic{total !== 1 ? 's' : ''}
                </div>
            )}

            {loading && (
                <div className="loading-container">
                    <div className="loading-spinner"></div>
                    <p className="loading-text">Searching comics...</p>
                </div>
            )}

            {!loading && comics.length > 0 && (
                <ComicsGrid comics={comics} onComicClick={openModal} />
            )}

            {!loading && comics.length === 0 && !error && (
                <div className="empty-state">
                    Enter a search phrase to find XKCD comics
                </div>
            )}

            {/* Modal with navigation */}
            {selectedComic && (
                <div
                    className="modal-overlay"
                    onClick={closeModal}
                    onKeyDown={handleKeyDown}
                    tabIndex={0}
                >
                    {selectedComicIndex !== null && selectedComicIndex > 0 && (
                        <button
                            className="nav-arrow nav-arrow-left"
                            onClick={(e) => {
                                e.stopPropagation();
                                goToPrevious();
                            }}
                        >
                            ‹
                        </button>
                    )}
                    {favoriteMessage && (
                        <div className={`favorite-message ${favoriteMessage.type}`}>
                            {favoriteMessage.text}
                        </div>
                    )}
                    <div className="modal-wrapper" onClick={(e) => e.stopPropagation()}>
                        <div className="comic-counter-top">
                            {selectedComicIndex !== null ? `${selectedComicIndex + 1} / ${comics.length}` : ''}
                        </div>
                        <div className="modal-content">
                            <button className="modal-close" onClick={closeModal}>
                                ✕
                            </button>
                            <div className="modal-header">
                                <h2>XKCD Comic #{selectedComic.id}</h2>
                                <div className="modal-header-right">
                                    <button
                                        onClick={() => handleToggleFavorite(selectedComic.id)}
                                        style={{
                                            background: 'none',
                                            border: 'none',
                                            fontSize: '1.5rem',
                                            cursor: 'pointer',
                                            padding: '0.5rem'
                                        }}
                                        title={favoriteIds.has(selectedComic.id) ? 'Remove from favorites' : 'Add to favorites'}
                                    >
                                        {favoriteIds.has(selectedComic.id) ? '❤️' : '🤍'}
                                    </button>
                                    <a
                                        href={selectedComic.page_url}
                                        target="_blank"
                                        rel="noopener noreferrer"
                                        className="modal-original-link"
                                    >
                                        Open Original
                                    </a>
                                </div>
                            </div>
                            <img
                                src={selectedComic.url}
                                alt={`XKCD Comic ${selectedComic.id}`}
                                className="modal-image"
                            />
                        </div>
                    </div>

                    {selectedComicIndex !== null && selectedComicIndex < comics.length - 1 && (
                        <button
                            className="nav-arrow nav-arrow-right"
                            onClick={(e) => {
                                e.stopPropagation();
                                goToNext();
                            }}
                        >
                            ›
                        </button>
                    )}
                </div>
            )}
        </div>
    );
}