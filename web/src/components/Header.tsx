import { Activity, Settings, WifiOff } from 'lucide-react';
import { useT } from '../i18n';
import { useHardwareStore } from '../store/hardwareStore';

interface HeaderProps {
  onSettingsClick: () => void;
}

export function Header({ onSettingsClick }: HeaderProps) {
  const { isConnected } = useHardwareStore();
  const t = useT();

  return (
    <header className="bg-white dark:bg-gray-900 border-b border-gray-200 dark:border-gray-700 px-6 py-4">
      <div className="flex items-center justify-between">
        <div className="flex items-center space-x-3">
          <Activity className="h-8 w-8 text-blue-500" />
          <div>
            <h1 className="text-xl font-bold text-gray-900 dark:text-white">{t('header.title')}</h1>
            <p className="text-sm text-gray-600 dark:text-gray-400">{t('header.subtitle')}</p>
          </div>
        </div>
        
        <div className="flex items-center space-x-4">
          <div className="flex items-center space-x-2">
            {isConnected ? (
              <>
                <div className="h-2 w-2 bg-green-500 rounded-full animate-pulse"></div>
                <span className="text-sm text-green-400">{t('status.connected')}</span>
              </>
            ) : (
              <>
                <WifiOff className="h-4 w-4 text-red-400" />
                <span className="text-sm text-red-400">{t('status.disconnected')}</span>
              </>
            )}
          </div>
          
          <button
            onClick={onSettingsClick}
            className="p-2 text-gray-600 dark:text-gray-400 hover:text-gray-900 dark:hover:text-white hover:bg-gray-100 dark:hover:bg-gray-700 rounded-lg transition-colors"
          >
            <Settings className="h-5 w-5" />
          </button>
        </div>
      </div>
    </header>
  );
}