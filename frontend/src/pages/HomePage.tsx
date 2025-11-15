import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { GlobalStats } from '../types';
import { getGlobalStats } from '../services/api';
import ProfileIcon from '../components/ProfileIcon';
import BottomNavBar from '../components/BottomNavBar';
import BannerCarousel from '../components/BannerCarousel';
import { HeartIcon, MapIcon, InfoIcon, RecycleIcon, CatalogIcon } from '../components/icons';
import './HomePage.css';

const HomePage = () => {
  const navigate = useNavigate();
  const [stats, setStats] = useState<GlobalStats | null>(null);
  const [loading, setLoading] = useState(true);
  const [showHowItWorks, setShowHowItWorks] = useState(false);

  useEffect(() => {
    const fetchStats = async () => {
      try {
        const data = await getGlobalStats();
        setStats(data);
      } catch (error) {
      } finally {
        setLoading(false);
      }
    };

    fetchStats();
  }, []);

  if (loading) {
    return <div className="loading">Загрузка...</div>;
  }

  return (
    <div className="home-page">
      <ProfileIcon />
      
      <div className="home-content">
        <BannerCarousel stats={stats} />

        <section className="actions-section">
          <div className="action-card" onClick={() => setShowHowItWorks(true)}>
            <div className="action-icon-wrapper info">
              <InfoIcon size={32} color="var(--color-primary)" />
            </div>
            <div className="action-content">
              <h3>Как это работает</h3>
              <p>Узнайте о системе экобаллов</p>
            </div>
          </div>

          <div className="action-card" onClick={() => navigate('/map')}>
            <div className="action-icon-wrapper map">
              <MapIcon size={32} />
            </div>
            <div className="action-content">
              <h3>Где найти фандоматы?</h3>
              <p>Карта пунктов приема</p>
            </div>
          </div>

          <div className="action-card" onClick={() => navigate('/charity')}>
            <div className="action-icon-wrapper charity">
              <HeartIcon size={32} color="var(--color-primary)" filled={false} />
            </div>
            <div className="action-content">
              <h3>Поддержать фонды</h3>
              <p>Помочь нуждающимся</p>
            </div>
          </div>

          <div className="action-card" onClick={() => navigate('/catalog')}>
            <div className="action-icon-wrapper catalog">
              <CatalogIcon size={32} color="var(--color-primary)" />
            </div>
            <div className="action-content">
              <h3>Каталог продуктов VK</h3>
              <p>Подписки на сервисы VK за сданные</p>
            </div>
          </div>
        </section>
      </div>

      {showHowItWorks && (
        <div className="modal-overlay" onClick={() => setShowHowItWorks(false)}>
          <div className="modal-content how-it-works" onClick={e => e.stopPropagation()}>
            <div className="modal-header">
              <h2>Как это работает</h2>
              <button className="modal-close" onClick={() => setShowHowItWorks(false)}>×</button>
            </div>
            <div className="how-it-works-steps">
              <div className="step">
                <div className="step-icon">
                  <RecycleIcon size={40} color="var(--color-primary)" />
                </div>
                <div className="step-content">
                  <h3>Сдавайте вторсырье</h3>
                  <p>Отсканируйте QR-код фандомата и сдайте пластик и алюминий</p>
                </div>
              </div>
              
              <div className="step-arrow">→</div>
              
              <div className="step">
                <div className="step-icon">
                  <span style={{ fontSize: '40px' }}>🌱</span>
                </div>
                <div className="step-content">
                  <h3>Зарабатывайте экобаллы</h3>
                  <p>Получайте ростки за каждую сданную бутылку и банку</p>
                </div>
              </div>
              
              <div className="step-arrow">→</div>
              
              <div className="step">
                <div className="step-icon">
                  <HeartIcon size={40} color="var(--color-primary)" filled={true} />
                </div>
                <div className="step-content">
                  <h3>ВКонтакте удвоит на благотворительность</h3>
                  <p>Каждый ваш экобалл превращается в сердечки для помощи другим</p>
                </div>
              </div>
              
              <div className="step-arrow">→</div>
              
              <div className="step">
                <div className="step-icon">
                  <CatalogIcon size={40} color="var(--color-primary)" />
                </div>
                <div className="step-content">
                  <h3>Помогайте другим или покупайте продукты ВК</h3>
                  <p>Переводите баллы в благотворительные фонды или тратьте на подписки и товары из каталога</p>
                </div>
              </div>
            </div>
          </div>
        </div>
      )}

      <BottomNavBar />
    </div>
  );
};

export default HomePage;
