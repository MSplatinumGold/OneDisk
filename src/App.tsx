import { useEffect, useState } from 'react';
import {
  ArrowLeftRight,
  Cloud,
  Folder,
  Moon,
  Pause,
  Play,
  RotateCcw,
  Settings,
  Sun,
  X,
} from 'lucide-react';
import { AddAccountModal } from './components/AddAccountModal';
import {
  ConflictModal,
  DeleteModal,
  EditAccountModal,
  RecoveryModal,
  TransferPickerModal,
} from './components/Dialogs';
import { DrivesView } from './components/DrivesView';
import { FilesView } from './components/FilesView';
import { PhoneFrame } from './components/PhoneFrame';
import { SettingsView } from './components/SettingsView';
import { SourcesView } from './components/SourcesView';
import { TransfersView } from './components/TransfersView';
import {
  INITIAL_ACCOUNTS,
  INITIAL_DRIVES,
  INITIAL_FILES,
  INITIAL_RECOVERY,
  INITIAL_SETTINGS,
  INITIAL_TRANSFERS,
} from './data/seed';
import type {
  AppSettings,
  AppTab,
  CloudAccount,
  CloudFile,
  ConflictPolicy,
  RecoveryTask,
  ThemeMode,
  ToastMessage,
  TransferTask,
  VirtualDrive,
  WorkspaceMode,
} from './types/app';
import { formatGb, formatSizeMb } from './utils/format';

const STORAGE_KEY = 'onedisk-prototype-v2';
const LEGACY_KEYS = ['onedisk-prototype-v1'];
const BACKUP_KEY = 'onedisk-prototype-bak';
const SCHEMA_VERSION = 2;

interface PersistedState {
  schemaVersion?: number;
  drives: VirtualDrive[];
  accounts: CloudAccount[];
  files: CloudFile[];
  transfers: TransferTask[];
  recoveryTasks: RecoveryTask[];
  settings: AppSettings;
  theme: ThemeMode;
}

function parseState(raw: string | null): PersistedState | null {
  if (!raw) return null;
  try {
    const parsed = JSON.parse(raw) as Partial<PersistedState>;
    if (Array.isArray(parsed.drives) && Array.isArray(parsed.accounts) && Array.isArray(parsed.files) && parsed.settings) {
      return {
        schemaVersion: SCHEMA_VERSION,
        drives: parsed.drives.length > 0 ? parsed.drives : INITIAL_DRIVES,
        accounts: parsed.accounts,
        files: parsed.files,
        transfers: parsed.transfers ?? INITIAL_TRANSFERS,
        recoveryTasks: parsed.recoveryTasks ?? INITIAL_RECOVERY,
        settings: {
          ...INITIAL_SETTINGS,
          ...parsed.settings,
          speedSchedule: {
            ...INITIAL_SETTINGS.speedSchedule,
            ...(parsed.settings.speedSchedule ?? {}),
          },
        },
        theme: parsed.theme === 'dark' ? 'dark' : 'light',
      };
    }
  } catch {
    return null;
  }
  return null;
}

function loadInitialState(): PersistedState {
  try {
    // 1. Текущая версия
    const current = parseState(localStorage.getItem(STORAGE_KEY));
    if (current) return current;

    // 2. Автоматическая миграция со старых версий без потери подключённых дисков
    for (const oldKey of LEGACY_KEYS) {
      const migrated = parseState(localStorage.getItem(oldKey));
      if (migrated) {
        localStorage.setItem(BACKUP_KEY, localStorage.getItem(oldKey) ?? '');
        localStorage.setItem(STORAGE_KEY, JSON.stringify(migrated));
        return migrated;
      }
    }

    // 3. Резервная копия, если основной ключ был повреждён
    const fromBackup = parseState(localStorage.getItem(BACKUP_KEY));
    if (fromBackup) return fromBackup;
  } catch {
    // Ignore storage errors and fall back to defaults.
  }
  return {
    schemaVersion: SCHEMA_VERSION,
    drives: INITIAL_DRIVES,
    accounts: INITIAL_ACCOUNTS,
    files: INITIAL_FILES,
    transfers: INITIAL_TRANSFERS,
    recoveryTasks: INITIAL_RECOVERY,
    settings: INITIAL_SETTINGS,
    theme: 'light',
  };
}

