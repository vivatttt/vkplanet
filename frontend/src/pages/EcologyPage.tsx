import { useState, useEffect } from 'react';
import { useNavigate } from 'react-router-dom';
import { getExtendedProfile, scanQR } from '../services/api';
import { ExtendedUserProfile } from '../types';
import { getCurrentUserId } from '../utils/max';
import BottomNavBar from '../components/BottomNavBar';
import ProfileIcon from '../components/ProfileIcon';
import QRScanner from '../components/QRScanner';
import { QRIcon, TrophyIcon, EcologyIcon, MapIcon } from '../components/icons';
import './EcologyPage.css';

const EcologyPage = () => {
  const navigate = useNavigate();
  const [profile, setProfile] = useState<ExtendedUserProfile | null>(null);
  const [showScanner, setShowScanner] = useState(false);
  const [message, setMessage] = useState<string | null>(null);
  const userId = getCurrentUserId() || '';

  useEffect(() => {
    fetchProfile();
  }, []);

  const fetchProfile = async () => {
    try {
      const data = await getExtendedProfile(userId);
      setProfile(data);
    } catch (error) {
    }
  };

  const handleScan = async (qrData: any) => {
    if (!qrData || qrData === undefined || qrData === null) {
      setMessage('Ошибка: QR-код не был отсканирован');
      setShowScanner(false);
      return;
    }
    
    try {
      let qrString: string;
      
      if (typeof qrData === 'object' && qrData !== null) {
        if (qrData.data !== undefined) {
          qrString = typeof qrData.data === 'string' ? qrData.data : JSON.stringify(qrData.data);
        } else if (qrData.text !== undefined) {
          qrString = typeof qrData.text === 'string' ? qrData.text : JSON.stringify(qrData.text);
        } else if (qrData.value !== undefined) {
          qrString = typeof qrData.value === 'string' ? qrData.value : JSON.stringify(qrData.value);
        } else if (qrData.schemaVersion !== undefined) {
          qrString = JSON.stringify(qrData);
        } else {
          const stringified = JSON.stringify(qrData, null, 2);
          if (stringified === '{}' || stringified === 'null') {
            qrString = qrData.toString();
          } else {
            qrString = stringified;
          }
        }
      } else {
        qrString = String(qrData);
      }
      
      let qrCodeBase64 = qrString.trim();
      
      if (qrCodeBase64.startsWith('{') || qrCodeBase64.startsWith('[')) {
        try {
          const parsed = JSON.parse(qrCodeBase64);
          if (parsed && typeof parsed === 'object' && parsed.schemaVersion && parsed.sessionGuid) {
            qrCodeBase64 = btoa(JSON.stringify(parsed));
          } else {
            throw new Error('Invalid QR code format: missing schemaVersion or sessionGuid');
          }
        } catch (e: any) {
          setMessage(`Неверный формат QR-кода: ${e.message}`);
          setShowScanner(false);
          return;
        }
      } else if (qrCodeBase64.match(/^[A-Za-z0-9+/=]+$/)) {
        try {
          const decoded = atob(qrCodeBase64);
          const parsed = JSON.parse(decoded);
          if (parsed && typeof parsed === 'object' && parsed.schemaVersion && parsed.sessionGuid) {
            qrCodeBase64 = btoa(JSON.stringify(parsed));
          }
        } catch (e: any) {
          setMessage(`Ошибка обработки QR-кода: ${e.message}`);
          setShowScanner(false);
          return;
        }
      } else {
        setMessage('Неверный формат QR-кода. Ожидается JSON или base64 строка.');
        setShowScanner(false);
        return;
      }
      
      const result = await scanQR(userId, qrCodeBase64);
      setMessage(result.message);
      setShowScanner(false);
      fetchProfile();
    } catch (error: any) {
      const errorMessage = error.response?.data?.message || error.message || 'Ошибка сканирования';
      setMessage(`Ошибка: ${errorMessage}`);
      setShowScanner(false);
    }
  };

  return (
    <div className="ecology-page">
      <ProfileIcon />
      
      <div className="ecology-content">
        <button className="scan-button" onClick={() => setShowScanner(true)}>
          <QRIcon size={28} color="white" />
          <span>Сканировать QR-код</span>
        </button>

        {message && (
          <div className="message-box">{message}</div>
        )}

        {profile && (
          <>
            <div className="ecology-summary">
              <div className="summary-card primary">
                <div className="summary-icon">
                  <EcologyIcon size={32} color="var(--color-primary)" />
                </div>
                <div className="summary-content">
                  <div className="summary-value">{profile.plastic_count + profile.aluminium_count}</div>
                  <div className="summary-label">Банок и бутылок сдано</div>
                </div>
              </div>

              <div className="summary-stats">
                <div className="summary-mini">
                  <TrophyIcon size={20} color="var(--color-gold)" />
                  <span>#{profile.rank.rank}</span>
                </div>
                <div className="summary-mini">
                  <span className="level-badge">Ур. {profile.eco_level.level}</span>
                  <span>{profile.eco_level.title}</span>
                </div>
              </div>
            </div>

            <button className="map-button" onClick={() => navigate('/map')}>
              <MapIcon size={20} color="white" />
              <span>Найти фандомат</span>
            </button>
          </>
        )}
      </div>

      {showScanner && (
        <QRScanner 
          onScan={handleScan}
          onClose={() => setShowScanner(false)}
        />
      )}

      <BottomNavBar />
    </div>
  );
};

export default EcologyPage;

