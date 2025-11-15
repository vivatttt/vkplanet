import { useState, useEffect } from 'react';
import { getFunds, donate, topUpCharity, getExtendedProfile } from '../services/api';
import { CharityFund, ExtendedUserProfile } from '../types';
import { getCurrentUserId } from '../utils/max';
import BottomNavBar from '../components/BottomNavBar';
import ProfileIcon from '../components/ProfileIcon';
import FundCard from '../components/FundCard';
import SwipeableCard from '../components/SwipeableCard';
import { HeartIcon } from '../components/icons';
import './CharityPage.css';

const CharityPage = () => {
  const [funds, setFunds] = useState<CharityFund[]>([]);
  const [mode, setMode] = useState<'blocks' | 'cards'>('cards');
  const [currentCardIndex, setCurrentCardIndex] = useState(0);
  const [showDonateModal, setShowDonateModal] = useState(false);
  const [showTopUpModal, setShowTopUpModal] = useState(false);
  const [selectedFund, setSelectedFund] = useState<string | null>(null);
  const [amount, setAmount] = useState('');
  const [topUpAmount, setTopUpAmount] = useState('');
  const [loading, setLoading] = useState(true);
  const [error, setError] = useState<string | null>(null);
  const [userProfile, setUserProfile] = useState<ExtendedUserProfile | null>(null);
  const userId = getCurrentUserId() || '';

  useEffect(() => {
    fetchFunds();
    fetchUserProfile();
  }, []);

  const fetchFunds = async () => {
    try {
      setLoading(true);
      setError(null);
      const data = await getFunds(undefined, 'active', 20, 0);
      setFunds(data.items || []);
    } catch (error: any) {
      setError(error.response?.data?.error || error.message || 'Ошибка загрузки фондов');
    } finally {
      setLoading(false);
    }
  };

  const fetchUserProfile = async () => {
    if (!userId) return;
    try {
      const profile = await getExtendedProfile(userId);
      setUserProfile(profile);
    } catch (error) {
    }
  };

  const handleDonate = (fundId: string) => {
    setSelectedFund(fundId);
    setShowDonateModal(true);
  };

  const handleSwipeLeft = () => {
    if (currentCardIndex < funds.length - 1) {
      setCurrentCardIndex(currentCardIndex + 1);
    }
  };

  const handleSwipeRight = () => {
    if (currentCardIndex < funds.length) {
      handleDonate(funds[currentCardIndex].id);
    }
  };

  const handleModeChange = (newMode: 'blocks' | 'cards') => {
    setMode(newMode);
    setCurrentCardIndex(0);
  };

  const submitDonation = async () => {
    if (!selectedFund || !amount) return;
    
    const donationAmount = parseInt(amount);
    if (isNaN(donationAmount) || donationAmount <= 0) {
      alert('Введите корректную сумму');
      return;
    }

    try {
      await donate(userId, selectedFund, donationAmount);
      alert('Донат успешно отправлен!');
      setShowDonateModal(false);
      setAmount('');
      if (mode === 'cards') {
        handleSwipeLeft();
      }
      await fetchUserProfile();
    } catch (error: any) {
      let errorMessage = 'Ошибка при отправке доната';
      
      if (error.response?.data) {
        const errorData = error.response.data;
        if (errorData.error === 'insufficient balance') {
          errorMessage = 'Недостаточно средств на балансе для благотворительности';
        } else if (errorData.message) {
          if (errorData.message.includes('not found')) {
            errorMessage = 'Фонд не найден';
          } else if (errorData.message.includes('invalid')) {
            errorMessage = 'Некорректные данные';
          } else {
            errorMessage = errorData.message;
          }
        }
      } else if (error.message) {
        errorMessage = error.message;
      }
      
      alert(errorMessage);
    }
  };

  const handleTopUp = () => {
    setShowTopUpModal(true);
  };

  const submitTopUp = async () => {
    if (!topUpAmount) return;
    
    const amount = parseInt(topUpAmount);
    if (isNaN(amount) || amount <= 0) {
      alert('Введите корректную сумму');
      return;
    }

    try {
      const response = await topUpCharity(userId, amount);
      alert(`Баланс пополнен! Новый баланс: ${response.new_balance}`);
      setShowTopUpModal(false);
      setTopUpAmount('');
      await fetchUserProfile();
    } catch (error: any) {
      let errorMessage = 'Ошибка пополнения баланса';
      
      if (error.response?.data) {
        const errorData = error.response.data;
        if (errorData.message) {
          errorMessage = errorData.message;
        }
      } else if (error.message) {
        errorMessage = error.message;
      }
      
      alert(errorMessage);
    }
  };

  return (
    <div className="charity-page">
      <ProfileIcon />
      
      <div className="charity-content">
        <div className="charity-header">
          <button className="topup-button" onClick={handleTopUp}>
            + Пополнить
          </button>
        </div>

        <div className="mode-selector">
          <button 
            className={mode === 'blocks' ? 'active' : ''}
            onClick={() => handleModeChange('blocks')}
          >
            Список
          </button>
          <button 
            className={mode === 'cards' ? 'active' : ''}
            onClick={() => handleModeChange('cards')}
          >
            Карточки
          </button>
        </div>

        {loading && (
          <div className="loading-message">Загрузка фондов...</div>
        )}
        
        {error && (
          <div className="error-message">
            {error}
            <button onClick={fetchFunds} style={{ marginTop: '10px', padding: '8px 16px' }}>
              Попробовать снова
            </button>
          </div>
        )}

        {!loading && !error && funds.length === 0 && (
          <div className="empty-message">Фонды не найдены</div>
        )}

        {!loading && !error && mode === 'blocks' && (
          <div className={`funds-container ${mode}`}>
            {funds.map(fund => (
              <FundCard key={fund.id} fund={fund} onDonate={handleDonate} />
            ))}
          </div>
        )}

        {!loading && !error && mode === 'cards' && (
          <>
            <div className="cards-container">
              {currentCardIndex < funds.length ? (
                <>
                  {funds.slice(currentCardIndex, currentCardIndex + 3).map((fund, index) => (
                    <SwipeableCard
                      key={fund.id}
                      fund={fund}
                      onSwipeLeft={handleSwipeLeft}
                      onSwipeRight={handleSwipeRight}
                      zIndex={funds.length - currentCardIndex - index}
                    />
                  ))}
                  {currentCardIndex >= funds.length && (
                    <div className="cards-empty">
                      <p>Все фонды просмотрены</p>
                      <button onClick={() => setCurrentCardIndex(0)}>
                        Начать заново
                      </button>
                    </div>
                  )}
                </>
              ) : (
                <div className="cards-empty">
                  <p>Все фонды просмотрены</p>
                  <button onClick={() => setCurrentCardIndex(0)}>
                    Начать заново
                  </button>
                </div>
              )}
            </div>
            {currentCardIndex < funds.length && (
              <div className="cards-hint">
                <div className="cards-hint-content">
                  <div className="cards-hint-arrow left">←</div>
                  <span className="cards-hint-text">Пропустить</span>
                </div>
                <div className="cards-hint-content">
                  <span className="cards-hint-text">Поддержать</span>
                  <div className="cards-hint-arrow right">→</div>
                </div>
              </div>
            )}
          </>
        )}
      </div>

      {showDonateModal && (
        <div className="modal-overlay" onClick={() => setShowDonateModal(false)}>
          <div className="modal-content" onClick={e => e.stopPropagation()}>
            <button className="modal-close" onClick={() => setShowDonateModal(false)}>×</button>
            <h3>Сделать пожертвование</h3>
            {userProfile && (
              <div className="modal-balance-info">
                <div className="balance-item">
                  <span className="balance-label">Доступно для пожертвования:</span>
                  <span className="balance-value">
                    {userProfile.personal_points + userProfile.charity_points}
                  </span>
                </div>
                <div className="balance-breakdown">
                  <span className="balance-breakdown-item">
                    <span className="balance-icon">🌱</span>
                    <span className="balance-breakdown-label">Ростки:</span>
                    <span className="balance-breakdown-value">{userProfile.personal_points}</span>
                  </span>
                  <span className="balance-breakdown-item">
                    <HeartIcon size={16} color="var(--color-text-secondary)" />
                    <span className="balance-breakdown-label">Сердечки:</span>
                    <span className="balance-breakdown-value">{userProfile.charity_points}</span>
                  </span>
                </div>
                <div className="balance-total">
                  <span className="balance-total-label">Итого:</span>
                  <span className="balance-total-value">
                    {userProfile.personal_points + userProfile.charity_points}
                  </span>
                </div>
              </div>
            )}
            <div className="modal-input-group">
              <label>Сумма пожертвования</label>
              <input
                type="number"
                placeholder="Введите сумму"
                value={amount}
                onChange={e => setAmount(e.target.value)}
                min="1"
              />
            </div>
            <button className="modal-submit-button" onClick={submitDonation}>
              Пожертвовать
            </button>
          </div>
        </div>
      )}

      {showTopUpModal && (
        <div className="modal-overlay" onClick={() => setShowTopUpModal(false)}>
          <div className="modal-content" onClick={e => e.stopPropagation()}>
            <button className="modal-close" onClick={() => setShowTopUpModal(false)}>×</button>
            <h3>Пополнить баланс</h3>
            {userProfile && (
              <div className="modal-balance-info">
                <div className="balance-item">
                  <span className="balance-label">Текущий баланс:</span>
                  <span className="balance-value">
                    <HeartIcon size={18} color="var(--color-primary)" />
                    {userProfile.charity_points}
                  </span>
                </div>
              </div>
            )}
            <div className="modal-input-group">
              <label>Сумма пополнения</label>
              <input
                type="number"
                placeholder="Введите сумму"
                value={topUpAmount}
                onChange={e => setTopUpAmount(e.target.value)}
                min="1"
              />
            </div>
            <button className="modal-submit-button" onClick={submitTopUp}>
              Пополнить
            </button>
          </div>
        </div>
      )}

      <BottomNavBar />
    </div>
  );
};

export default CharityPage;

