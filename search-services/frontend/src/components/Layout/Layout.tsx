import { Outlet, Link, useNavigate } from 'react-router-dom';
import { useAuth } from '../../contexts/AuthContext';
import './Layout.css';

export function Layout() {
    const { isAuthenticated, logout } = useAuth();
    const navigate = useNavigate();

    const handleLogout = () => {
        logout();
        navigate('/');
    };

    return (
        <div className="layout">
            <header className="header">
                <nav className="nav">
                    <Link to="/" className="logo">XKCD Comics</Link>
                    <div className="nav-links">
                        <Link to="/">Home</Link>
                        <Link to="/search">Search</Link>
                        {isAuthenticated && <Link to="/favorites">Favorites</Link>}
                        {isAuthenticated && <Link to="/admin">Admin</Link>}
                        {!isAuthenticated && <Link to="/register">Register</Link>}
                        {isAuthenticated ? (
                            <button onClick={handleLogout} className="logout-btn">
                                Logout
                            </button>
                        ) : (
                            <Link to="/login">Login</Link>
                        )}
                    </div>
                </nav>
            </header>
            <main className="main-content">
                <Outlet />
            </main>
        </div>
    );
}