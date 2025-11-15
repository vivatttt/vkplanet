import { useState, useEffect } from 'react';
import { getExtendedProfile, purchaseProduct } from '../services/api';
import { VKProduct, ExtendedUserProfile, PurchaseRequest } from '../types';
import { getCurrentUserId, openMaxLink } from '../utils/max';
import BottomNavBar from '../components/BottomNavBar';
import ProfileIcon from '../components/ProfileIcon';
import './CatalogPage.css';

const VK_PRODUCTS: VKProduct[] = [
  {
    id: 'vk_music_3m',
    name: 'VK Музыка',
    description: 'Подписка на 3 месяца',
    price: 300,
    serviceType: 'vk_music',
    durationMonths: 3,
    imageUrl: `${import.meta.env.BASE_URL}vk-music.png`,
  },
  {
    id: 'vk_play_500',
    name: 'VK Play',
    description: '500 баллов',
    price: 500,
    serviceType: 'vk_play',
    durationMonths: 1,
    imageUrl: `${import.meta.env.BASE_URL}vk-play.png`,
  },
  {
    id: 'vk_education',
    name: 'VK Education',
    description: 'Образовательные программы',
    price: 0,
    serviceType: 'vk_education',
    durationMonths: 0,
    imageUrl: `${import.meta.env.BASE_URL}vk-education.png`,
    externalUrl: 'https://education.vk.company',
  },
];

const CatalogPage = () => {
  const userId = getCurrentUserId() || '';
  const [userProfile, setUserProfile] = useState<ExtendedUserProfile | null>(null);
  const [loading, setLoading] = useState(true);
  const [purchasing, setPurchasing] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    fetchUserProfile();
  }, []);

  const fetchUserProfile = async () => {
    if (!userId) return;
    try {
      const profile = await getExtendedProfile(userId);
      setUserProfile(profile);
    } catch (error) {
    } finally {
      setLoading(false);
    }
  };

  const handlePurchase = async (product: VKProduct) => {
    if (!userId) {
      alert('Пользователь не найден');
      return;
    }

    if (userProfile && userProfile.personal_points < product.price) {
      alert('Недостаточно ростков для покупки');
      return;
    }

    if (!confirm(`Купить "${product.name}" за ${product.price} ростков?`)) {
      return;
    }

    setPurchasing(product.id);
    setError(null);

    try {
      const purchaseRequest: PurchaseRequest = {
        service_type: product.serviceType,
        duration_months: product.durationMonths || 1,
        amount: product.price,
      };

      await purchaseProduct(userId, purchaseRequest);
      alert('Покупка успешно совершена!');
      await fetchUserProfile();
    } catch (error: any) {
      let errorMessage = 'Ошибка при покупке';
      
      if (error.response?.data) {
        const errorData = error.response.data;
        if (errorData.error === 'insufficient balance') {
          errorMessage = 'Недостаточно ростков на балансе';
        } else if (errorData.message) {
          errorMessage = errorData.message;
        }
      } else if (error.message) {
        errorMessage = error.message;
      }
      
      setError(errorMessage);
      alert(errorMessage);
    } finally {
      setPurchasing(null);
    }
  };

  if (loading) {
    return (
      <div className="catalog-page">
        <ProfileIcon />
        <div className="loading">Загрузка...</div>
        <BottomNavBar />
      </div>
    );
  }

  return (
    <div className="catalog-page">
      <ProfileIcon />
      
      <div className="catalog-content">
        <div className="catalog-header">
          <h1>Каталог продуктов VK</h1>
          {userProfile && (
            <div className="catalog-balance">
              <span className="balance-icon">🌱</span>
              <span className="balance-label">Доступно:</span>
              <span className="balance-value">{userProfile.personal_points}</span>
            </div>
          )}
        </div>

        {error && (
          <div className="error-message">
            {error}
          </div>
        )}

        <div className="products-grid">
          {VK_PRODUCTS.map((product) => (
            <div key={product.id} className="product-card">
              <div className="product-logo-wrapper">
                <img 
                  src={product.imageUrl} 
                  alt={product.name}
                  className="product-logo"
                  onError={(e) => {
                    const target = e.target as HTMLImageElement;
                    target.style.display = 'none';
                    const placeholder = target.nextElementSibling as HTMLElement;
                    if (placeholder) placeholder.style.display = 'flex';
                  }}
                />
                <div className="product-logo-placeholder" style={{ display: 'none' }}>
                  <span className="product-placeholder-icon">🎁</span>
                </div>
              </div>
              <div className="product-info">
                <h3 className="product-name">{product.name}</h3>
                <p className="product-description">{product.description}</p>
                {product.price > 0 && (
                  <div className="product-price">
                    <span className="price-icon">🌱</span>
                    <span className="price-value">{product.price}</span>
                  </div>
                )}
              </div>
              {product.externalUrl ? (
                <button
                  className="product-link-button"
                  onClick={() => openMaxLink(product.externalUrl!)}
                >
                  <span>Перейти</span>
                  <span className="link-icon">↗</span>
                </button>
              ) : (
                <button
                  className={`product-buy-button ${userProfile && userProfile.personal_points < product.price ? 'disabled' : ''}`}
                  onClick={() => handlePurchase(product)}
                  disabled={purchasing === product.id || (userProfile !== null && userProfile.personal_points < product.price)}
                >
                  {purchasing === product.id ? 'Покупка...' : 'Купить'}
                </button>
              )}
            </div>
          ))}
        </div>
      </div>

      <BottomNavBar />
    </div>
  );
};

export default CatalogPage;
