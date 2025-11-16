import { useState, useEffect } from 'react';
import { useWebSocket } from './hooks/useWebSocket';
import { useHardwareStore } from './store/hardwareStore';
import { Header } from './components/Header';
import { SettingsModal } from './components/SettingsModal';
import { CPUWidget } from './components/CPUWidget';
import { MemoryWidget } from './components/MemoryWidget';
import { DiskWidget } from './components/DiskWidget';
import { NetworkWidget } from './components/NetworkWidget';
import { GPUWidget } from './components/GPUWidget';
import { FanWidget } from './components/FanWidget';

function App() {
  const { data, theme } = useHardwareStore();
  const [showSettings, setShowSettings] = useState(false);
  const [cpuHistory, setCpuHistory] = useState<number[]>([]);
  const [memoryHistory, setMemoryHistory] = useState<number[]>([]);
  const [labels, setLabels] = useState<string[]>([]);

  useWebSocket();

  useEffect(() => {
    if (data.cpu) {
      setCpuHistory(prev => {
        const newHistory = [...prev, data.cpu!.usage_percent];
        return newHistory.slice(-20); // Keep last 20 data points
      });
    }

    if (data.memory) {
      setMemoryHistory(prev => {
        const newHistory = [...prev, data.memory!.usage_percent];
        return newHistory.slice(-20); // Keep last 20 data points
      });
    }

    setLabels(prev => {
      const now = new Date().toLocaleTimeString();
      const newLabels = [...prev, now];
      return newLabels.slice(-20); // Keep last 20 labels
    });
  }, [data]);

  useEffect(() => {
    const root = document.documentElement;
    if (theme === 'dark') {
      root.classList.add('dark');
    } else {
      root.classList.remove('dark');
    }
  }, [theme]);

  useEffect(() => {
    try {
      const mq = window.matchMedia && window.matchMedia('(prefers-color-scheme: dark)');
      if (mq && typeof mq.matches === 'boolean') {
        // @ts-ignore setTheme exists in store
        useHardwareStore.getState().setTheme(mq.matches ? 'dark' : 'light');
      } else {
        useHardwareStore.getState().setTheme('light');
      }
    } catch {
      useHardwareStore.getState().setTheme('light');
    }
  }, []);

  return (
    <div className="min-h-screen bg-white dark:bg-gray-900">
      <Header onSettingsClick={() => setShowSettings(true)} />
      
      <main className="container mx-auto px-6 py-8">
        <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
          {data.cpu && (
            <CPUWidget 
              data={data.cpu} 
              history={cpuHistory} 
              labels={labels} 
            />
          )}
          
          {data.memory && (
            <MemoryWidget 
              data={data.memory} 
              history={memoryHistory} 
              labels={labels} 
            />
          )}
          
          {data.disk && <DiskWidget data={data.disk} />}
          {data.network && <NetworkWidget data={data.network} />}
          <GPUWidget data={data.gpu ?? { gpus: [] }} />
          <FanWidget data={data.fans ?? { fans: [] }} />
        </div>
        
        {!data.cpu && !data.memory && !data.disk && (
          <div className="text-center py-12">
            <div className="text-gray-400 text-lg">Waiting for data...</div>
            <div className="text-gray-500 text-sm mt-2">
              Make sure the PC Monitor Agent is running and connected
            </div>
          </div>
        )}
      </main>
      
      <SettingsModal 
        isOpen={showSettings} 
        onClose={() => setShowSettings(false)} 
      />
    </div>
  );
}

export default App;