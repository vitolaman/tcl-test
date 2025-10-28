import React from 'react';
import { BrowserRouter as Router, Routes, Route, Link, useLocation } from 'react-router-dom';
import './App.css';

// Import pages
import { DashboardPage } from './pages/DashboardPage';
import { CreateTransferPage } from './pages/CreateTransferPage';
import { TransferDetailPage } from './pages/TransferDetailPage';
import { TransfersPage } from './pages/TransfersPage';
import { TemperatureAlertsPage } from './pages/TemperatureAlertsPage';

function Navigation() {
  const location = useLocation();
  
  const isActive = (path: string) => {
    return location.pathname === path ? 'active' : '';
  };

  return (
    <nav className="nav">
      <ul className="nav-list">
        <li>
          <Link to="/" className={`nav-link ${isActive('/')}`}>
            Dashboard
          </Link>
        </li>
        <li>
          <Link to="/create-transfer" className={`nav-link ${isActive('/create-transfer')}`}>
            Create Transfer
          </Link>
        </li>
        <li>
          <Link to="/transfers" className={`nav-link ${isActive('/transfers')}`}>
            All Transfers
          </Link>
        </li>
        <li>
          <Link to="/alerts" className={`nav-link ${isActive('/alerts')}`}>
            Temperature Alerts
          </Link>
        </li>
      </ul>
    </nav>
  );
}

function Header() {
  return (
    <header className="header">
      <h1>Cold Storage WMS</h1>
    </header>
  );
}

function App() {
  return (
    <Router>
      <div className="app">
        <Header />
        <Navigation />
        
        <main>
          <Routes>
            <Route path="/" element={<DashboardPage />} />
            <Route path="/create-transfer" element={<CreateTransferPage />} />
            <Route path="/transfers" element={<TransfersPage />} />
            <Route path="/transfers/:id" element={<TransferDetailPage />} />
            <Route path="/alerts" element={<TemperatureAlertsPage />} />
            
            {/* Fallback route */}
            <Route path="*" element={
              <div className="container">
                <div className="card">
                  <div className="text-center">
                    <h2>Page Not Found</h2>
                    <p className="text-gray-500 mt-2">
                      The page you're looking for doesn't exist.
                    </p>
                    <Link to="/" className="btn btn-primary mt-4">
                      Go to Dashboard
                    </Link>
                  </div>
                </div>
              </div>
            } />
          </Routes>
        </main>
      </div>
    </Router>
  );
}

export default App;