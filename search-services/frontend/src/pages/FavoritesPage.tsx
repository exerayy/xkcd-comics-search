import { useState, useEffect } from 'react';
import { Link } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';
import { apiClient } from '../api/client';
import type { FavoritesResponse } from '../types';
import './FavoritesPage.css';

export function FavoritesPage() {
    const { isAuthenticated } = useAuth();
    const [favorites, setFavorites] = useState<FavoritesResponse | null>(null);
    const [loading, setLoading] = useState(false);
    const [error, setError] = useState('');
    const [selectedComicIndex, setSelectedComicIndex] = useState<number | null>(null);

    useEffect(() => {
        if (isAuthenticated) {
            loadFavorites();
        }
    }, [isAuthenticated]);

    const loadFavorites = async () => {
        setLoading(true);
        setError('');
        try {
            const result = await apiClient.getFavorites();
            setFavorites(result);
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Failed to load favorites');
        } finally {
            setLoading(false);
        }
    };

    const [favoriteMessage, setFavoriteMessage] = useState<{ type: 'success' | 'error', text: string } | null>(null);

    const handleToggleFavorite = async (comicId: number, isRemoving: boolean) => {
        try {
            if (isRemoving) {
                await apiClient.removeFromFavorites(comicId);
                setFavoriteMessage({ type: 'success', text: 'Comic removed from favorites' });
            } else {
                try {
                    await apiClient.addToFavorites(comicId);
                    setFavoriteMessage({ type: 'success', text: 'Comic added to favorites' });
                } catch (err: any) {
                    if (err.response?.status === 409) {
                        setFavoriteMessage({ type: 'error', text: 'Comic already in favorites' });
                    } else {
                        throw err;
                    }
                }
            }
            await loadFavorites();
        } catch (err: any) {
            if (err.response?.status === 401) {
                setFavoriteMessage({ type: 'error', text: 'Please login first' });
            } else {
                setFavoriteMessage({ type: 'error', text: err instanceof Error ? err.message : 'Operation failed' });
            }
        }

        setTimeout(() => setFavoriteMessage(null), 3000);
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
        if (selectedComicIndex !== null && favorites && selectedComicIndex < favorites.comics.length - 1) {
            setSelectedComicIndex(selectedComicIndex + 1);
        }
    };

    const handleKeyDown = (e: React.KeyboardEvent) => {
        if (e.key === 'ArrowLeft') goToPrevious();
        else if (e.key === 'ArrowRight') goToNext();
        else if (e.key === 'Escape') closeModal();
    };

    const selectedComic = selectedComicIndex !== null && favorites ? favorites.comics[selectedComicIndex] : null;

    if (!isAuthenticated) {
        return (
            <div className="favorites-page">
                <h1>Favorites</h1>
                <div className="login-prompt">
                    <p>Please <Link to="/login">login</Link> to see your favorites</p>
                </div>
            </div>
        );
    }

    return (
        <div className="favorites-page">
            <h1>My Favorites</h1>

            <button onClick={loadFavorites} className="refresh-btn" style={{ marginBottom: '1rem' }}>
                Refresh
            </button>

            {loading && (
                <div className="loading-container">
                    <div className="loading-spinner"></div>
                    <p className="loading-text">Loading favorites...</p>
                </div>
            )}

            {error && <div className="error-message">{error}</div>}

            {!loading && favorites && favorites.comics.length === 0 && (
                <div className="empty-favorites">
                    No favorites yet. Search for comics and add them to favorites!
                </div>
            )}

            {!loading && favorites && favorites.comics.length > 0 && (
                <>
                    <div className="results-count">
                        {favorites.total} favorite{favorites.total !== 1 ? 's' : ''}
                    </div>
                    <div className="comics-grid">
                        {favorites.comics.map((comic, index) => (
                            <div
                                key={comic.id}
                                className="comic-card"
                                onClick={() => openModal(index)}
                            >
                                <div className="comic-id">#{comic.id}</div>
                                <img
                                    src={comic.url}
                                    alt={`XKCD Comic ${comic.id}`}
                                    className="comic-image"
                                    loading="lazy"
                                />
                                <div className="comic-overlay">
                                    <span className="view-original">Click to enlarge</span>
                                </div>
                            </div>
                        ))}
                    </div>
                </>
            )}

            {selectedComic && (
                <div className="modal-overlay" onClick={closeModal} onKeyDown={handleKeyDown} tabIndex={0}>
                    {selectedComicIndex !== null && selectedComicIndex > 0 && (
                        <button className="nav-arrow nav-arrow-left" onClick={(e) => { e.stopPropagation(); goToPrevious(); }}>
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
                            {selectedComicIndex !== null ? `${selectedComicIndex + 1} / ${favorites!.comics.length}` : ''}
                        </div>
                        <div className="modal-content">
                            <button className="modal-close" onClick={closeModal}>✕</button>
                            <div className="modal-header">
                                <h2>XKCD Comic #{selectedComic.id}</h2>
                                <div className="modal-header-right">
                                    <button
                                        onClick={() => handleToggleFavorite(selectedComic.id, true)}
                                        style={{ background: 'none', border: 'none', fontSize: '1.5rem', cursor: 'pointer', padding: '0.5rem' }}
                                        title="Remove from favorites"
                                    >
                                        ❌
                                    </button>
                                    <a href={selectedComic.page_url} target="_blank" rel="noopener noreferrer" className="modal-original-link">
                                        Open Original
                                    </a>
                                </div>
                            </div>
                            <img src={selectedComic.url} alt={`XKCD Comic ${selectedComic.id}`} className="modal-image" />
                        </div>
                    </div>

                    {selectedComicIndex !== null && favorites && selectedComicIndex < favorites.comics.length - 1 && (
                        <button className="nav-arrow nav-arrow-right" onClick={(e) => { e.stopPropagation(); goToNext(); }}>
                            ›
                        </button>
                    )}
                </div>
            )}
        </div>
    );
}