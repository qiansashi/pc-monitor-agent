import { useState } from 'react';
import { X, RefreshCw, Palette, Type, HardDrive } from 'lucide-react';
import { useHardwareStore } from '../store/hardwareStore';
import { useT } from '../i18n';

interface SettingsModalProps {
  isOpen: boolean;
  onClose: () => void;
}

export function SettingsModal({ isOpen, onClose }: SettingsModalProps) {
  const { updateInterval, theme, diskUnit, language, setUpdateInterval, setTheme, setDiskUnit, setLanguage } = useHardwareStore();
  const t = useT();
  const [tempInterval, setTempInterval] = useState(updateInterval);
  const [tempTheme, setTempTheme] = useState(theme);
  const [tempDiskUnit, setTempDiskUnit] = useState(diskUnit);
  
  const [tempLanguage, setTempLanguage] = useState<'zh' | 'en'>(language);

  if (!isOpen) return null;

  const handleSave = () => {
    setUpdateInterval(tempInterval);
    setTheme(tempTheme);
    setDiskUnit(tempDiskUnit);
    setLanguage(tempLanguage);
    onClose();
  };

  return (
    <div className="fixed inset-0 bg-black bg-opacity-50 flex items-center justify-center z-50">
      <div className="bg-gray-800 rounded-lg p-6 w-full max-w-md">
        <div className="flex items-center justify-between mb-6">
          <h2 className="text-xl font-semibold text-white">{t('settings.title')}</h2>
          <button
            onClick={onClose}
            className="p-1 text-gray-400 hover:text-white hover:bg-gray-700 rounded"
          >
            <X className="h-5 w-5" />
          </button>
        </div>

        <div className="space-y-6">
          <div>
            <label className="block text-sm font-medium text-gray-300 mb-2">
              <RefreshCw className="inline h-4 w-4 mr-2" />
              {t('settings.update_interval')}
            </label>
            <div className="px-2 py-3 bg-gray-700 border border-gray-600 rounded-lg">
              <input
                type="range"
                min={500}
                max={10000}
                step={500}
                value={tempInterval}
                onChange={(e) => setTempInterval(Number(e.target.value))}
                className="w-full"
              />
              <div className="flex justify-between text-xs text-gray-300 mt-2">
                <span>500ms</span>
                <span>10s</span>
              </div>
              <div className="text-right text-sm text-white mt-1">
                {tempInterval}ms ({(tempInterval/1000).toFixed(1)}s)
              </div>
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-300 mb-2">
              <Palette className="inline h-4 w-4 mr-2" />
              {t('settings.language')}
            </label>
            <select
              value={tempLanguage}
              onChange={(e) => setTempLanguage(e.target.value as 'zh' | 'en')}
              className="w-full bg-gray-700 border border-gray-600 rounded-lg px-3 py-2 text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option value="zh">中文</option>
              <option value="en">English</option>
            </select>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-300 mb-2">
              <HardDrive className="inline h-4 w-4 mr-2" />
              {t('settings.disk_capacity_unit')}
            </label>
            <select
              value={tempDiskUnit}
              onChange={(e) => setTempDiskUnit(e.target.value as 'GB' | 'MB' | 'TB')}
              className="w-full bg-gray-700 border border-gray-600 rounded-lg px-3 py-2 text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
            >
              <option value="GB">GB</option>
              <option value="MB">MB</option>
              <option value="TB">TB</option>
            </select>
          </div>

          

          <div>
            <label className="block text-sm font-medium text-gray-300 mb-2">
              <Palette className="inline h-4 w-4 mr-2" />
              {t('settings.theme')}
            </label>
            <div className="space-y-2">
              <label className="flex items-center">
                <input
                  type="radio"
                  name="theme"
                  value="dark"
                  checked={tempTheme === 'dark'}
                  onChange={(e) => setTempTheme(e.target.value as 'dark')}
                  className="mr-2"
                />
                <span className="text-white">{t('theme.dark')}</span>
              </label>
              <label className="flex items-center">
                <input
                  type="radio"
                  name="theme"
                  value="light"
                  checked={tempTheme === 'light'}
                  onChange={(e) => setTempTheme(e.target.value as 'light')}
                  className="mr-2"
                />
                <span className="text-white">{t('theme.light')}</span>
              </label>
            </div>
          </div>

          <div>
            <label className="block text-sm font-medium text-gray-300 mb-2">
              <Type className="inline h-4 w-4 mr-2" />
              Font Size
            </label>
            <select
              className="w-full bg-gray-700 border border-gray-600 rounded-lg px-3 py-2 text-white focus:outline-none focus:ring-2 focus:ring-blue-500"
              disabled
            >
              <option>Normal</option>
              <option>Large</option>
              <option>Extra Large</option>
            </select>
            <p className="text-xs text-gray-500 mt-1">Font size customization coming soon</p>
          </div>
        </div>

        <div className="flex justify-end space-x-3 mt-8">
          <button
            onClick={onClose}
            className="px-4 py-2 text-gray-300 hover:text-white hover:bg-gray-700 rounded-lg transition-colors"
          >
            {t('settings.cancel')}
          </button>
          <button
            onClick={handleSave}
            className="px-4 py-2 bg-blue-600 text-white rounded-lg hover:bg-blue-700 transition-colors"
          >
            {t('settings.save')}
          </button>
        </div>
      </div>
    </div>
  );
}