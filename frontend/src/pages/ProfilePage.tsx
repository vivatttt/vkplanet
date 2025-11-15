import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { ExtendedUserProfile } from '../types';
import { getExtendedProfile } from '../services/api';
import { getCurrentUserId } from '../utils/max';
import LevelProgressBar from '../components/LevelProgressBar';
import { BottleIcon, TrophyIcon, HeartIcon } from '../components/icons';
import './ProfilePage.css';

const ProfilePage = () => {
  const navigate = useNavigate();
  const [profile, setProfile] = useState<ExtendedUserProfile | null>(null);
  const [loading, setLoading] = useState(true);

  const userId = getCurrentUserId() || '';

  useEffect(() => {
    const fetchProfile = async () => {
      try {
        const data = await getExtendedProfile(userId);
        setProfile(data);
      } catch (error) {
      } finally {
        setLoading(false);
      }
    };

    fetchProfile();
  }, [userId]);

  if (loading) {
    return <div className="loading">Загрузка...</div>;
  }

  if (!profile) {
    return <div className="loading">Профиль не найден</div>;
  }

  return (
    <div className="profile-page">
      <div className="profile-content">
        <button className="back-button" onClick={() => navigate(-1)}>
          ← Назад
        </button>
        <div className="profile-id">
          <span className="id-label">ID:</span>
          <span className="id-value">{profile.identifier}</span>
        </div>

        <div className="balances">
          <div className="balance-card">
            <div className="balance-content">
              <div className="balance-value">{profile.personal_points} 🌱</div>
              <div className="balance-description">
                Для покупок и благотворительности
              </div>
            </div>
          </div>

          <div className="balance-card charity">
            <div className="balance-content">
              <div className="balance-value">{profile.charity_points} 🤍</div>
              <div className="balance-description">
                Только для пожертвований в благотворительные фонды
              </div>
            </div>
          </div>
        </div>

        <div className="stats-section">
          <div className="stat-block recycling">
            <div className="stat-block-icon">
              <BottleIcon size={28} color="var(--color-primary)" />
            </div>
            <div className="stat-block-content">
              <div className="stat-block-value">
                {profile.plastic_count + profile.aluminium_count}
              </div>
              <div className="stat-block-label-row">
                <div className="stat-block-label">Банок и бутылок</div>
                <div className="stat-block-rank">
                  <TrophyIcon size={16} color="var(--color-gold)" />
                  <span>#{profile.rank.rank} место в рейтинге</span>
                </div>
              </div>
            </div>
          </div>

          <div className="stat-block charity-block">
            <div className="stat-block-icon">
              <HeartIcon size={28} color="var(--color-primary)" filled={true} />
            </div>
            <div className="stat-block-content">
              <div className="stat-block-value">
                {profile.donation_stats.total_donated}
              </div>
              <div className="stat-block-label">Баллов отправлено</div>
            </div>
          </div>
        </div>

        <LevelProgressBar levelInfo={profile.eco_level} type="ecology" />
        <LevelProgressBar levelInfo={profile.charity_level} type="charity" />
      </div>
    </div>
  );
};

export default ProfilePage;
