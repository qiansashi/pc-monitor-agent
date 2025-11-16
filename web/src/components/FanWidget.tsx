import { useEffect, useState } from 'react';
import { FanInfo } from '../types/hardware';
import { Fan } from 'lucide-react';
import { LineChart } from './LineChart';
import { useT } from '../i18n';

interface FanWidgetProps {
  data: FanInfo;
}

export function FanWidget({ data }: FanWidgetProps) {
  const t = useT();
  const [histories, setHistories] = useState<Record<string, number[]>>({});
  const [labels, setLabels] = useState<string[]>([]);

  useEffect(() => {
    const now = new Date().toLocaleTimeString();
    setLabels((prev) => [...prev, now].slice(-20));
    setHistories((prev) => {
      const next = { ...prev };
      data.fans.forEach((fan) => {
        const arr = next[fan.name] || [];
        next[fan.name] = [...arr, fan.speed_rpm].slice(-20);
      });
      return next;
    });
  }, [data]);

  return (
    <div className="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-lg border border-gray-200 dark:border-gray-700">
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center space-x-3">
          <Fan className="h-6 w-6 text-pink-400" />
          <h3 className="text-lg font-semibold text-gray-900 dark:text-white">{t('widgets.fans')}</h3>
        </div>
        <div className="text-sm text-gray-600 dark:text-gray-400">
          {data.fans.length} fans
        </div>
      </div>
      
      <div className="space-y-3">
        {data.fans.length === 0 && (
          <div className="text-sm text-gray-600 dark:text-gray-400 text-center py-8">
            {t('message.no_devices')}
          </div>
        )}
        {data.fans.map((fan, index) => (
          <div key={index} className="border border-gray-200 dark:border-gray-700 rounded-lg p-3">
            <div className="flex justify-between items-center mb-2">
              <div className="text-sm font-medium text-gray-900 dark:text-white">{fan.name}</div>
              <div className="text-right">
                <div className="text-lg font-semibold text-gray-900 dark:text-white">
                  {fan.speed_rpm.toFixed(0)}
                </div>
                <div className="text-xs text-gray-600 dark:text-gray-400">RPM</div>
              </div>
            </div>
            <LineChart
              data={histories[fan.name] || []}
              labels={labels}
              title={`${t('chart.fan_rpm')}: ${fan.name}`}
              color="rgb(236, 72, 153)"
              height={120}
            />
          </div>
        ))}
      </div>
    </div>
  );
}