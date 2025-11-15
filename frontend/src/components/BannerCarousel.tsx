import { useState, useEffect } from 'react';
import { GlobalStats } from '../types';
import './BannerCarousel.css';

interface BannerCarouselProps {
  stats: GlobalStats | null;
}

interface Banner {
  id: number;
  type: 'stats' | 'quote';
  content: {
    main: string;
    secondary?: string;
    description?: string;
  };
  color: 'green' | 'purple' | 'blue';
}

const BannerCarousel = ({ stats }: BannerCarouselProps) => {
  const [currentIndex, setCurrentIndex] = useState(0);

  const calculateDays = () => {
    const startDate = new Date('2024-01-01');
    const now = new Date();
    const diffTime = Math.abs(now.getTime() - startDate.getTime());
    const diffDays = Math.ceil(diffTime / (1000 * 60 * 60 * 24));
    return diffDays;
  };

  const days = calculateDays();
  const totalFunds = stats?.total_donations || 0;
  const totalAmount = stats?.total_donations_amount || 0;
  const totalUsers = stats?.total_users || 0;

  const getDaysText = (daysCount: number) => {
    const lastDigit = daysCount % 10;
    const lastTwoDigits = daysCount % 100;
    
    if (lastTwoDigits >= 11 && lastTwoDigits <= 19) {
      return `${daysCount} дней`;
    }
    if (lastDigit === 1) {
      return `${daysCount} день`;
    }
    if (lastDigit >= 2 && lastDigit <= 4) {
      return `${daysCount} дня`;
    }
    return `${daysCount} дней`;
  };

  const banners: Banner[] = [
    {
      id: 1,
      type: 'stats',
      content: {
        main: `${(stats?.total_aluminium_count || 0).toLocaleString()} банок\nи ${(stats?.total_plastic_count || 0).toLocaleString()} бутылок`,
        secondary: `собрали за ${getDaysText(days)}`,
      },
      color: 'green',
    },
    {
      id: 2,
      type: 'stats',
      content: {
        main: `${totalFunds.toLocaleString()} фондов`,
        secondary: `поддержали ${totalAmount.toLocaleString()} рублями`,
      },
      color: 'purple',
    },
    {
      id: 3,
      type: 'stats',
      content: {
        main: `${totalUsers.toLocaleString()} участников`,
        secondary: `присоединились к проекту за ${getDaysText(days)}`,
      },
      color: 'blue',
    },
    {
      id: 4,
      type: 'quote',
      content: {
        main: 'Не нужно больших дел. Нужно большое сердце',
        description: 'Помочь благотворительным фондам можно не тратя деньги',
      },
      color: 'purple',
    },
    {
      id: 5,
      type: 'quote',
      content: {
        main: 'Единственная ошибка — ничего не делать',
        description: 'Здоровье планеты только в наших руках. Каждая сданная крышечка важна',
      },
      color: 'green',
    },
  ];

  useEffect(() => {
    const interval = setInterval(() => {
      setCurrentIndex((prev) => (prev + 1) % banners.length);
    }, 5000);

    return () => clearInterval(interval);
  }, [banners.length]);

  const goToSlide = (index: number) => {
    setCurrentIndex(index);
  };

  return (
    <div className="banner-carousel">
      <div className="banner-container">
        {banners.map((banner, index) => (
          <div
            key={banner.id}
            className={`banner-slide ${banner.color} ${index === currentIndex ? 'active' : ''}`}
          >
            <div className="banner-content">
              <div className="banner-main">{banner.content.main}</div>
              {banner.content.secondary && (
                <div className="banner-secondary">{banner.content.secondary}</div>
              )}
              {banner.content.description && (
                <div className="banner-description">{banner.content.description}</div>
              )}
            </div>
          </div>
        ))}
      </div>
      <div className="banner-dots">
        {banners.map((_, index) => (
          <button
            key={index}
            className={`banner-dot ${index === currentIndex ? 'active' : ''}`}
            onClick={() => goToSlide(index)}
            aria-label={`Перейти к слайду ${index + 1}`}
          />
        ))}
      </div>
    </div>
  );
};

export default BannerCarousel;

