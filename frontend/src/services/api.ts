import axios from 'axios';
import type {
  ExtendedUserProfile,
  GlobalStats,
  LeaderboardResponse,
  CharityFundsListResponse,
  CharityFund,
  ScanQRRequest,
  ScanQRResponse,
  DonateRequest,
  DonateResponse,
  TopUpRequest,
  TopUpResponse,
  User,
  FandomatsListResponse,
  PurchaseRequest,
  PurchaseResponse,
} from '../types';

const getApiUrl = (): string => {
  if (import.meta.env.VITE_API_URL) {
    return import.meta.env.VITE_API_URL;
  }
  
  const hostname = typeof window !== 'undefined' ? window.location.hostname : '';
  const isLocalhost = hostname === 'localhost' || hostname === '127.0.0.1' || hostname === '';
  const isDev = import.meta.env.MODE === 'development' || import.meta.env.DEV;
  
  if (isDev && isLocalhost) {
    return 'http://localhost:8080/api/v1';
  }
  
  return '/vkplanet/api/v1';
};

const API_URL = getApiUrl();

const api = axios.create({
  baseURL: API_URL,
  headers: {
    'Content-Type': 'application/json',
  },
});

export const createUser = async (): Promise<User> => {
  const response = await api.post<User>('/users');
  return response.data;
};

export const getExtendedProfile = async (userId: string): Promise<ExtendedUserProfile> => {
  const response = await api.get<ExtendedUserProfile>(`/users/${userId}/profile/extended`);
  return response.data;
};

export const getGlobalStats = async (): Promise<GlobalStats> => {
  const response = await api.get<GlobalStats>('/stats');
  return response.data;
};

export const getLeaderboard = async (limit: number = 50, offset: number = 0): Promise<LeaderboardResponse> => {
  const response = await api.get<LeaderboardResponse>('/leaderboard', {
    params: { limit, offset },
  });
  return response.data;
};

export const scanQR = async (userId: string, qrCodeBase64: string): Promise<ScanQRResponse> => {
  const response = await api.post<ScanQRResponse>(`/users/${userId}/qr/scan`, {
    qr_code_base64: qrCodeBase64,
  } as ScanQRRequest);
  return response.data;
};

export const getFunds = async (
  category?: string,
  status?: string,
  limit: number = 50,
  offset: number = 0
): Promise<CharityFundsListResponse> => {
  const response = await api.get<CharityFundsListResponse>('/funds', {
    params: { category, status, limit, offset },
  });
  return response.data;
};

export const getFund = async (fundId: string): Promise<CharityFund> => {
  const response = await api.get<CharityFund>(`/funds/${fundId}`);
  return response.data;
};

export const donate = async (userId: string, fundId: string, amount: number): Promise<DonateResponse> => {
  try {
    const response = await api.post<DonateResponse>(`/users/${userId}/donate`, {
      fund_id: fundId,
      amount,
    } as DonateRequest);
    return response.data;
  } catch (error: any) {
    throw error;
  }
};

export const topUpCharity = async (userId: string, amount: number): Promise<TopUpResponse> => {
  try {
    const response = await api.post<TopUpResponse>(`/users/${userId}/topup`, {
      amount,
    } as TopUpRequest);
    return response.data;
  } catch (error: any) {
    throw error;
  }
};

export const getFandomats = async (): Promise<FandomatsListResponse> => {
  try {
    const response = await api.get<FandomatsListResponse>('/fandomats');
    return response.data;
  } catch (error: any) {
    throw error;
  }
};

export const purchaseProduct = async (userId: string, product: PurchaseRequest): Promise<PurchaseResponse> => {
  try {
    const response = await api.post<PurchaseResponse>(`/users/${userId}/purchase`, product);
    return response.data;
  } catch (error: any) {
    throw error;
  }
};

export default api;

