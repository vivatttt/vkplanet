import { CharityFund } from '../types';
import { LocationIcon, ExternalLinkIcon } from './icons';
import { openMaxLink } from '../utils/max';
import './FundCard.css';

interface FundCardProps {
  fund: CharityFund;
  onDonate: (fundId: string) => void;
}

const FundCard = ({ fund, onDonate }: FundCardProps) => {
  const progress = (fund.collected_amount / fund.target_amount) * 100;

  const handleExternalLink = (e: React.MouseEvent) => {
    e.stopPropagation();
    if (fund.detail_url) {
      openMaxLink(fund.detail_url);
    }
  };

  return (
    <div className="fund-card">
      {fund.image_url && (
        <img src={fund.image_url} alt={fund.title} className="fund-image" />
      )}
      <div className="fund-content">
        <div className="fund-header">
          <div className="fund-amounts-compact">
            <span className="fund-amount-collected">{fund.collected_amount.toLocaleString()}</span>
            <span className="fund-amount-separator">/</span>
            <span className="fund-amount-target">{fund.target_amount.toLocaleString()}</span>
          </div>
        </div>
        <div className="fund-title-row">
          <h3 className="fund-title">{fund.title}</h3>
          {fund.detail_url && (
            <button
              className="fund-external-link"
              onClick={handleExternalLink}
              title="Открыть на vk dobro"
              aria-label="Открыть на vk dobro"
            >
              <ExternalLinkIcon size={18} color="var(--color-text-secondary)" />
            </button>
          )}
        </div>
        <p className="fund-city">
          <LocationIcon size={14} color="var(--color-text-secondary)" />
          <span>{fund.city}</span>
        </p>
        <p className="fund-description">{fund.description.substring(0, 150)}...</p>
        
        <div className="fund-progress">
          <div className="progress-bar">
            <div className="progress-fill" style={{ width: `${Math.min(progress, 100)}%` }} />
          </div>
        </div>

        <button className="donate-button" onClick={() => onDonate(fund.id)}>
          Поддержать
        </button>
      </div>
    </div>
  );
};

export default FundCard;

