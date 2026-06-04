import { useEffect, useState } from 'react';
import { Link } from 'react-router-dom';
import { apiClient } from '../api/client';
import type { PingResponse } from '../types';
import './HomePage.css';

export function HomePage() {
    const [pingData, setPingData] = useState<PingResponse | null>(null);
    const [error, setError] = useState('');

    useEffect(() => {
        checkServices();
    }, []);

    const checkServices = async () => {
        try {
            const result = await apiClient.ping();
            setPingData(result);
        } catch (err) {
            setError('Unable to connect to services');
        }
    };

    return (
        <div className="home-page">
            <div className="hero">
                <h1>XKCD Comics Search</h1>
                <p>Search through XKCD comics using natural language phrases</p>
                <div className="hero-actions">
                    <Link to="/search" className="hero-btn primary">
                        Start Searching
                    </Link>
                    <Link to="/admin" className="hero-btn secondary">
                        Admin Panel
                    </Link>
                </div>
            </div>

            <div className="services-status">
                <h2>Services Status</h2>
                {error && <div className="error-message">{error}</div>}
                {pingData && (
                    <div className="status-grid">
                        {Object.entries(pingData.replies).map(([service, status]) => (
                            <div key={service} className="service-item">
                                <span className={`status-dot ${status}`}></span>
                                <span className="service-name">{service}</span>
                                <span className="service-status">{status}</span>
                            </div>
                        ))}
                    </div>
                )}
                <button onClick={checkServices} className="refresh-btn">
                    Refresh Status
                </button>
            </div>
        </div>
    );
}