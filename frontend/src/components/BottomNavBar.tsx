import { useNavigate, useLocation } from 'react-router-dom';
import { HomeIcon, EcologyIcon, HeartIcon } from './icons';
import './BottomNavBar.css';

const BottomNavBar = () => {
  const navigate = useNavigate();
  const location = useLocation();

  const isActive = (path: string) => location.pathname === path;

  return (
    <div className="bottom-nav-bar">
      <button
        className={`nav-button ${isActive('/') ? 'active' : ''}`}
        onClick={() => navigate('/')}
        title="Главная"
      >
        <span className="nav-icon">
          <HomeIcon size={24} />
        </span>
        <span className="nav-label">Главная</span>
      </button>

      <button
        className={`nav-button central ${isActive('/ecology') ? 'active' : ''}`}
        onClick={() => navigate('/ecology')}
        title="Экология"
      >
        <span className="nav-icon large">
          <EcologyIcon size={28} color="white" />
        </span>
        <span className="nav-label">Экология</span>
      </button>

      <button
        className={`nav-button ${isActive('/charity') ? 'active' : ''}`}
        onClick={() => navigate('/charity')}
        title="Благотворительность"
      >
        <span className="nav-icon">
          <HeartIcon size={24} color={isActive('/charity') ? 'var(--color-primary)' : 'var(--color-text-secondary)'} filled={false} />
        </span>
        <span className="nav-label">Фонды</span>
      </button>
    </div>
  );
};

export default BottomNavBar;

