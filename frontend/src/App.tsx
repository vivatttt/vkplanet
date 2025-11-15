import { BrowserRouter as Router, Routes, Route, useNavigate, useLocation } from 'react-router-dom';
import { useEffect } from 'react';
import HomePage from './pages/HomePage';
import ProfilePage from './pages/ProfilePage';
import EcologyPage from './pages/EcologyPage';
import CharityPage from './pages/CharityPage';
import MapPage from './pages/MapPage';
import CatalogPage from './pages/CatalogPage';
import { getCurrentUserId, getActionFromUrl, getMaxWebApp, isMaxEnvironment } from './utils/max';
import './App.css';

function AppContent() {
  const navigate = useNavigate();
  const location = useLocation();

  useEffect(() => {
    const checkUserId = () => {
      const userId = getCurrentUserId();
      if (userId) {
        return true;
      }
      return false;
    };

    if (!checkUserId()) {
      const handleUserDataLoaded = () => {
        getCurrentUserId();
      };
      
      window.addEventListener('maxUserDataLoaded', handleUserDataLoaded);
      
      setTimeout(() => {
        checkUserId();
      }, 1000);
      
      return () => {
        window.removeEventListener('maxUserDataLoaded', handleUserDataLoaded);
      };
    }

    const action = getActionFromUrl();
    if (action) {
      if (action === 'scan') {
        navigate('/ecology');
      } else if (action === 'charity') {
        navigate('/charity');
      } else if (action === 'profile') {
        navigate('/profile');
      }
    }
  }, [navigate]);

  useEffect(() => {
    if (!isMaxEnvironment()) return;

    const webApp = getMaxWebApp();
    if (!webApp?.BackButton) return;

    const handleBackButton = () => {
      if (location.pathname === '/') {
        webApp.close();
      } else {
        navigate(-1);
      }
    };

    if (location.pathname !== '/') {
      webApp.BackButton.show();
    } else {
      webApp.BackButton.hide();
    }

    webApp.BackButton.onClick(handleBackButton);

    return () => {
      webApp.BackButton.offClick(handleBackButton);
    };
  }, [location.pathname, navigate]);

  return (
    <div className="app">
      <Routes>
        <Route path="/" element={<HomePage />} />
        <Route path="/profile" element={<ProfilePage />} />
        <Route path="/ecology" element={<EcologyPage />} />
        <Route path="/charity" element={<CharityPage />} />
        <Route path="/map" element={<MapPage />} />
        <Route path="/catalog" element={<CatalogPage />} />
      </Routes>
    </div>
  );
}

function App() {
  return (
    <Router basename="/vkplanet">
      <AppContent />
    </Router>
  );
}

export default App;
