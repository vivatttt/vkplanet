export interface User {
  id: string;
  identifier: string;
  personal_points: number;
  charity_points: number;
  plastic_count: number;
  aluminium_count: number;
  created_at: string;
}

export interface UserLevelInfo {
  level: number;
  current_value: number;
  next_threshold: number;
  progress: number;
  title: string;
  next_reward: number;
}

export interface UserRankResponse {
  rank: number;
  total_users: number;
}

export interface UserDonationStatsResponse {
  total_donated: number;
  donation_count: number;
  funds_count: number;
}

export interface ExtendedUserProfile {
  id: string;
  identifier: string;
  personal_points: number;
  charity_points: number;
  plastic_count: number;
  aluminium_count: number;
  created_at: string;
  eco_level: UserLevelInfo;
  charity_level: UserLevelInfo;
  rank: UserRankResponse;
  donation_stats: UserDonationStatsResponse;
}

export interface GlobalStats {
  total_users: number;
  total_plastic_count: number;
  total_aluminium_count: number;
  total_points_issued: number;
  total_donations: number;
  total_donations_amount: number;
}

export interface LeaderboardEntry {
  rank: number;
  user_identifier: string;
  total_items: number;
  plastic_count: number;
  aluminium_count: number;
}

export interface LeaderboardResponse {
  entries: LeaderboardEntry[];
  limit: number;
  offset: number;
}

export interface CharityFund {
  id: string;
  title: string;
  description: string;
  city: string;
  collected_amount: number;
  target_amount: number;
  category: string;
  status: string;
  detail_url: string;
  image_url?: string;
  last_updated: string;
  created_at: string;
}

export interface CharityFundsListResponse {
  items: CharityFund[];
  total: number;
  limit: number;
  offset: number;
}

export interface ScanQRRequest {
  qr_code_base64: string;
}

export interface ScanQRResponse {
  success: boolean;
  personal_points_awarded: number;
  charity_points_awarded: number;
  message: string;
}

export interface DonateRequest {
  fund_id: string;
  amount: number;
}

export interface DonateResponse {
  success: boolean;
  transaction_id: string;
  message: string;
}

export interface TopUpRequest {
  amount: number;
}

export interface TopUpResponse {
  success: boolean;
  transaction_id: string;
  new_balance: number;
  message: string;
}

export interface Fandomat {
  id: number;
  lat: number;
  lng: number;
  address: string;
}

export interface FandomatsListResponse {
  items: Fandomat[];
  total: number;
}

export interface VKProduct {
  id: string;
  name: string;
  description: string;
  price: number;
  serviceType: string;
  durationMonths?: number;
  imageUrl: string;
  externalUrl?: string;
}

export interface PurchaseRequest {
  service_type: string;
  duration_months: number;
  amount: number;
}

export interface PurchaseResponse {
  success: boolean;
  transaction_id: string;
  message: string;
}

