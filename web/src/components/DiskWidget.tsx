import { DiskInfo } from '../types/hardware';
import { HardDrive } from 'lucide-react';
import { useHardwareStore } from '../store/hardwareStore';

interface DiskWidgetProps {
  data: DiskInfo;
}

export function DiskWidget({ data }: DiskWidgetProps) {
  const { diskUnit } = useHardwareStore();
  const t = useT();

  const cap = (gb: number) => {
    if (diskUnit === 'GB') return gb;
    if (diskUnit === 'MB') return gb * 1024;
    return gb / 1024;
  };
  const capLabel = diskUnit;
  const formatSpeed = (kbs: number) => {
    const mbs = kbs / 1024;
    const gbs = mbs / 1024;
    if (mbs <= 1) return { value: kbs, unit: 'KB/s', digits: 0 };
    if (gbs <= 1) return { value: mbs, unit: 'MB/s', digits: 1 };
    return { value: gbs, unit: 'GB/s', digits: 2 };
  };
  return (
    <div className="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-lg border border-gray-200 dark:border-gray-700">
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center space-x-3">
          <HardDrive className="h-6 w-6 text-purple-400" />
          <h3 className="text-lg font-semibold text-gray-900 dark:text-white">{t('widgets.disks')}</h3>
        </div>
        <div className="text-sm text-gray-600 dark:text-gray-400">
          {data.disks.length} {t('label.drives')}
        </div>
      </div>
      
      <div className="space-y-3">
        {data.disks.map((disk, index) => (
          <div key={index} className="border border-gray-200 dark:border-gray-700 rounded-lg p-3">
            <div className="flex justify-between items-center mb-2">
              <div className="text-sm font-medium text-gray-900 dark:text-white">{disk.name}</div>
              <div className="text-xs text-gray-600 dark:text-gray-400">{disk.type}</div>
            </div>
            
            <div className="mb-2">
              <div className="flex justify-between text-xs text-gray-600 dark:text-gray-400 mb-1">
                <span>{cap(disk.used_gb).toFixed(1)} {capLabel} {t('label.used')}</span>
                <span>{cap(disk.total_gb).toFixed(1)} {capLabel} {t('label.total')}</span>
              </div>
              <div className="w-full bg-gray-200 dark:bg-gray-700 rounded-full h-2">
                <div 
                  className="bg-purple-500 h-2 rounded-full" 
                  style={{ width: `${disk.usage_percent}%` }}
                />
              </div>
            </div>
            
            <div className="grid grid-cols-3 gap-2 text-xs">
              <div>
                <div className="text-gray-600 dark:text-gray-400">{t('label.read')}</div>
                {(() => { const s = formatSpeed(disk.read_speed_kbs); return (
                  <div className="text-gray-900 dark:text-white">{s.value.toFixed(s.digits)} {s.unit}</div>
                ); })()}
              </div>
              <div>
                <div className="text-gray-600 dark:text-gray-400">{t('label.write')}</div>
                {(() => { const s = formatSpeed(disk.write_speed_kbs); return (
                  <div className="text-gray-900 dark:text-white">{s.value.toFixed(s.digits)} {s.unit}</div>
                ); })()}
              </div>
              <div>
                <div className="text-gray-600 dark:text-gray-400">{t('label.temp')}</div>
                <div className="text-gray-900 dark:text-white">{disk.temperature.toFixed(1)}°C</div>
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
import { useT } from '../i18n';