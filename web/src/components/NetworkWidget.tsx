import { NetworkInfo } from '../types/hardware';
import { Wifi } from 'lucide-react';
import { useHardwareStore } from '../store/hardwareStore';

interface NetworkWidgetProps {
  data: NetworkInfo;
}

export function NetworkWidget({ data }: NetworkWidgetProps) {
  const { } = useHardwareStore();
  const t = useT();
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
          <Wifi className="h-6 w-6 text-cyan-400" />
          <h3 className="text-lg font-semibold text-gray-900 dark:text-white">{t('widgets.network')}</h3>
        </div>
        <div className="text-sm text-gray-600 dark:text-gray-400">
          {data.interfaces.length} {t('label.interfaces')}
        </div>
      </div>
      
      <div className="space-y-3">
        {data.interfaces.map((iface, index) => (
          <div key={index} className="border border-gray-200 dark:border-gray-700 rounded-lg p-3">
            <div className="flex justify-between items-center mb-2">
              <div className="text-sm font-medium text-gray-900 dark:text-white">{iface.name}</div>
              <div className={`text-xs px-2 py-1 rounded ${
                iface.is_up ? 'bg-green-600 text-white' : 'bg-red-600 text-white'
              }`}>
                {iface.is_up ? 'UP' : 'DOWN'}
              </div>
            </div>
            
            {/* {iface.ip_address && (
              <div className="text-xs text-gray-600 dark:text-gray-400 mb-2">
                IP: {iface.ip_address}
              </div>
            )} */}
            <div className="grid grid-cols-1 md:grid-cols-3 gap-2 text-xs mb-2">
              <div>
                <div className="text-gray-600 dark:text-gray-400">{t('label.ipv4')}</div>
                {(iface.ipv4_addresses || []).length > 0 ? (
                  (iface.ipv4_addresses || []).map((ip, i) => (
                    <div key={i} className="text-gray-900 dark:text-white">{ip}</div>
                  ))
                ) : (
                  <div className="text-gray-400">—</div>
                )}
              </div>
              <div>
                <div className="text-gray-600 dark:text-gray-400">{t('label.ipv6')}</div>
                {(iface.ipv6_addresses || []).length > 0 ? (
                  (iface.ipv6_addresses || []).map((ip, i) => (
                    <div key={i} className="text-gray-900 dark:text-white">{ip}</div>
                  ))
                ) : (
                  <div className="text-gray-400">—</div>
                )}
              </div>
              <div>
                <div className="text-gray-600 dark:text-gray-400">{t('label.mac')}</div>
                <div className="text-gray-900 dark:text-white">{iface.mac_address || '—'}</div>
              </div>
            </div>
            
            <div className="grid grid-cols-2 gap-4 text-xs">
              <div>
                <div className="text-gray-600 dark:text-gray-400">{t('label.download')}</div>
                {(() => { const s = formatSpeed(iface.download_kbs); return (
                  <div className="text-gray-900 dark:text-white">{s.value.toFixed(s.digits)} {s.unit}</div>
                ); })()}
              </div>
              <div>
                <div className="text-gray-600 dark:text-gray-400">{t('label.upload')}</div>
                {(() => { const s = formatSpeed(iface.upload_kbs); return (
                  <div className="text-gray-900 dark:text-white">{s.value.toFixed(s.digits)} {s.unit}</div>
                ); })()}
              </div>
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}
import { useT } from '../i18n';