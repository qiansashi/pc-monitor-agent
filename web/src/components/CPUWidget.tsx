import { CPUInfo } from '../types/hardware';
import { LineChart } from './LineChart';
import { Cpu } from 'lucide-react';
import { useT } from '../i18n';

interface CPUWidgetProps {
  data: CPUInfo;
  history: number[];
  labels: string[];
}

export function CPUWidget({ data, history, labels }: CPUWidgetProps) {
  const t = useT();
  return (
    <div className="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-lg border border-gray-200 dark:border-gray-700">
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center space-x-3">
          <Cpu className="h-6 w-6 text-blue-400" />
          <h3 className="text-lg font-semibold text-gray-900 dark:text-white">{t('widgets.cpu')}</h3>
        </div>
        <div className="text-right">
          <div className="text-2xl font-bold text-gray-900 dark:text-white">
            {data.usage_percent.toFixed(1)}%
          </div>
          <div className="text-sm text-gray-600 dark:text-gray-400">{data.name}</div>
        </div>
      </div>
      
      <div className="grid grid-cols-3 gap-4 mb-4">
        <div className="text-center">
          <div className="text-sm text-gray-600 dark:text-gray-400">{t('label.temperature')}</div>
          <div className="text-lg font-semibold text-gray-900 dark:text-white">
            {data.temperature.toFixed(1)}°C
          </div>
        </div>
        <div className="text-center">
          <div className="text-sm text-gray-600 dark:text-gray-400">{t('label.frequency')}</div>
          <div className="text-lg font-semibold text-gray-900 dark:text-white">
            {data.frequency_mhz.toFixed(0)} MHz
          </div>
        </div>
        <div className="text-center">
          <div className="text-sm text-gray-600 dark:text-gray-400">{t('label.cores')}</div>
          <div className="text-lg font-semibold text-gray-900 dark:text-white">
            {data.core_count}
          </div>
        </div>
      </div>
      
      <LineChart
        data={history}
        labels={labels}
        title={t('chart.cpu_usage')}
        color="rgb(59, 130, 246)"
        height={120}
      />
    </div>
  );
}