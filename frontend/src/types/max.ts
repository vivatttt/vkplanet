export interface WebAppUser {
  id: number;
  first_name?: string;
  last_name?: string;
  username?: string;
  language_code?: string;
  photo_url?: string;
}

export interface WebAppChat {
  id: number;
  type: string;
  title?: string;
  username?: string;
  photo_url?: string;
}

export interface WebAppStartParam {
  start_param?: string;
}

export interface WebAppData {
  query_id?: string;
  auth_date?: number;
  hash?: string;
  start_param?: WebAppStartParam;
  user?: WebAppUser;
  chat?: WebAppChat;
}

export interface WebAppBackButton {
  isVisible: boolean;
  onClick: (callback: () => void) => void;
  offClick: (callback: () => void) => void;
  show: () => void;
  hide: () => void;
}

export interface WebAppScreenCapture {
  isScreenCaptureEnabled: boolean;
  setupBehavior: (behavior: 'allow' | 'deny') => void;
}

export interface WebAppHapticFeedback {
  impactOccurred: (style: 'light' | 'medium' | 'heavy' | 'rigid' | 'soft') => void;
  notificationOccurred: (type: 'error' | 'success' | 'warning') => void;
  selectionChanged: () => void;
}

export interface WebApp {
  initData: string;
  initDataUnsafe: WebAppData;
  platform: 'ios' | 'android' | 'desktop' | 'web';
  version: string;
  onEvent: (eventName: string, callback: (data: any) => void) => void;
  offEvent: (eventName: string, callback: (data: any) => void) => void;
  ready: () => void;
  close: () => void;
  requestContact: () => void;
  BackButton: WebAppBackButton;
  ScreenCapture: WebAppScreenCapture;
  HapticFeedback: WebAppHapticFeedback;
  enableClosingConfirmation: () => void;
  disableClosingConfirmation: () => void;
  openLink: (url: string) => void;
  openMaxLink: (url: string) => void;
  shareContent: (text: string, link: string) => void;
  shareMaxContent: (text: string, link: string) => void;
  downloadFile: (url: string, fileName: string) => void;
  openCodeReader: (fileSelect?: boolean) => Promise<string>;
}

declare global {
  interface Window {
    WebApp?: WebApp;
  }
}

