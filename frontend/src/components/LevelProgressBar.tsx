import { UserLevelInfo } from '../types';
import { EcologyIcon, HeartIcon } from './icons';
import './LevelProgressBar.css';

interface LevelProgressBarProps {
  levelInfo: UserLevelInfo;
  type: 'ecology' | 'charity';
}

const LevelProgressBar = ({ levelInfo, type }: LevelProgressBarProps) => {
  const isEcology = type === 'ecology';
  const progressPercent = (levelInfo.current_value / levelInfo.next_threshold) * 100;
  const remaining = levelInfo.next_threshold - levelInfo.current_value;

  return (
    <div className={`level-progress-bar ${type}`}>
      <div className="level-header">
        <div className="level-icon">
          {isEcology ? (
            <EcologyIcon size={20} color="var(--color-primary)" />
          ) : (
            <HeartIcon size={20} color="var(--color-primary)" filled={true} />
          )}
        </div>
        <div className="level-title-text">
          <div className="level-title-main">{levelInfo.title}</div>
          <div className="level-subtitle">Уровень {levelInfo.level}</div>
        </div>
        {levelInfo.next_reward > 0 && (
          <div className="level-reward">
            <span className="reward-value">+{levelInfo.next_reward}</span>
            <span className="reward-currency">{isEcology ? '🌱' : '🤍'}</span>
          </div>
        )}
      </div>

      <div className="progress-bar-container">
        <div 
          className="progress-bar-fill" 
          style={{ width: `${Math.min(progressPercent, 100)}%` }}
        />
      </div>

      <div className="progress-info">
        <span className="progress-text">
          {levelInfo.current_value} / {levelInfo.next_threshold}
        </span>
        <span className="progress-remaining">
          Осталось {remaining}
        </span>
      </div>
    </div>
  );
};

export default LevelProgressBar;

