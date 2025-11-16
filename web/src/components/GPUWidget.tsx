import { useEffect, useState } from 'react';
import { GPUInfo } from '../types/hardware';
import { Monitor } from 'lucide-react';
import { LineChart } from './LineChart';
import { useT } from '../i18n';

interface GPUWidgetProps {
  data: GPUInfo;
}

export function GPUWidget({ data }: GPUWidgetProps) {
  const t = useT();
  const [utilHist, setUtilHist] = useState<Record<string, number[]>>({});
  const [memHist, setMemHist] = useState<Record<string, number[]>>({});
  const [labels, setLabels] = useState<string[]>([]);

  useEffect(() => {
    const now = new Date().toLocaleTimeString();
    setLabels((prev) => [...prev, now].slice(-20));
    setUtilHist((prev) => {
      const next = { ...prev };
      data.gpus.forEach((gpu) => {
        const arr = next[gpu.name] || [];
        next[gpu.name] = [...arr, gpu.utilization_percent].slice(-20);
      });
      return next;
    });
    setMemHist((prev) => {
      const next = { ...prev };
      data.gpus.forEach((gpu) => {
        const arr = next[gpu.name] || [];
        next[gpu.name] = [...arr, gpu.memory_usage_percent].slice(-20);
      });
      return next;
    });
  }, [data]);

  return (
    <div className="bg-white dark:bg-gray-800 rounded-lg p-6 shadow-lg border border-gray-200 dark:border-gray-700">
      <div className="flex items-center justify-between mb-4">
        <div className="flex items-center space-x-3">
          <Monitor className="h-6 w-6 text-orange-400" />
          <h3 className="text-lg font-semibold text-gray-900 dark:text-white">{t('widgets.gpu')}</h3>
        </div>
        <div className="text-sm text-gray-600 dark:text-gray-400">
          {data.gpus.length} GPUs
        </div>
      </div>
      
      <div className="space-y-3">
        {data.gpus.length === 0 && (
          <div className="text-sm text-gray-600 dark:text-gray-400 text-center py-8">
            {t('message.no_devices')}
          </div>
        )}
        {data.gpus.map((gpu, index) => (
          <div key={index} className="border border-gray-200 dark:border-gray-700 rounded-lg p-3">
            <div className="text-sm font-medium text-gray-900 dark:text-white mb-2">
              {gpu.name}
            </div>
            <div className="grid grid-cols-2 gap-4 text-sm mb-2">
              <div>
                <div className="text-gray-600 dark:text-gray-400">Utilization</div>
                <div className="text-gray-900 dark:text-white">{gpu.utilization_percent.toFixed(1)}%</div>
              </div>
              <div>
                <div className="text-gray-600 dark:text-gray-400">{t('label.temperature')}</div>
                <div className="text-gray-900 dark:text-white">{gpu.temperature.toFixed(1)}°C</div>
              </div>
            </div>
            <div className="text-xs text-gray-600 dark:text-gray-400 mb-3">
              Memory: {gpu.memory_used_gb.toFixed(1)} GB / {gpu.memory_total_gb.toFixed(1)} GB
            </div>
            <div className="grid grid-cols-1 md:grid-cols-2 gap-3">
              <LineChart
                data={utilHist[gpu.name] || []}
                labels={labels}
                title={`${t('chart.gpu_util')}: ${gpu.name}`}
                color="rgb(249, 115, 22)"
                height={120}
              />
              <LineChart
                data={memHist[gpu.name] || []}
                labels={labels}
                title={`${t('chart.gpu_vram')}: ${gpu.name}`}
                color="rgb(234, 179, 8)"
                height={120}
              />
            </div>
          </div>
        ))}
      </div>
    </div>
  );
}