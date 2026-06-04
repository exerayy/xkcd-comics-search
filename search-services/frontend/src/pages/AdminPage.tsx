import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { useAuth } from '../contexts/AuthContext';
import { apiClient } from '../api/client';
import type { UpdateStatsResponse, Message } from '../types';
import './AdminPage.css';

export function AdminPage() {
    const { isAuthenticated } = useAuth();
    const navigate = useNavigate();
    const [status, setStatus] = useState<string>('');
    const [stats, setStats] = useState<UpdateStatsResponse | null>(null);
    const [loading, setLoading] = useState(false);
    const [message, setMessage] = useState<Message | null>(null);
    const [error, setError] = useState('');
    const [statusLoading, setStatusLoading] = useState(false);
    const [statsLoading, setStatsLoading] = useState(false);


    useEffect(() => {
        if (!isAuthenticated) {
            navigate('/login');
            return;
        }
        loadStatus();
        loadStats();
    }, [isAuthenticated, navigate]);

    const loadStatus = async () => {
        setStatusLoading(true);
        try {
            const result = await apiClient.getUpdateStatus();
            setStatus(result.status);
        } catch (err) {
            console.error('Failed to load status:', err);
        } finally {
            setStatusLoading(false);
        }
    };

    const loadStats = async () => {
        setStatsLoading(true);
        try {
            const result = await apiClient.getUpdateStats();
            setStats(result);
        } catch (err) {
            console.error('Failed to load stats:', err);
        } finally {
            setStatsLoading(false);
        }
    };

    const handleUpdate = async () => {
        setLoading(true);
        setError('');
        setMessage(null);

        try {
            const result = await apiClient.updateDatabase();
            setMessage(result);
            await loadStatus();
            await loadStats();
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Update failed');
        } finally {
            setLoading(false);
        }
    };

    const handleDrop = async () => {
        if (!window.confirm('Are you sure you want to delete all data? This cannot be undone!')) {
            return;
        }

        setLoading(true);
        setError('');
        setMessage(null);

        try {
            const result = await apiClient.dropDatabase();
            setMessage(result);
            await loadStatus();
            await loadStats();
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Drop failed');
        } finally {
            setLoading(false);
        }
    };

    if (!isAuthenticated) return null;

    return (
        <div className="admin-page">
            <h1>Admin Dashboard</h1>

            {error && <div className="error-message">{error}</div>}
            {message && (
                <div className={`message ${message.status}`}>
                    {message.message}
                </div>
            )}

            <div className="admin-grid">
                <div className="admin-card">
                    <h2>Database Status</h2>
                    <div className={`status-badge ${status}`}>
                        {status || 'Loading...'}
                    </div>
                    <button
                        onClick={loadStatus}
                        className="refresh-btn"
                        disabled={statusLoading}
                    >
                        {statusLoading ? (
                            <>
                                <span className="btn-spinner-small"></span>
                                Loading...
                            </>
                        ) : (
                            'Refresh Status'
                        )}
                    </button>
                </div>

                <div className="admin-card">
                    <h2>Statistics</h2>
                    {stats ? (
                        <div className="stats-grid">
                            <div className="stat-item">
                                <span className="stat-label">Total Words</span>
                                <span className="stat-value">{stats.words_total.toLocaleString()}</span>
                            </div>
                            <div className="stat-item">
                                <span className="stat-label">Unique Words</span>
                                <span className="stat-value">{stats.words_unique.toLocaleString()}</span>
                            </div>
                            <div className="stat-item">
                                <span className="stat-label">Fetched Comics</span>
                                <span className="stat-value">{stats.comics_fetched.toLocaleString()}</span>
                            </div>
                            <div className="stat-item">
                                <span className="stat-label">Total Comics</span>
                                <span className="stat-value">{stats.comics_total.toLocaleString()}</span>
                            </div>
                        </div>
                    ) : (
                        <p>Loading statistics...</p>
                    )}
                    <button
                        onClick={loadStats}
                        className="refresh-btn"
                        disabled={statsLoading}
                    >
                        {statsLoading ? (
                            <>
                                <span className="btn-spinner-small"></span>
                                Loading...
                            </>
                        ) : (
                            'Refresh Stats'
                        )}
                    </button>
                </div>

                <div className="admin-card">
                    <h2>Actions</h2>
                    <div className="action-buttons">
                        <button
                            onClick={handleUpdate}
                            disabled={loading || status === 'running'}
                            className="action-btn update-btn"
                        >
                            {loading ? (
                                <>
                                    <span className="btn-spinner"></span>
                                    Updating...
                                </>
                            ) : status === 'running' ? (
                                <>
                                    <span className="btn-spinner"></span>
                                    Running...
                                </>
                            ) : (
                                'Update Database'
                            )}
                        </button>

                        <button
                            onClick={handleDrop}
                            disabled={loading}
                            className="action-btn drop-btn"
                        >
                            {loading ? (
                                <>
                                    <span className="btn-spinner"></span>
                                    Dropping...
                                </>
                            ) : (
                                'Drop Database'
                            )}
                        </button>
                    </div>
                </div>
            </div>
        </div>
    );
}