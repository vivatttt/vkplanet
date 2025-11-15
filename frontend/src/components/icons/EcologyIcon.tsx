interface IconProps {
  size?: number;
  color?: string;
}

const EcologyIcon = ({ size = 24, color = 'currentColor' }: IconProps) => (
  <svg width={size} height={size} viewBox="0 0 24 24" fill="none" xmlns="http://www.w3.org/2000/svg">
    <path 
      d="M12 2C8 2 5 5 5 9c0 5 4 8 7 12 3-4 7-7 7-12 0-4-3-7-7-7z" 
      stroke={color}
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
      fill="none"
    />
    <path 
      d="M12 6v6M9 9h6" 
      stroke={color}
      strokeWidth="2"
      strokeLinecap="round"
      strokeLinejoin="round"
    />
    <circle 
      cx="12" 
      cy="9" 
      r="1" 
      fill={color}
    />
  </svg>
);

export default EcologyIcon;

