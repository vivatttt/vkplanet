import { useState, useRef, useEffect } from 'react';
import { CharityFund } from '../types';
import { LocationIcon, ExternalLinkIcon } from './icons';
import './SwipeableCard.css';

interface SwipeableCardProps {
  fund: CharityFund;
  onSwipeLeft: () => void;
  onSwipeRight: () => void;
  zIndex: number;
}

const SwipeableCard = ({ fund, onSwipeLeft, onSwipeRight, zIndex }: SwipeableCardProps) => {
  const [position, setPosition] = useState({ x: 0, y: 0 });
  const [rotation, setRotation] = useState(0);
  const cardRef = useRef<HTMLDivElement>(null);
  const startPosRef = useRef({ x: 0, y: 0 });
  const isDraggingRef = useRef(false);
  const positionRef = useRef({ x: 0, y: 0 });

  const progress = (fund.collected_amount / fund.target_amount) * 100;

  const handleExternalLink = (e: React.MouseEvent) => {
    e.stopPropagation();
    e.preventDefault();
    if (fund.detail_url) {
      window.open(fund.detail_url, '_blank', 'noopener,noreferrer');
    }
  };

  useEffect(() => {
    const card = cardRef.current;
    if (!card) return;

    const handleStart = (clientX: number, clientY: number) => {
      isDraggingRef.current = true;
      startPosRef.current = { x: clientX, y: clientY };
    };

    const handleMove = (clientX: number, clientY: number) => {
      if (!isDraggingRef.current) return;

      const deltaX = clientX - startPosRef.current.x;
      const deltaY = clientY - startPosRef.current.y;

      positionRef.current = { x: deltaX, y: deltaY };
      setPosition({ x: deltaX, y: deltaY });
      setRotation(deltaX * 0.1);
    };

    const handleEnd = () => {
      if (!isDraggingRef.current) return;

      const threshold = 100;
      const currentPos = positionRef.current;
      const absX = Math.abs(currentPos.x);

      if (absX > threshold) {
        if (currentPos.x > 0) {
          onSwipeRight();
        } else {
          onSwipeLeft();
        }
        positionRef.current = { x: 0, y: 0 };
        setPosition({ x: 0, y: 0 });
        setRotation(0);
      } else {
        positionRef.current = { x: 0, y: 0 };
        setPosition({ x: 0, y: 0 });
        setRotation(0);
      }

      isDraggingRef.current = false;
    };

    const handleTouchStart = (e: TouchEvent) => {
      e.preventDefault();
      const touch = e.touches[0];
      handleStart(touch.clientX, touch.clientY);
    };

    const handleTouchMove = (e: TouchEvent) => {
      e.preventDefault();
      const touch = e.touches[0];
      handleMove(touch.clientX, touch.clientY);
    };

    const handleTouchEnd = () => {
      handleEnd();
    };

    const handleMouseDown = (e: MouseEvent) => {
      e.preventDefault();
      handleStart(e.clientX, e.clientY);
    };

    const handleMouseMove = (e: MouseEvent) => {
      handleMove(e.clientX, e.clientY);
    };

    const handleMouseUp = () => {
      handleEnd();
    };

    card.addEventListener('touchstart', handleTouchStart, { passive: false });
    card.addEventListener('touchmove', handleTouchMove, { passive: false });
    card.addEventListener('touchend', handleTouchEnd);
    card.addEventListener('mousedown', handleMouseDown);
    document.addEventListener('mousemove', handleMouseMove);
    document.addEventListener('mouseup', handleMouseUp);

    return () => {
      card.removeEventListener('touchstart', handleTouchStart);
      card.removeEventListener('touchmove', handleTouchMove);
      card.removeEventListener('touchend', handleTouchEnd);
      card.removeEventListener('mousedown', handleMouseDown);
      document.removeEventListener('mousemove', handleMouseMove);
      document.removeEventListener('mouseup', handleMouseUp);
    };
  }, [onSwipeLeft, onSwipeRight]);

  const opacity = Math.max(0.3, 1 - Math.abs(position.x) / 300);
  const scale = Math.max(0.9, 1 - Math.abs(position.x) / 1000);
  const isDragging = isDraggingRef.current;

  return (
    <div
      ref={cardRef}
      className="swipeable-card"
      style={{
        transform: `translate(${position.x}px, ${position.y}px) rotate(${rotation}deg) scale(${scale})`,
        opacity,
        zIndex,
        transition: isDragging ? 'none' : 'transform 0.3s ease, opacity 0.3s ease',
      }}
    >
      {position.x > 50 && (
        <div className="swipe-indicator swipe-right">✓</div>
      )}
      {position.x < -50 && (
        <div className="swipe-indicator swipe-left">✕</div>
      )}

      {fund.image_url && (
        <img src={fund.image_url} alt={fund.title} className="swipeable-card-image" />
      )}
      <div className="swipeable-card-content">
        <div className="swipeable-card-header">
          <div className="swipeable-card-amounts-compact">
            <span className="swipeable-card-amount-collected">{fund.collected_amount.toLocaleString()}</span>
            <span className="swipeable-card-amount-separator">/</span>
            <span className="swipeable-card-amount-target">{fund.target_amount.toLocaleString()}</span>
          </div>
        </div>
        <div className="swipeable-card-title-row">
          <h3 className="swipeable-card-title">{fund.title}</h3>
          {fund.detail_url && (
            <button
              className="swipeable-card-external-link"
              onClick={handleExternalLink}
              onMouseDown={(e) => e.stopPropagation()}
              onTouchStart={(e) => e.stopPropagation()}
              title="Открыть на vk dobro"
              aria-label="Открыть на vk dobro"
            >
              <ExternalLinkIcon size={18} color="var(--color-text-secondary)" />
            </button>
          )}
        </div>
        <p className="swipeable-card-city">
          <LocationIcon size={14} color="var(--color-text-secondary)" />
          <span>{fund.city}</span>
        </p>
        <p className="swipeable-card-description">{fund.description}</p>
        
        <div className="swipeable-card-progress">
          <div className="progress-bar">
            <div className="progress-fill" style={{ width: `${Math.min(progress, 100)}%` }} />
          </div>
        </div>
      </div>
    </div>
  );
};

export default SwipeableCard;
