import type { WebApp, WebAppUser } from '../types/max';

export function getUserIdFromUrl(): string | null {
  const params = new URLSearchParams(window.location.search);
  return params.get('user_id');
}

export function getActionFromUrl(): string | null {
  const params = new URLSearchParams(window.location.search);
  return params.get('action');
}

export function getUserIdFromStorage(): string | null {
  return localStorage.getItem('userId');
}

export function setUserIdToStorage(userId: string): void {
  localStorage.setItem('userId', userId);
}

export function isMaxEnvironment(): boolean {
  return typeof window !== 'undefined' && typeof window.WebApp !== 'undefined';
}

export function getMaxWebApp(): WebApp | null {
  if (isMaxEnvironment() && window.WebApp) {
    return window.WebApp;
  }
  return null;
}

export function getMaxUserData(): WebAppUser | null {
  const webApp = getMaxWebApp();
  if (webApp?.initDataUnsafe?.user) {
    return webApp.initDataUnsafe.user;
  }
  return null;
}

export function getMaxPlatform(): string | null {
  const webApp = getMaxWebApp();
  return webApp?.platform || null;
}

function waitForMaxBridge(maxAttempts: number = 100, interval: number = 50): Promise<WebApp | null> {
  return new Promise((resolve) => {
    if (isMaxEnvironment() && window.WebApp) {
      resolve(window.WebApp);
      return;
    }

    if (document.readyState === 'loading') {
      document.addEventListener('DOMContentLoaded', () => {
        checkForBridge();
      });
    } else {
      checkForBridge();
    }

    function checkForBridge() {
      let attempts = 0;
      const checkInterval = setInterval(() => {
        attempts++;
        if (isMaxEnvironment() && window.WebApp) {
          clearInterval(checkInterval);
          resolve(window.WebApp);
        } else if (attempts >= maxAttempts) {
          clearInterval(checkInterval);
          resolve(null);
        }
      }, interval);
    }
  });
}

export function getCurrentUserId(): string | null {
  const maxUser = getMaxUserData();
  if (maxUser?.id) {
    const userId = String(maxUser.id);
    setUserIdToStorage(userId);
    return userId;
  }
  
  const urlUserId = getUserIdFromUrl();
  if (urlUserId) {
    setUserIdToStorage(urlUserId);
    return urlUserId;
  }
  
  const storedUserId = getUserIdFromStorage();
  if (storedUserId) {
    return storedUserId;
  }
  
  return null;
}

export async function initializeMaxBridge(): Promise<void> {
  try {
    const webApp = await waitForMaxBridge();
    
    if (webApp) {
      try {
        if (typeof webApp.ready === 'function') {
          webApp.ready();
        }
        
        const checkUserData = () => {
          const user = getMaxUserData();
          if (user && user.id) {
            const userId = String(user.id);
            setUserIdToStorage(userId);
            return true;
          }
          return false;
        };
        
        if (!checkUserData()) {
          setTimeout(() => {
            if (checkUserData()) {
              window.dispatchEvent(new CustomEvent('maxUserDataLoaded'));
            }
          }, 500);
        } else {
          window.dispatchEvent(new CustomEvent('maxUserDataLoaded'));
        }
        
        if (typeof webApp.onEvent === 'function') {
          webApp.onEvent('userData', (data: any) => {
            if (data && data.user && data.user.id) {
              const userId = String(data.user.id);
              setUserIdToStorage(userId);
              window.dispatchEvent(new CustomEvent('maxUserDataLoaded'));
            }
          });
        }
      } catch (error) {
      }
    }
  } catch (error) {
  }
}

export function openMaxLink(url: string): void {
  const webApp = getMaxWebApp();
  if (webApp) {
    try {
      webApp.openLink(url);
    } catch (error) {
      window.open(url, '_blank', 'noopener,noreferrer');
    }
  } else {
    window.open(url, '_blank', 'noopener,noreferrer');
  }
}

export function scanQRCodeWithMax(fileSelect: boolean = true): Promise<any> {
  const webApp = getMaxWebApp();
  if (webApp) {
    return webApp.openCodeReader(fileSelect).then((result: any) => {
      return result;
    });
  }
  return Promise.reject(new Error('MAX Bridge not available'));
}

export function clearUserId(): void {
  localStorage.removeItem('userId');
}

