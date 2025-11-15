import { useEffect, useRef, useState } from 'react';
import { Html5Qrcode } from 'html5-qrcode';
import { scanQRCodeWithMax, isMaxEnvironment } from '../utils/max';
import './QRScanner.css';

interface QRScannerProps {
  onScan: (data: string) => void;
  onClose: () => void;
}

const QRScanner = ({ onScan, onClose }: QRScannerProps) => {
  const [error, setError] = useState<string | null>(null);
  const [isMaxScanning, setIsMaxScanning] = useState(false);
  const scannerRef = useRef<Html5Qrcode | null>(null);
  const isScanning = useRef(false);

  useEffect(() => {
    if (isMaxEnvironment()) {
      handleMaxScan();
    } else {
      startHtml5Scanner();
    }

    return () => {
      stopScanner();
    };
  }, []);

  const handleMaxScan = async () => {
    setIsMaxScanning(true);
    try {
      const qrData = await scanQRCodeWithMax(true);
      if (!qrData || qrData === undefined || qrData === null) {
        setError('QR-код не был отсканирован');
        return;
      }
      
      let qrString: string;
      if (typeof qrData === 'string') {
        if (qrData === '[object Object]') {
          setError('Ошибка: данные QR-кода не были правильно обработаны');
          return;
        }
        qrString = qrData;
      } else if (typeof qrData === 'object' && qrData !== null) {
        const obj = qrData as any;
        
        if (obj.data !== undefined && obj.data !== null) {
          qrString = typeof obj.data === 'string' ? obj.data : JSON.stringify(obj.data);
        } else if (obj.text !== undefined && obj.text !== null) {
          qrString = typeof obj.text === 'string' ? obj.text : JSON.stringify(obj.text);
        } else if (obj.value !== undefined && obj.value !== null) {
          qrString = typeof obj.value === 'string' ? obj.value : JSON.stringify(obj.value);
        } else if (obj.code !== undefined && obj.code !== null) {
          qrString = typeof obj.code === 'string' ? obj.code : JSON.stringify(obj.code);
        } else if (obj.schemaVersion !== undefined) {
          qrString = JSON.stringify(obj);
        } else {
          const stringified = JSON.stringify(obj);
          if (stringified === '{}' || stringified === 'null') {
            setError('Ошибка: не удалось обработать данные QR-кода');
            return;
          }
          qrString = stringified;
        }
      } else {
        qrString = String(qrData);
        if (qrString === '[object Object]') {
          setError('Ошибка: данные QR-кода не были правильно обработаны');
          return;
        }
      }
      onScan(qrString);
      onClose();
    } catch (err: any) {
      if (err?.error?.code === 'client.open_code_reader.cancelled') {
        onClose();
      } else if (err?.error?.code === 'client.open_code_reader.permission_denied') {
        setError('Необходимо разрешение на использование камеры');
      } else if (err?.error?.code === 'client.open_code_reader.not_supported') {
        setError('Камера недоступна на этом устройстве');
        startHtml5Scanner();
      } else {
        setError('Ошибка сканирования QR-кода');
        startHtml5Scanner();
      }
    } finally {
      setIsMaxScanning(false);
    }
  };

  const startHtml5Scanner = async () => {
    if (isScanning.current) return;

    try {
      const scanner = new Html5Qrcode('qr-reader');
      scannerRef.current = scanner;

      await scanner.start(
        { facingMode: 'environment' },
        {
          fps: 10,
          qrbox: { width: 250, height: 250 },
        },
        (decodedText) => {
          if (decodedText && decodedText.trim()) {
            onScan(decodedText.trim());
            stopScanner();
          }
        },
        () => {}
      );

      isScanning.current = true;
    } catch (err) {
      setError('Не удалось запустить камеру. Проверьте разрешения.');
    }
  };

  const stopScanner = () => {
      if (scannerRef.current && isScanning.current) {
      scannerRef.current.stop().then(() => {
        scannerRef.current?.clear();
        isScanning.current = false;
      }).catch(() => {});
    }
  };

  const handleClose = () => {
    stopScanner();
    onClose();
  };

  if (isMaxScanning) {
    return (
      <div className="qr-scanner-overlay">
        <div className="qr-scanner-container">
          <div className="qr-scanner-header">
            <h2>Сканировать QR-код</h2>
            <button className="close-button" onClick={handleClose}>✕</button>
          </div>
          <div className="qr-instructions">
            Откройте камеру MAX для сканирования QR-кода
          </div>
        </div>
      </div>
    );
  }

  return (
    <div className="qr-scanner-overlay">
      <div className="qr-scanner-container">
        <div className="qr-scanner-header">
          <h2>Сканировать QR-код</h2>
          <button className="close-button" onClick={handleClose}>✕</button>
        </div>
        {error ? (
          <div className="qr-error">{error}</div>
        ) : (
          <div id="qr-reader" className="qr-reader"></div>
        )}
        <div className="qr-instructions">
          Наведите камеру на QR-код автомата
        </div>
      </div>
    </div>
  );
};

export default QRScanner;

