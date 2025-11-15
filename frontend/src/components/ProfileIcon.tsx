import { useNavigate } from 'react-router-dom';
import { UserIcon } from './icons';
import './ProfileIcon.css';

const ProfileIcon = () => {
  const navigate = useNavigate();

  return (
    <button className="profile-icon" onClick={() => navigate('/profile')} title="Профиль">
      <UserIcon size={20} color="var(--color-text-primary)" />
    </button>
  );
};

export default ProfileIcon;