export default function App() {
  const [initial] = useState<PersistedState>(() => loadInitialState());
  const [mode, setMode] = useState<WorkspaceMode>('desktop');
  const [desktopTab, setDesktopTab] = useState<AppTab>('drives');
  const [theme, setTheme] = useState<ThemeMode>(initial.theme);

  const [drives, setDrives] = useState<VirtualDrive[]>(initial.drives);
  const [accounts, setAccounts] = useState<CloudAccount[]>(initial.accounts);
  const [files, setFiles] = useState<CloudFile[]>(initial.files);
  const [transfers, setTransfers] = useState<TransferTask[]>(initial.transfers);
  const [recoveryTasks, setRecoveryTasks] = useState<RecoveryTask[]>(initial.recoveryTasks);
  const [settings, setSettings] = useState<AppSettings>(initial.settings);

  const [activeDriveId, setActiveDriveId] = useState<string>(initial.drives[0]?.id ?? 'drv-z');
  const [selectedAccountId, setSelectedAccountId] = useState<string | null>(null);

  const [addModalOpen, setAddModalOpen] = useState(false);
  const [editingAccount, setEditingAccount] = useState<CloudAccount | null>(null);
  const [conflictFile, setConflictFile] = useState<CloudFile | null>(null);
  const [deleteFile, setDeleteFile] = useState<CloudFile | null>(null);
  const [transferFile, setTransferFile] = useState<CloudFile | null>(null);
  const [videoFile, setVideoFile] = useState<CloudFile | null>(null);
  const [recoveryOpen, setRecoveryOpen] = useState(false);
  const [trayOpen, setTrayOpen] = useState(false);
  const [allPaused, setAllPaused] = useState(false);
  const [toasts, setToasts] = useState<ToastMessage[]>([]);

  const pushToast = (text: string, tone: ToastMessage['tone'] = 'info') => {
    const id = `${Date.now()}-${Math.random().toString(36).slice(2, 6)}`;
    setToasts((prev) => [...prev.slice(-3), { id, text, tone }]);
    window.setTimeout(() => {
      setToasts((prev) => prev.filter((t) => t.id !== id));
    }, 3400);
  };

  useEffect(() => {
    document.documentElement.classList.toggle('dark', theme === 'dark');
  }, [theme]);

  useEffect(() => {
    const snapshot: PersistedState = {
      schemaVersion: SCHEMA_VERSION,
      drives,
      accounts,
      files,
      transfers,
      recoveryTasks,
      settings,
      theme,
    };
    try {
      const prev = localStorage.getItem(STORAGE_KEY);
      if (prev) localStorage.setItem(BACKUP_KEY, prev);
      localStorage.setItem(STORAGE_KEY, JSON.stringify(snapshot));
    } catch {
      // Storage quota exceeded or disabled.
    }
  }, [drives, accounts, files, transfers, recoveryTasks, settings, theme]);

  // Smooth simulated transfer progress tick for active tasks
  useEffect(() => {
    if (allPaused) return;
    const timer = window.setInterval(() => {
      setTransfers((prev) => {
        const hasActive = prev.some((t) => t.status === 'active');
        if (!hasActive) return prev;
        return prev.map((t) => {
          if (t.status !== 'active') return t;
          const hour = new Date().getHours();
          const sch = settings.speedSchedule;
          const isDay =
            sch.dayStartHour < sch.nightStartHour
              ? hour >= sch.dayStartHour && hour < sch.nightStartHour
              : hour >= sch.dayStartHour || hour < sch.nightStartHour;
          const effectiveCap = sch.enabled
            ? isDay
              ? sch.dayLimitMbps
              : sch.nightLimitMbps
            : settings.speedLimitMbps;
          const speedCap = effectiveCap > 0 ? Math.min(t.speedMbps, effectiveCap) : t.speedMbps;
          const step = t.sizeMb < 50 ? 6 : 1.8;
          const next = Math.min(100, t.progress + step * (speedCap > 0 ? Math.max(0.5, speedCap / 12) : 1));
          if (next >= 100) {
            return { ...t, progress: 100, status: 'done', speedMbps: 0 };
          }
          return { ...t, progress: next, speedMbps: speedCap || 8.5 };
        });
      });
    }, 900);
    return () => window.clearInterval(timer);
  }, [allPaused, settings.speedLimitMbps, settings.speedSchedule]);

  const handleAddDrive = () => {
    const used = new Set(drives.map((d) => d.letter.replace(':', '').toUpperCase()));
    const candidates = ['Y', 'X', 'V', 'U', 'T', 'M', 'K'];
    const letter = candidates.find((c) => !used.has(c)) ?? 'Q';
    const nextDrive: VirtualDrive = {
      id: `drv-${letter.toLowerCase()}-${Date.now()}`,
      letter: `${letter}:`,
      label: `Диск ${letter}`,
      readOnlyRoot: true,
    };
    setDrives((prev) => [...prev, nextDrive]);
    setActiveDriveId(nextDrive.id);
    pushToast(`Создан виртуальный диск ${letter}:\\ (корень только для чтения)`, 'success');
  };

  const handleAddAccount = (account: CloudAccount) => {
    setAccounts((prev) => [...prev, account]);
    pushToast(`Папка «${account.folderName}» подключена`, 'success');
  };

  const handleSaveAccount = (updated: CloudAccount) => {
    setAccounts((prev) => prev.map((a) => (a.id === updated.id ? updated : a)));
    pushToast(`Сохранено: «${updated.folderName}» (применено без перезапуска)`, 'success');
  };

  const handleRemoveAccount = (id: string) => {
    const target = accounts.find((a) => a.id === id);
    setAccounts((prev) => prev.filter((a) => a.id !== id));
    if (selectedAccountId === id) setSelectedAccountId(null);
    pushToast(`Отключён диск «${target?.folderName ?? ''}»`, 'info');
  };

  const handleReconnect = (id: string) => {
    const target = accounts.find((a) => a.id === id);
    setAccounts((prev) =>
      prev.map((a) => (a.id === id ? { ...a, state: 'online', errorText: undefined } : a)),
    );
    setTransfers((prev) =>
      prev.map((t) =>
        t.status === 'error' && target && t.toLabel === target.folderName
          ? { ...t, status: 'active', errorText: undefined, speedMbps: 7.2 }
          : t,
      ),
    );
    pushToast(`Аккаунт «${target?.folderName ?? ''}» снова в сети`, 'success');
  };

  const handleToggleHidden = (id: string) => {
    const target = accounts.find((a) => a.id === id);
    if (selectedAccountId === id && target && !target.hidden) {
      setSelectedAccountId(null);
    }
    setAccounts((prev) => prev.map((a) => (a.id === id ? { ...a, hidden: !a.hidden } : a)));
    pushToast(
      target?.hidden
        ? `Папка «${target.folderName}» снова видна в Проводнике`
        : `Папка «${target?.folderName ?? ''}» скрыта в Проводнике`,
      'info',
    );
  };

  const handleToggleReadOnly = (id: string) => {
    const target = accounts.find((a) => a.id === id);
    setAccounts((prev) => prev.map((a) => (a.id === id ? { ...a, readOnly: !a.readOnly } : a)));
    pushToast(
      target?.readOnly
        ? `Запись разрешена для «${target.folderName}»`
        : `Включён режим «Только чтение» для «${target?.folderName ?? ''}»`,
      'info',
    );
  };

  const handleToggleEnabled = (id: string) => {
    const target = accounts.find((a) => a.id === id);
    if (selectedAccountId === id && target?.enabled) {
      setSelectedAccountId(null);
    }
    setAccounts((prev) => prev.map((a) => (a.id === id ? { ...a, enabled: !a.enabled } : a)));
  };

  const handleCreateTestFile = (accountId: string) => {
    const acct = accounts.find((a) => a.id === accountId);
    const num = Math.floor(10 + Math.random() * 89);
    const newFile: CloudFile = {
      id: `f-${Date.now()}`,
      accountId,
      name: `Новый документ ${num}.docx`,
      kind: 'doc',
      sizeMb: 1.8,
      updatedAt: 'Только что',
    };
    setFiles((prev) => [newFile, ...prev]);
    setTransfers((prev) => [
      {
        id: `tr-${Date.now()}`,
        fileName: newFile.name,
        fromLabel: 'ПК (локальный кэш)',
        toLabel: acct?.folderName ?? 'Облако',
        sizeMb: newFile.sizeMb,
        progress: 20,
        speedMbps: 6.4,
        status: 'active',
        kind: 'upload',
      },
      ...prev,
    ]);
    pushToast(`«${newFile.name}» отправляется с проверкой целостности`, 'success');
  };

  const handleResolveConflict = (choice: ConflictPolicy, remember: boolean) => {
    if (!conflictFile) return;
    const owner = accounts.find((a) => a.id === conflictFile.accountId);
    if (remember && owner) {
      setAccounts((prev) =>
        prev.map((a) => (a.id === owner.id ? { ...a, conflictPolicy: choice } : a)),
      );
    }
    if (choice === 'rename_copy') {
      const extIdx = conflictFile.name.lastIndexOf('.');
      const base = extIdx > 0 ? conflictFile.name.slice(0, extIdx) : conflictFile.name;
      const ext = extIdx > 0 ? conflictFile.name.slice(extIdx) : '';
      const copy: CloudFile = {
        ...conflictFile,
        id: `f-copy-${Date.now()}`,
        name: `${base} (копия 28.12)${ext}`,
        updatedAt: 'Только что',
      };
      setFiles((prev) => [copy, ...prev]);
      pushToast(`Сохранена копия «${copy.name}»`, 'success');
    } else if (choice === 'keep_local') {
      pushToast(`Оставлена версия с устройства для «${conflictFile.name}»`, 'info');
    } else {
      pushToast(`Оставлена облачная версия для «${conflictFile.name}»`, 'info');
    }
    setConflictFile(null);
  };

  const handleConfirmDelete = (moveToTrash: boolean) => {
    if (!deleteFile) return;
    if (moveToTrash) {
      setFiles((prev) =>
        prev.map((f) =>
          f.id === deleteFile.id ? { ...f, deleted: true, deletedAt: 'Только что' } : f,
        ),
      );
      pushToast(`«${deleteFile.name}» перемещён в корзину облака`, 'info');
    } else {
      setFiles((prev) => prev.filter((f) => f.id !== deleteFile.id));
      pushToast(`«${deleteFile.name}» удалён навсегда`, 'warning');
    }
    setDeleteFile(null);
  };

  const handleConfirmTransfer = (targetAccountId: string, transferMode: 'copy' | 'move') => {
    if (!transferFile) return;
    const src = accounts.find((a) => a.id === transferFile.accountId);
    const dst = accounts.find((a) => a.id === targetAccountId);
    if (!dst) return;
    const cloned: CloudFile = {
      ...transferFile,
      id: `f-tr-${Date.now()}`,
      accountId: targetAccountId,
      updatedAt: 'Только что',
    };
    setFiles((prev) =>
      transferMode === 'move'
        ? [cloned, ...prev.filter((f) => f.id !== transferFile.id)]
        : [cloned, ...prev],
    );
    setTransfers((prev) => [
      {
        id: `tr-${Date.now()}`,
        fileName: transferFile.name,
        fromLabel: src?.folderName ?? 'Облако',
        toLabel: dst.folderName,
        sizeMb: transferFile.sizeMb || 1,
        progress: 12,
        speedMbps: 9.8,
        status: 'active',
        kind: 'cloud-to-cloud',
      },
      ...prev,
    ]);
    pushToast(
      transferMode === 'move'
        ? `Перенос «${transferFile.name}» в «${dst.folderName}» добавлен в очередь`
        : `Копирование «${transferFile.name}» в «${dst.folderName}» добавлено в очередь`,
      'success',
    );
    setTransferFile(null);
  };

  const handleResumeRecovery = () => {
    const newTasks: TransferTask[] = recoveryTasks.map((r) => ({
      id: `tr-rec-${r.id}`,
      fileName: r.fileName,
      fromLabel: 'Локальный кэш',
      toLabel: r.targetFolder,
      sizeMb: r.sizeMb,
      progress: r.percentSaved,
      speedMbps: 8.6,
      status: 'active',
      kind: 'upload',
    }));
    setTransfers((prev) => [...newTasks, ...prev]);
    setRecoveryTasks([]);
    setRecoveryOpen(false);
    pushToast('Недогруженные файлы возвращены в очередь', 'success');
  };

  const handleDiscardRecovery = () => {
    setRecoveryTasks([]);
    setRecoveryOpen(false);
    pushToast('Очередь восстановления очищена', 'info');
  };

  const handleExportConfig = () => {
    const payload = JSON.stringify({ drives, accounts, settings }, null, 2);
    const blob = new Blob([payload], { type: 'application/json' });
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = 'onedisk-config-backup.json';
    document.body.appendChild(a);
    a.click();
    a.remove();
    URL.revokeObjectURL(url);
    pushToast('Резервная копия настроек сохранена (без паролей)', 'success');
  };

  const handleResetDemo = () => {
    localStorage.removeItem(STORAGE_KEY);
    setDrives(INITIAL_DRIVES);
    setAccounts(INITIAL_ACCOUNTS);
    setFiles(INITIAL_FILES);
    setTransfers(INITIAL_TRANSFERS);
    setRecoveryTasks(INITIAL_RECOVERY);
    setSettings(INITIAL_SETTINGS);
    setActiveDriveId(INITIAL_DRIVES[0].id);
    setSelectedAccountId(null);
    setTrayOpen(false);
    pushToast('Состояние прототипа сброшено к исходному', 'info');
  };

  const activeTransfers = transfers.filter((t) => t.status === 'active').length;
  const expiredCount = accounts.filter((a) => a.state === 'expired').length;
  const totalUsedGb = accounts.reduce((s, a) => s + a.usedGb, 0);
  const totalCapGb = accounts.reduce((s, a) => s + a.totalGb, 0);

  return (
    <div className="min-h-screen bg-[#F4F6F9] text-[#151B26] transition-colors dark:bg-[#0F141B] dark:text-[#ECF1F7]">
      {/* Верхняя строка (ровно 3 зоны по дизайн-контракту) */}
      <header className="sticky top-0 z-30 border-b border-[#E5E9F0] bg-white/95 backdrop-blur-md dark:border-[#263140] dark:bg-[#141B24]/95">
        <div className="mx-auto flex h-14 max-w-[1440px] items-center justify-between gap-8 px-4 sm:px-6">
          <button
            type="button"
            onClick={() => setMode('desktop')}
            className="whitespace-nowrap shrink-0 text-base font-bold tracking-tight text-[#151B26] dark:text-[#ECF1F7]"
          >
            Единый Диск
          </button>

          <nav className="flex items-center gap-5 sm:gap-7" aria-label="Режим просмотра">
            {[
              { id: 'desktop' as WorkspaceMode, label: 'ПК (Windows)' },
              { id: 'android' as WorkspaceMode, label: 'Телефон (Android)' },
              { id: 'sources' as WorkspaceMode, label: 'Исходники' },
            ].map((item) => (
              <button
                key={item.id}
                type="button"
                onClick={() => setMode(item.id)}
                className={`relative whitespace-nowrap shrink-0 py-4 text-sm font-medium transition-colors ${
                  mode === item.id
                    ? 'text-[#1677E8] dark:text-[#3B96FF]'
                    : 'text-[#5A6577] hover:text-[#151B26] dark:text-[#96A4B7] dark:hover:text-[#ECF1F7]'
                }`}
              >
                {item.label}
                {mode === item.id && (
                  <span
                    className="absolute right-0 bottom-0 left-0 h-0.5 rounded-full bg-[#1677E8] dark:bg-[#3B96FF]"
                    aria-hidden="true"
                  />
                )}
              </button>
            ))}
          </nav>

          <button
            type="button"
            onClick={() => setTheme((t) => (t === 'dark' ? 'light' : 'dark'))}
            className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-xl border border-[#D7DEE8] bg-white px-3 py-1.5 text-xs font-medium text-[#151B26] transition-colors hover:bg-[#F4F6F9] dark:border-[#313E50] dark:bg-[#18202B] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
          >
            {theme === 'dark' ? <Sun className="h-3.5 w-3.5" /> : <Moon className="h-3.5 w-3.5" />}
            <span>{theme === 'dark' ? 'Светлая' : 'Тёмная'}</span>
          </button>
        </div>
      </header>

      <main className="mx-auto max-w-[1440px] px-4 py-6 sm:px-6">
        {mode === 'desktop' ? (
          <div className="overflow-hidden rounded-2xl border border-[#E5E9F0] bg-[#F8FAFC] shadow-sm dark:border-[#263140] dark:bg-[#121821]">
            <div className="grid min-h-[680px] grid-cols-1 lg:grid-cols-[248px_1fr]">
              {/* Боковое меню нативной Windows-программы */}
              <aside className="flex flex-col justify-between border-b border-[#E5E9F0] bg-white p-3 lg:border-r lg:border-b-0 dark:border-[#263140] dark:bg-[#18202B]">
                <div className="space-y-1">
                  {[
                    {
                      id: 'drives' as AppTab,
                      label: 'Диски и папки',
                      meta: expiredCount > 0 ? `${expiredCount} вход` : `${accounts.length}`,
                      icon: Cloud,
                    },
                    {
                      id: 'files' as AppTab,
                      label: 'Файлы',
                      meta: drives.find((d) => d.id === activeDriveId)?.letter ?? 'Z:',
                      icon: Folder,
                    },
                    {
                      id: 'transfers' as AppTab,
                      label: 'Передачи',
                      meta: activeTransfers > 0 ? `${activeTransfers} акт.` : '',
                      icon: ArrowLeftRight,
                    },
                    { id: 'settings' as AppTab, label: 'Настройки', meta: '', icon: Settings },
                  ].map((item) => {
                    const Icon = item.icon;
                    const active = desktopTab === item.id;
                    return (
                      <button
                        key={item.id}
                        type="button"
                        onClick={() => setDesktopTab(item.id)}
                        className={`flex w-full items-center justify-between rounded-xl px-3 py-2.5 text-sm font-medium transition-colors ${
                          active
                            ? 'bg-[#F0F6FE] text-[#1677E8] dark:bg-[#1E2E42] dark:text-[#3B96FF]'
                            : 'text-[#394252] hover:bg-[#F4F6F9] dark:text-[#C5D0DF] dark:hover:bg-[#1F2937]'
                        }`}
                      >
                        <span className="inline-flex items-center gap-2.5">
                          <Icon className="h-4 w-4 shrink-0" />
                          <span className="whitespace-nowrap">{item.label}</span>
                        </span>
                        {item.meta && (
                          <span
                            className={`text-xs tabular-nums ${
                              item.id === 'drives' && expiredCount > 0
                                ? 'text-[#D97706]'
                                : 'text-[#7D899B] dark:text-[#8494A8]'
                            }`}
                          >
                            {item.meta}
                          </span>
                        )}
                      </button>
                    );
                  })}
                </div>

                {/* Имитация меню системного трея Windows */}
                <div className="relative mt-6 space-y-2 border-t border-[#ECEFF4] pt-3 dark:border-[#232D3B]">
                  {trayOpen && (
                    <div className="absolute right-0 bottom-full left-0 z-20 mb-2 rounded-xl border border-[#E5E9F0] bg-white p-2 shadow-xl dark:border-[#2F3C4E] dark:bg-[#1D2735]">
                      <div className="px-2 py-1 text-[11px] font-medium text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                        Свободно: {formatGb(totalCapGb - totalUsedGb)} · ОЗУ {settings.ramUsageMb} МБ
                      </div>
                      <button
                        type="button"
                        onClick={() => {
                          setAllPaused((p) => !p);
                          setTrayOpen(false);
                          pushToast(allPaused ? 'Передачи возобновлены' : 'Все передачи на паузе', 'info');
                        }}
                        className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-xs text-[#151B26] hover:bg-[#F4F6F9] dark:text-[#ECF1F7] dark:hover:bg-[#273446]"
                      >
                        {allPaused ? <Play className="h-3.5 w-3.5" /> : <Pause className="h-3.5 w-3.5" />}
                        <span>{allPaused ? 'Продолжить все' : 'Пауза синхронизации'}</span>
                      </button>
                      <button
                        type="button"
                        onClick={() => {
                          setTrayOpen(false);
                          setDesktopTab('files');
                        }}
                        className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-xs text-[#151B26] hover:bg-[#F4F6F9] dark:text-[#ECF1F7] dark:hover:bg-[#273446]"
                      >
                        <Folder className="h-3.5 w-3.5" />
                        <span>Открыть {drives[0]?.letter ?? 'Z:'}\</span>
                      </button>
                      <button
                        type="button"
                        onClick={handleResetDemo}
                        className="flex w-full items-center gap-2 rounded-lg px-2 py-1.5 text-left text-xs text-[#5A6577] hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#273446]"
                      >
                        <RotateCcw className="h-3.5 w-3.5" />
                        <span>Сбросить тест</span>
                      </button>
                    </div>
                  )}

                  <button
                    type="button"
                    onClick={() => setTrayOpen((v) => !v)}
                    className="flex w-full items-center justify-between rounded-xl px-3 py-2 text-xs text-[#5A6577] transition-colors hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#1F2937]"
                  >
                    <span>Меню трея Windows</span>
                    <span className="tabular-nums">{allPaused ? 'Пауза' : `${settings.ramUsageMb} МБ`}</span>
                  </button>
                </div>
              </aside>

              {/* Основная область Windows */}
              <div className="p-5 sm:p-6">
                {desktopTab === 'drives' && (
                  <DrivesView
                    drives={drives}
                    accounts={accounts}
                    hierarchy={settings.hierarchy}
                    activeDriveId={activeDriveId}
                    onSelectDrive={setActiveDriveId}
                    onAddDrive={handleAddDrive}
                    onChangeHierarchy={(hierarchy) => setSettings((s) => ({ ...s, hierarchy }))}
                    onAddAccount={() => setAddModalOpen(true)}
                    onEditAccount={(acct) => setEditingAccount(acct)}
                    onReconnect={handleReconnect}
                    onToggleHidden={handleToggleHidden}
                    onToggleReadOnly={handleToggleReadOnly}
                    onToggleEnabled={handleToggleEnabled}
                    onOpenInFiles={(acctId, drvId) => {
                      setActiveDriveId(drvId);
                      setSelectedAccountId(acctId);
                      setDesktopTab('files');
                    }}
                  />
                )}

                {desktopTab === 'files' && (
                  <FilesView
                    drives={drives}
                    accounts={accounts}
                    files={files}
                    hierarchy={settings.hierarchy}
                    activeDriveId={activeDriveId}
                    selectedAccountId={selectedAccountId}
                    onSelectDrive={setActiveDriveId}
                    onSelectAccount={setSelectedAccountId}
                    onCreateFile={handleCreateTestFile}
                    onRootWriteBlocked={() =>
                      pushToast(
                        selectedAccountId
                          ? 'Эта папка в режиме «Только чтение» — запись запрещена'
                          : 'Корень диска защищён: выберите папку конкретного облака',
                        'warning',
                      )
                    }
                    onRequestTransfer={(file) => setTransferFile(file)}
                    onRequestConflict={(file) => setConflictFile(file)}
                    onRequestDelete={(file) => setDeleteFile(file)}
                    onRestoreTrash={(id) => {
                      setFiles((prev) =>
                        prev.map((f) => (f.id === id ? { ...f, deleted: false, deletedAt: undefined } : f)),
                      );
                      pushToast('Файл восстановлен из корзины', 'success');
                    }}
                    onPreviewVideo={(file) => setVideoFile(file)}
                    onRefresh={() => pushToast('Список файлов обновлён', 'info')}
                  />
                )}

                {desktopTab === 'transfers' && (
                  <TransfersView
                    transfers={transfers}
                    recoveryTasks={recoveryTasks}
                    speedLimitMbps={settings.speedLimitMbps}
                    speedSchedule={settings.speedSchedule}
                    onChangeSpeedLimit={(speedLimitMbps) => setSettings((s) => ({ ...s, speedLimitMbps }))}
                    onChangeSchedule={(speedSchedule) => {
                      setSettings((s) => ({ ...s, speedSchedule }));
                      pushToast(
                        speedSchedule.enabled
                          ? 'Ночной режим скорости включён'
                          : 'Ночной режим скорости выключен',
                        'info',
                      );
                    }}
                    onTogglePause={(id) =>
                      setTransfers((prev) =>
                        prev.map((t) =>
                          t.id === id
                            ? {
                                ...t,
                                status: t.status === 'paused' ? 'active' : 'paused',
                                speedMbps: t.status === 'paused' ? 8.2 : 0,
                              }
                            : t,
                        ),
                      )
                    }
                    onRetry={(id) =>
                      setTransfers((prev) =>
                        prev.map((t) =>
                          t.id === id
                            ? { ...t, status: 'active', errorText: undefined, speedMbps: 7.4 }
                            : t,
                        ),
                      )
                    }
                    onRemove={(id) => setTransfers((prev) => prev.filter((t) => t.id !== id))}
                    onClearCompleted={() => setTransfers((prev) => prev.filter((t) => t.status !== 'done'))}
                    onOpenRecovery={() => setRecoveryOpen(true)}
                  />
                )}

                {desktopTab === 'settings' && (
                  <SettingsView
                    settings={settings}
                    onChange={(partial) => setSettings((s) => ({ ...s, ...partial }))}
                    onClearCache={() => {
                      setSettings((s) => ({ ...s, cacheUsedGb: 0 }));
                      pushToast('Локальный кэш очищен', 'success');
                    }}
                    onExportConfig={handleExportConfig}
                    onImportConfig={() =>
                      pushToast('Импорт доступен в нативном приложении (с проверкой пароля)', 'info')
                    }
                  />
                )}
              </div>
            </div>
          </div>
        ) : mode === 'android' ? (
          <PhoneFrame
            accounts={accounts}
            files={files}
            transfers={transfers}
            recoveryTasks={recoveryTasks}
            settings={settings}
            onAddAccount={() => setAddModalOpen(true)}
            onEditAccount={(acct) => setEditingAccount(acct)}
            onReconnect={handleReconnect}
            onTogglePause={(id) =>
              setTransfers((prev) =>
                prev.map((t) =>
                  t.id === id
                    ? {
                        ...t,
                        status: t.status === 'paused' ? 'active' : 'paused',
                        speedMbps: t.status === 'paused' ? 8.2 : 0,
                      }
                    : t,
                ),
              )
            }
            onRetry={(id) =>
              setTransfers((prev) =>
                prev.map((t) =>
                  t.id === id
                    ? { ...t, status: 'active', errorText: undefined, speedMbps: 7.4 }
                    : t,
                ),
              )
            }
            onRequestDelete={(file) => setDeleteFile(file)}
            onOpenRecovery={() => setRecoveryOpen(true)}
            onChangeSettings={(partial) => setSettings((s) => ({ ...s, ...partial }))}
            onClearCache={() => {
              setSettings((s) => ({ ...s, cacheUsedGb: 0 }));
              pushToast('Локальный кэш очищен', 'success');
            }}
          />
        ) : (
          <SourcesView />
        )}
      </main>

      {/* Модальные окна */}
      <AddAccountModal
        open={addModalOpen}
        drives={drives}
        defaultDriveId={activeDriveId}
        onClose={() => setAddModalOpen(false)}
        onAdd={handleAddAccount}
      />

      <EditAccountModal
        account={editingAccount}
        drives={drives}
        onClose={() => setEditingAccount(null)}
        onSave={handleSaveAccount}
        onRemove={handleRemoveAccount}
      />

      <ConflictModal
        file={conflictFile}
        folderName={accounts.find((a) => a.id === conflictFile?.accountId)?.folderName ?? ''}
        onClose={() => setConflictFile(null)}
        onResolve={handleResolveConflict}
      />

      <DeleteModal
        file={deleteFile}
        onClose={() => setDeleteFile(null)}
        onConfirm={handleConfirmDelete}
      />

      <TransferPickerModal
        file={transferFile}
        accounts={accounts}
        onClose={() => setTransferFile(null)}
        onConfirm={handleConfirmTransfer}
      />

      <RecoveryModal
        tasks={recoveryTasks}
        open={recoveryOpen}
        onClose={() => setRecoveryOpen(false)}
        onResumeAll={handleResumeRecovery}
        onDiscardAll={handleDiscardRecovery}
      />

      {videoFile && (
        <div
          className="fixed inset-0 z-50 flex items-center justify-center bg-black/55 p-4 backdrop-blur-[2px]"
          role="dialog"
          aria-modal="true"
        >
          <div className="w-full max-w-lg overflow-hidden rounded-2xl border border-[#263140] bg-[#141B24] text-white shadow-2xl">
            <div className="flex items-center justify-between border-b border-[#263140] px-4 py-3">
              <span className="truncate text-sm font-semibold">{videoFile.name}</span>
              <button
                type="button"
                onClick={() => setVideoFile(null)}
                className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[#96A4B7] hover:bg-white/10"
                aria-label="Закрыть"
              >
                <X className="h-4 w-4" />
              </button>
            </div>
            <div className="flex aspect-video flex-col items-center justify-center gap-2 bg-[#0B0F14] px-6 text-center">
              <Play className="h-10 w-10 text-[#3B96FF]" />
              <p className="text-sm font-medium text-[#ECF1F7]">
                Потоковый просмотр ({formatSizeMb(videoFile.sizeMb)})
              </p>
              <p className="max-w-sm text-xs text-[#96A4B7]">
                В нативной версии видео начинает играть сразу по HTTP Range без полного скачивания файла на диск.
              </p>
            </div>
          </div>
        </div>
      )}

      {/* Уведомления */}
      {toasts.length > 0 && (
        <div className="fixed right-4 bottom-4 z-50 flex max-w-sm flex-col gap-2" aria-live="polite">
          {toasts.map((t) => (
            <div
              key={t.id}
              className={`rounded-xl border px-4 py-2.5 text-sm font-medium shadow-lg ${
                t.tone === 'warning'
                  ? 'border-[#D97706]/40 bg-[#FFFBEB] text-[#92400E] dark:bg-[#2A2112] dark:text-[#FCD34D]'
                  : t.tone === 'error'
                    ? 'border-[#DC2626]/40 bg-[#FEF2F2] text-[#991B1B] dark:bg-[#2C1618] dark:text-[#FCA5A5]'
                    : t.tone === 'success'
                      ? 'border-[#16A34A]/35 bg-[#F0FDF4] text-[#166534] dark:bg-[#11261B] dark:text-[#86EFAC]'
                      : 'border-[#E5E9F0] bg-white text-[#151B26] dark:border-[#313E50] dark:bg-[#18202B] dark:text-[#ECF1F7]'
              }`}
            >
              {t.text}
            </div>
          ))}
        </div>
      )}
    </div>
  );
}
