import { create } from 'zustand';
import { SystemData } from '../types/hardware';

interface HardwareStore {
  data: SystemData;
  isConnected: boolean;
  updateInterval: number;
  theme: 'light' | 'dark';
  diskUnit: 'GB' | 'MB' | 'TB';
  language: 'zh' | 'en';
  setData: (data: SystemData) => void;
  setConnected: (connected: boolean) => void;
  setUpdateInterval: (interval: number) => void;
  setTheme: (theme: 'light' | 'dark') => void;
  setDiskUnit: (unit: 'GB' | 'MB' | 'TB') => void;
  setLanguage: (lang: 'zh' | 'en') => void;
}

export const useHardwareStore = create<HardwareStore>((set) => ({
  data: {},
  isConnected: false,
  updateInterval: 1000,
  theme: 'light',
  diskUnit: 'GB',
  language: 'zh',
  setData: (data) => set({ data }),
  setConnected: (connected) => set({ isConnected: connected }),
  setUpdateInterval: (interval) => set({ updateInterval: interval }),
  setTheme: (theme) => set({ theme }),
  setDiskUnit: (unit) => set({ diskUnit: unit }),
  setLanguage: (lang) => set({ language: lang }),
}));