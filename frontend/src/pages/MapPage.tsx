import { useEffect, useState, useRef } from 'react';
import { useNavigate } from 'react-router-dom';
import { getFandomats } from '../services/api';
import { Fandomat } from '../types';
import BottomNavBar from '../components/BottomNavBar';
import { LocationIcon, RecycleIcon } from '../components/icons';
import './MapPage.css';

declare global {
  interface Window {
    ymaps: any;
  }
}

const loadYandexMapsScript = (): Promise<void> => {
  return new Promise((resolve, reject) => {
    if (window.ymaps && window.ymaps.ready) {
      resolve();
      return;
    }

    const existingScript = document.querySelector('script[src*="api-maps.yandex.ru"]');
    if (existingScript) {
      let attempts = 0;
      const maxAttempts = 100;
      const checkInterval = setInterval(() => {
        attempts++;
        if (window.ymaps && window.ymaps.ready) {
          clearInterval(checkInterval);
          resolve();
        } else if (attempts >= maxAttempts) {
          clearInterval(checkInterval);
          reject(new Error('Yandex Maps script loading timeout'));
        }
      }, 100);
      return;
    }

    const script = document.createElement('script');
    script.src = 'https://api-maps.yandex.ru/2.1/?apikey=fbf3bf84-f1c2-4b5d-9b92-a8125584dd99&lang=ru_RU';
    script.async = true;
    script.onload = () => {
      let attempts = 0;
      const maxAttempts = 100;
      const checkInterval = setInterval(() => {
        attempts++;
        if (window.ymaps && window.ymaps.ready) {
          clearInterval(checkInterval);
          resolve();
        } else if (attempts >= maxAttempts) {
          clearInterval(checkInterval);
          reject(new Error('Yandex Maps script loaded but ymaps is not available'));
        }
      }, 100);
    };
    script.onerror = () => {
      reject(new Error('Failed to load Yandex Maps script'));
    };
    document.head.appendChild(script);
  });
};

const MapPage = () => {
  const navigate = useNavigate();
  const mapRef = useRef<HTMLDivElement>(null);
  const mapInstanceRef = useRef<any>(null);
  const objectManagerRef = useRef<any>(null);
  const [fandomats, setFandomats] = useState<Fandomat[]>([]);
  const [loading, setLoading] = useState(true);
  const [mapLoaded, setMapLoaded] = useState(false);
  const [selectedFandomat, setSelectedFandomat] = useState<Fandomat | null>(null);

  useEffect(() => {
    const loadFandomats = async () => {
      try {
        const data = await getFandomats();
        setFandomats(data.items);
      } catch (error: any) {
      } finally {
        setLoading(false);
      }
    };

    loadFandomats();
  }, []);

  useEffect(() => {
    if (loading || fandomats.length === 0) return;
    if (!mapRef.current) return;

    const initMap = async () => {
      try {
        await loadYandexMapsScript();

        if (!window.ymaps) {
          return;
        }

        window.ymaps.ready(() => {
          if (!mapRef.current) return;

          if (mapInstanceRef.current) {
            mapInstanceRef.current.destroy();
          }

          const map = new window.ymaps.Map('map', {
            center: [55.7558, 37.6173],
            zoom: 11,
            controls: ['zoomControl', 'fullscreenControl', 'geolocationControl']
          });

          mapInstanceRef.current = map;

          const objectManager = new window.ymaps.ObjectManager({
            clusterize: true,
            gridSize: 64,
            clusterDisableClickZoom: true
          });

          objectManager.objects.options.set('preset', 'islands#greenDotIcon');
          objectManager.clusters.options.set('preset', 'islands#greenClusterIcons');

          map.geoObjects.add(objectManager);
          objectManagerRef.current = objectManager;

          objectManager.objects.events.add('click', (e: any) => {
            const objectId = e.get('objectId');
            const obj = objectManager.objects.getById(objectId);
            if (obj) {
              const fandomat = fandomats.find(f => f.id === parseInt(objectId));
              if (fandomat) {
                setSelectedFandomat(fandomat);
              }
            }
          });

          const features = fandomats.map(fandomat => ({
            type: 'Feature',
            id: fandomat.id,
            geometry: {
              type: 'Point',
              coordinates: [fandomat.lat, fandomat.lng]
            },
            properties: {
              balloonContentHeader: `<div class="fandomat-balloon-header">Фандомат #${fandomat.id}</div>`,
              balloonContentBody: `<div class="fandomat-balloon-body">${fandomat.address || 'Адрес не указан'}</div>`,
              clusterCaption: `Фандомат #${fandomat.id}`,
              hintContent: fandomat.address || `Фандомат #${fandomat.id}`
            }
          }));

          objectManager.add({
            type: 'FeatureCollection',
            features: features
          });

          if (fandomats.length > 0) {
            const bounds = fandomats.reduce((acc, f) => {
              return [
                [Math.min(acc[0][0], f.lat), Math.min(acc[0][1], f.lng)],
                [Math.max(acc[1][0], f.lat), Math.max(acc[1][1], f.lng)]
              ];
            }, [[fandomats[0].lat, fandomats[0].lng], [fandomats[0].lat, fandomats[0].lng]]);

            map.setBounds([
              [bounds[0][0], bounds[0][1]],
              [bounds[1][0], bounds[1][1]]
            ], {
              checkZoomRange: true,
              duration: 500
            });
          }

          setMapLoaded(true);
        });
      } catch (error) {
      }
    };

    initMap();

    return () => {
      if (mapInstanceRef.current) {
        try {
          mapInstanceRef.current.destroy();
        } catch (e) {
        }
      }
    };
  }, [loading, fandomats]);

  return (
    <div className="map-page">
      <div className="map-header">
        <button className="map-back-button" onClick={() => navigate('/')}>
          ← Назад
        </button>
      </div>

      <div className="map-content">
        {loading ? (
          <div className="loading-overlay">
            Загрузка данных...
          </div>
        ) : (
          <div className="map-container-wrapper">
            <div id="map" ref={mapRef} className="map-container"></div>
            {!mapLoaded && (
              <div className="map-loading-overlay">
                Загрузка карты...
              </div>
            )}
            {selectedFandomat && (
              <div className="fandomat-balloon-overlay">
                <div className="fandomat-balloon-card">
                  <button className="balloon-close" onClick={() => setSelectedFandomat(null)}>×</button>
                  <div className="fandomat-balloon-header">
                    <div className="fandomat-icon-wrapper-small">
                      <RecycleIcon size={24} color="var(--color-primary)" />
                    </div>
                    <h3>Фандомат #{selectedFandomat.id}</h3>
                  </div>
                  <div className="fandomat-balloon-address">
                    <LocationIcon size={16} color="var(--color-text-secondary)" />
                    <span>{selectedFandomat.address || 'Адрес не указан'}</span>
                  </div>
                </div>
              </div>
            )}
          </div>
        )}
      </div>

      <BottomNavBar />
    </div>
  );
};

export default MapPage;


