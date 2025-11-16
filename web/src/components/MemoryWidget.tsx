import { MemoryInfo } from '../types/hardware';
import { LineChart } from './LineChart';
import { MemoryStick } from 'lucide-react';
import { useT } from '../i18n';

interface MemoryWidgetProps {
  data: MemoryInfo;
  history: number[];
  labels: string[];
}

export function MemoryWidget({ data, history, labels }: MemoryWidgetProps) {
  const t = useT();
  return (
    <div className="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-lg border border-gray-200 dark:border-gray-700">
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center space-x-3">
          <MemoryStick className="h-6 w-6 text-green-400" />
          <h3 className="text-lg font-semibold text-gray-900 dark:text-white">{t('widgets.memory')}</h3>
        </div>
        <div className="text-right">
          <div className="text-2xl font-bold text-gray-900 dark:text-white">
            {data.usage_percent.toFixed(1)}%
          </div>
          <div className="text-sm text-gray-600 dark:text-gray-400">
            {data.used_gb.toFixed(1)} GB / {data.total_gb.toFixed(1)} GB
          </div>
        </div>
      </div>
      
      <div className="grid grid-cols-2 gap-4 mb-4">
        <div className="text-center">
          <div className="text-sm text-gray-600 dark:text-gray-400">{t('label.total')}</div>
          <div className="text-lg font-semibold text-gray-900 dark:text-white">
            {data.total_gb.toFixed(1)} GB
          </div>
        </div>
        <div className="text-center">
          <div className="text-sm text-gray-600 dark:text-gray-400">{t('label.available')}</div>
          <div className="text-lg font-semibold text-gray-900 dark:text-white">
            {data.free_gb.toFixed(1)} GB
          </div>
        </div>
      </div>
      
      <LineChart
        data={history}
        labels={labels}
        title={t('chart.memory_usage')}
        color="rgb(34, 197, 94)"
        height={120}
      />
    </div>
  );
}