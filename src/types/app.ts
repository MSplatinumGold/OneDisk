export type ServiceId =
  | 'yandex'
  | 'mailru'
  | 'sber'
  | 'mts'
  | 'google'
  | 'onedrive'
  | 'dropbox'
  | 'mega'
  | 'pcloud'
  | 'box'
  | 'koofr'
  | 'terabox'
  | 's3'
  | 'webdav';

export type ServiceRegion = 'ru' | 'global' | 'custom';
export type AccountState = 'online' | 'expired' | 'offline' | 'disabled';
export type ConflictPolicy = 'ask' | 'keep_local' | 'keep_remote' | 'rename_copy';
export type DeletePolicy = 'ask' | 'trash' | 'purge';
export type HierarchyMode = 'nested' | 'flat';
export type MountMode = 'winfsp' | 'webdav';
export type WorkspaceMode = 'desktop' | 'android' | 'sources';
export type AppTab = 'drives' | 'files' | 'transfers' | 'settings';
export type ThemeMode = 'light' | 'dark';

export interface ServiceMeta {
  id: ServiceId;
  name: string;
  short: string;
  accent: string;
  region: ServiceRegion;
  freeTier: string;
  authLabel: string;
  authMethod: 'oauth' | 'app_password' | 'session' | 'credentials';
  authDescription: string;
  maxFileNote?: string;
}

export interface VirtualDrive {
  id: string;
  letter: string;
  label: string;
  readOnlyRoot: boolean;
}

export interface ProxyConfig {
  enabled: boolean;
  protocol: 'http' | 'socks5';
  address: string;
}

export interface SpeedSchedule {
  enabled: boolean;
  dayStartHour: number; // e.g. 9
  nightStartHour: number; // e.g. 23
  dayLimitMbps: number; // e.g. 5
  nightLimitMbps: number; // 0 = unlimited
}

export interface CloudAccount {
  id: string;
  service: ServiceId;
  email: string;
  folderName: string;
  group: string;
  driveId: string;
  usedGb: number;
  totalGb: number;
  state: AccountState;
  errorText?: string;
  readOnly: boolean;
  hidden: boolean;
  enabled: boolean;
  encryptE2EE: boolean;
  unionPool: boolean;
  conflictPolicy: ConflictPolicy;
  deletePolicy: DeletePolicy;
  proxy: ProxyConfig;
}

export interface CloudFile {
  id: string;
  accountId: string;
  name: string;
  kind: 'folder' | 'doc' | 'image' | 'video' | 'archive' | 'sheet';
  sizeMb: number;
  updatedAt: string;
  sha256?: string;
  deleted?: boolean;
  deletedAt?: string;
  pinnedOffline?: boolean;
}

export interface TransferTask {
  id: string;
  fileName: string;
  fromLabel: string;
  toLabel: string;
  sizeMb: number;
  progress: number; // 0..100
  speedMbps: number;
  status: 'active' | 'paused' | 'done' | 'error';
  errorText?: string;
  kind: 'upload' | 'download' | 'cloud-to-cloud';
}

export interface RecoveryTask {
  id: string;
  fileName: string;
  targetFolder: string;
  sizeMb: number;
  percentSaved: number;
}

export interface AppSettings {
  hierarchy: HierarchyMode;
  mountMode: MountMode;
  cachePath: string;
  cacheLimitGb: number;
  cacheUsedGb: number;
  streamMedia: boolean;
  thumbnails: boolean;
  defaultConflict: ConflictPolicy;
  defaultDelete: DeletePolicy;
  speedLimitMbps: number; // 0 = unlimited
  speedSchedule: SpeedSchedule;
  autoStart: boolean;
  minimizeToTray: boolean;
  globalProxy: ProxyConfig;
  refreshIntervalMin: number;
  maxConcurrency: number;
  ramUsageMb: number;
}

export interface ToastMessage {
  id: string;
  text: string;
  tone: 'info' | 'success' | 'warning' | 'error';
}
