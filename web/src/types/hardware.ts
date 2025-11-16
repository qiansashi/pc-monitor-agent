export interface CPUInfo {
  name: string;
  temperature: number;
  usage_percent: number;
  frequency_mhz: number;
  core_count: number;
  logical_cores: number;
}

export interface MemoryInfo {
  total_gb: number;
  used_gb: number;
  free_gb: number;
  usage_percent: number;
  speed_mts: number;
}

export interface DiskInfo {
  disks: Disk[];
}

export interface Disk {
  name: string;
  total_gb: number;
  used_gb: number;
  free_gb: number;
  usage_percent: number;
  type: string;
  read_speed_kbs: number;
  write_speed_kbs: number;
  temperature: number;
}

export interface NetworkInfo {
  interfaces: NetworkInterface[];
}

export interface NetworkInterface {
  name: string;
  download_kbs: number;
  upload_kbs: number;
  ip_address: string;
  mac_address: string;
  is_up: boolean;
  ipv4_addresses?: string[];
  ipv6_addresses?: string[];
}

export interface GPUInfo {
  gpus: GPU[];
}

export interface GPU {
  name: string;
  temperature: number;
  utilization_percent: number;
  frequency_mhz: number;
  memory_total_gb: number;
  memory_used_gb: number;
  memory_usage_percent: number;
}

export interface FanInfo {
  fans: Fan[];
}

export interface Fan {
  name: string;
  speed_rpm: number;
}

export interface PCIeInfo {
  devices: PCIeDevice[];
}

export interface PCIeDevice {
  name: string;
  vendor: string;
  device: string;
  class: string;
  slot: string;
}

export interface SystemData {
  cpu?: CPUInfo;
  memory?: MemoryInfo;
  disk?: DiskInfo;
  network?: NetworkInfo;
  gpu?: GPUInfo;
  fans?: FanInfo;
  pcie?: PCIeInfo;
}