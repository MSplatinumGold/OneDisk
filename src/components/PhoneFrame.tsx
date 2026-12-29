import { useState } from 'react';
import {
  AlertCircle,
  ArrowLeft,
  ArrowLeftRight,
  CheckCircle2,
  Cloud,
  Folder,
  FolderOpen,
  Pause,
  Play,
  Plus,
  RefreshCw,
  Search,
  Settings,
  Smartphone,
  Trash2,
} from 'lucide-react';
import { SERVICES } from '../data/seed';
import type {
  AppSettings,
  AppTab,
  CloudAccount,
  CloudFile,
  RecoveryTask,
  TransferTask,
} from '../types/app';
import { formatGb, formatSizeMb } from '../utils/format';
import { ServiceGlyph } from './ServiceGlyph';

interface PhoneFrameProps {
  accounts: CloudAccount[];
  files: CloudFile[];
  transfers: TransferTask[];
  recoveryTasks: RecoveryTask[];
  settings: AppSettings;
  onAddAccount: () => void;
  onEditAccount: (acct: CloudAccount) => void;
  onReconnect: (id: string) => void;
  onTogglePause: (id: string) => void;
  onRetry: (id: string) => void;
  onRequestDelete: (file: CloudFile) => void;
  onOpenRecovery: () => void;
  onChangeSettings: (partial: Partial<AppSettings>) => void;
  onClearCache: () => void;
}

export function PhoneFrame({
  accounts,
  files,
  transfers,
  recoveryTasks,
  settings,
  onAddAccount,
  onEditAccount,
  onReconnect,
  onTogglePause,
  onRetry,
  onRequestDelete,
  onOpenRecovery,
  onChangeSettings,
  onClearCache,
}: PhoneFrameProps) {
  const [tab, setTab] = useState<AppTab>('drives');
  const [safMode, setSafMode] = useState(false);
  const [openAccountId, setOpenAccountId] = useState<string | null>(null);
  const [query, setQuery] = useState('');

  const totalUsed = accounts.reduce((s, a) => s + a.usedGb, 0);
  const totalCap = accounts.reduce((s, a) => s + a.totalGb, 0);
  const openAccount = openAccountId
    ? accounts.find((a) => a.id === openAccountId && a.enabled && !a.hidden) ?? null
    : null;

  const visibleFiles = query.trim()
    ? files.filter((f) => !f.deleted && f.name.toLowerCase().includes(query.trim().toLowerCase()))
    : openAccount
      ? files.filter((f) => f.accountId === openAccount.id && !f.deleted)
      : [];

  const activeTransfers = transfers.filter((t) => t.status === 'active').length;

  return (
    <div className="mx-auto grid max-w-6xl grid-cols-1 items-start gap-8 lg:grid-cols-[minmax(0,400px)_1fr]">
      {/* Экран Android */}
      <div className="mx-auto w-full max-w-[390px] overflow-hidden rounded-[36px] border-[8px] border-[#1E2631] bg-[#F4F6F9] shadow-2xl dark:border-[#2C3747] dark:bg-[#0F141B]">
        {/* Системная полоска */}
        <div className="flex items-center justify-between bg-white px-6 pt-2.5 pb-1 text-[11px] font-medium text-[#5A6577] tabular-nums dark:bg-[#18202B] dark:text-[#96A4B7]">
          <span>20:35</span>
          <span className="h-3.5 w-16 rounded-full bg-[#151B26]/10 dark:bg-white/10" aria-hidden="true" />
          <span>Wi-Fi</span>
        </div>

        {/* Верхняя шапка приложения */}
        <div className="flex h-14 items-center justify-between border-b border-[#E5E9F0] bg-white px-4 dark:border-[#263140] dark:bg-[#18202B]">
          <div className="flex min-w-0 items-center gap-2">
            {tab === 'files' && openAccount && (
              <button
                type="button"
                onClick={() => setOpenAccountId(null)}
                className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-full text-[#151B26] hover:bg-[#F4F6F9] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
                aria-label="Назад"
              >
                <ArrowLeft className="h-5 w-5" />
              </button>
            )}
            <span className="truncate text-base font-bold text-[#151B26] dark:text-[#ECF1F7]">
              {safMode
                ? 'Файлы Android (SAF)'
                : tab === 'drives'
                  ? 'Единый Диск'
                  : tab === 'files'
                    ? openAccount
                      ? openAccount.folderName
                      : 'Все облака'
                    : tab === 'transfers'
                      ? 'Передачи'
                      : 'Настройки'}
            </span>
          </div>
          {tab === 'drives' && !safMode && (
            <button
              type="button"
              onClick={onAddAccount}
              className="inline-flex h-10 w-10 shrink-0 items-center justify-center rounded-full bg-[#1677E8] text-white dark:bg-[#3B96FF] dark:text-[#081320]"
              aria-label="Добавить диск"
            >
              <Plus className="h-5 w-5" />
            </button>
          )}
        </div>

        {/* Контент экрана */}
        <div className="h-[580px] overflow-y-auto px-3.5 py-3.5">
          {safMode ? (
            <div className="space-y-3">
              <div className="rounded-2xl bg-white p-3.5 text-xs leading-relaxed text-[#5A6577] dark:bg-[#18202B] dark:text-[#96A4B7]">
                Так ваши диски видны прямо в системном файловом менеджере Android и при отправке файлов в Telegram.
              </div>
              <div className="divide-y divide-[#ECEFF4] overflow-hidden rounded-2xl border border-[#E5E9F0] bg-white dark:divide-[#232D3B] dark:border-[#263140] dark:bg-[#18202B]">
                {accounts
                  .filter((a) => a.enabled && !a.hidden)
                  .map((a) => (
                    <button
                      key={a.id}
                      type="button"
                      onClick={() => {
                        setSafMode(false);
                        setTab('files');
                        setOpenAccountId(a.id);
                      }}
                      className="flex min-h-[56px] w-full items-center gap-3 px-3.5 py-2.5 text-left active:bg-[#F4F6F9] dark:active:bg-[#222C3A]"
                    >
                      <FolderOpen className="h-5 w-5 shrink-0 text-[#1677E8] dark:text-[#3B96FF]" />
                      <div className="min-w-0 flex-1">
                        <div className="truncate text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
                          {a.folderName}
                        </div>
                        <div className="truncate text-xs text-[#5A6577] dark:text-[#96A4B7]">
                          {SERVICES[a.service].name} · {formatGb(a.totalGb - a.usedGb)} свободно
                        </div>
                      </div>
                    </button>
                  ))}
              </div>
            </div>
          ) : tab === 'drives' ? (
            <div className="space-y-3">
              <div className="rounded-2xl border border-[#E5E9F0] bg-white p-4 dark:border-[#263140] dark:bg-[#18202B]">
                <div className="text-xs text-[#5A6577] dark:text-[#96A4B7]">Свободно суммарно</div>
                <div className="mt-0.5 text-2xl font-bold tracking-tight text-[#151B26] tabular-nums dark:text-[#ECF1F7]">
                  {formatGb(totalCap - totalUsed)}
                </div>
                <div className="mt-2 h-1.5 w-full overflow-hidden rounded-full bg-[#EAEFF5] dark:bg-[#242F3E]">
                  <div
                    className="h-full rounded-full bg-[#1677E8] dark:bg-[#3B96FF]"
                    style={{ width: `${Math.round((totalUsed / Math.max(1, totalCap)) * 100)}%` }}
                  />
                </div>
                <div className="mt-1.5 text-[11px] text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                  {formatGb(totalUsed)} из {formatGb(totalCap)} · {accounts.length} аккаунтов
                </div>
              </div>

              <div className="divide-y divide-[#ECEFF4] overflow-hidden rounded-2xl border border-[#E5E9F0] bg-white dark:divide-[#232D3B] dark:border-[#263140] dark:bg-[#18202B]">
                {accounts.map((a) => (
                  <div
                    key={a.id}
                    className="flex min-h-[64px] items-center justify-between gap-2 px-3.5 py-2.5"
                  >
                    <button
                      type="button"
                      onClick={() => onEditAccount(a)}
                      className="flex min-w-0 flex-1 items-center gap-3 text-left"
                    >
                      <ServiceGlyph service={a.service} size="sm" />
                      <div className="min-w-0 flex-1">
                        <div className="truncate text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
                          {a.folderName}
                        </div>
                        <div className="truncate text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                          {a.group} · {formatGb(a.usedGb)}/{formatGb(a.totalGb)}
                        </div>
                      </div>
                    </button>
                    {a.state === 'expired' ? (
                      <button
                        type="button"
                        onClick={() => onReconnect(a.id)}
                        className="min-h-[36px] shrink-0 rounded-xl bg-[#D97706] px-2.5 text-xs font-semibold text-white"
                      >
                        Войти
                      </button>
                    ) : a.enabled ? (
                      <CheckCircle2 className="h-4 w-4 shrink-0 text-[#16A34A]" />
                    ) : (
                      <AlertCircle className="h-4 w-4 shrink-0 text-[#7D899B]" />
                    )}
                  </div>
                ))}
              </div>
            </div>
          ) : tab === 'files' ? (
            <div className="space-y-3">
              <div className="relative">
                <Search className="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-[#7D899B]" />
                <input
                  type="text"
                  value={query}
                  onChange={(e) => setQuery(e.target.value)}
                  placeholder="Поиск по всем облакам…"
                  className="h-11 w-full rounded-2xl border border-[#D7DEE8] bg-white pr-3 pl-9 text-sm text-[#151B26] focus:border-[#1677E8] focus:outline-none dark:border-[#313E50] dark:bg-[#18202B] dark:text-[#ECF1F7]"
                />
              </div>

              <div className="divide-y divide-[#ECEFF4] overflow-hidden rounded-2xl border border-[#E5E9F0] bg-white dark:divide-[#232D3B] dark:border-[#263140] dark:bg-[#18202B]">
                {!openAccount && !query.trim() ? (
                  accounts
                    .filter((a) => a.enabled && !a.hidden)
                    .map((a) => (
                      <button
                        key={a.id}
                        type="button"
                        onClick={() => setOpenAccountId(a.id)}
                        className="flex min-h-[56px] w-full items-center gap-3 px-3.5 py-2.5 text-left"
                      >
                        <Folder className="h-5 w-5 shrink-0 text-[#1677E8] dark:text-[#3B96FF]" />
                        <div className="min-w-0 flex-1">
                          <div className="truncate text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
                            {a.folderName}
                          </div>
                          <div className="truncate text-xs text-[#5A6577] dark:text-[#96A4B7]">
                            {a.email}
                          </div>
                        </div>
                      </button>
                    ))
                ) : visibleFiles.length === 0 ? (
                  <div className="p-8 text-center text-sm text-[#5A6577] dark:text-[#96A4B7]">
                    Файлов не найдено
                  </div>
                ) : (
                  visibleFiles.map((f) => (
                    <div key={f.id} className="flex min-h-[56px] items-center justify-between gap-2 px-3.5 py-2.5">
                      <div className="min-w-0 flex-1">
                        <div className="truncate text-sm font-medium text-[#151B26] dark:text-[#ECF1F7]">
                          {f.name}
                        </div>
                        <div className="text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                          {formatSizeMb(f.sizeMb)} · {f.updatedAt}
                        </div>
                      </div>
                      {f.kind !== 'folder' && (
                        <button
                          type="button"
                          onClick={() => onRequestDelete(f)}
                          className="inline-flex h-11 w-11 shrink-0 items-center justify-center rounded-xl text-[#DC2626] active:bg-[#DC2626]/10"
                          aria-label="Удалить"
                        >
                          <Trash2 className="h-4 w-4" />
                        </button>
                      )}
                    </div>
                  ))
                )}
              </div>
            </div>
          ) : tab === 'transfers' ? (
            <div className="space-y-3">
              {recoveryTasks.length > 0 && (
                <button
                  type="button"
                  onClick={onOpenRecovery}
                  className="flex w-full items-center justify-between rounded-2xl border border-[#D97706]/40 bg-[#FFFBEB] px-3.5 py-3 text-left dark:bg-[#2A2112]"
                >
                  <div className="min-w-0 pr-2">
                    <div className="text-xs font-semibold text-[#92400E] dark:text-[#FCD34D]">
                      Есть недогруженные файлы ({recoveryTasks.length})
                    </div>
                    <div className="text-[11px] text-[#92400E]/80 dark:text-[#FDE68A]/80">
                      Нажмите, чтобы решить
                    </div>
                  </div>
                  <RefreshCw className="h-4 w-4 shrink-0 text-[#D97706]" />
                </button>
              )}
              <div className="divide-y divide-[#ECEFF4] overflow-hidden rounded-2xl border border-[#E5E9F0] bg-white dark:divide-[#232D3B] dark:border-[#263140] dark:bg-[#18202B]">
                {transfers.map((t) => (
                  <div key={t.id} className="space-y-2 px-3.5 py-3">
                    <div className="flex items-start justify-between gap-2">
                      <div className="min-w-0">
                        <div className="truncate text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
                          {t.fileName}
                        </div>
                        <div className="text-[11px] text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                          {t.fromLabel} → {t.toLabel} · {Math.round(t.progress)}%
                        </div>
                      </div>
                      {(t.status === 'active' || t.status === 'paused') && (
                        <button
                          type="button"
                          onClick={() => onTogglePause(t.id)}
                          className="inline-flex h-9 w-9 shrink-0 items-center justify-center rounded-xl border border-[#D7DEE8] dark:border-[#313E50]"
                          aria-label="Пауза"
                        >
                          {t.status === 'paused' ? <Play className="h-4 w-4" /> : <Pause className="h-4 w-4" />}
                        </button>
                      )}
                      {t.status === 'error' && (
                        <button
                          type="button"
                          onClick={() => onRetry(t.id)}
                          className="min-h-[36px] shrink-0 rounded-xl bg-[#1677E8] px-2.5 text-xs font-semibold text-white"
                        >
                          Повтор
                        </button>
                      )}
                    </div>
                    <div className="h-1.5 w-full overflow-hidden rounded-full bg-[#EAEFF5] dark:bg-[#242F3E]">
                      <div
                        className={`h-full rounded-full ${
                          t.status === 'error'
                            ? 'bg-[#DC2626]'
                            : t.status === 'done'
                              ? 'bg-[#16A34A]'
                              : 'bg-[#1677E8] dark:bg-[#3B96FF]'
                        }`}
                        style={{ width: `${t.progress}%` }}
                      />
                    </div>
                  </div>
                ))}
              </div>
            </div>
          ) : (
            <div className="space-y-3">
              <div className="space-y-3 rounded-2xl border border-[#E5E9F0] bg-white p-4 dark:border-[#263140] dark:bg-[#18202B]">
                <label className="flex min-h-[44px] items-center justify-between gap-3 text-sm text-[#151B26] dark:text-[#ECF1F7]">
                  <span>Потоковое видео</span>
                  <input
                    type="checkbox"
                    checked={settings.streamMedia}
                    onChange={(e) => onChangeSettings({ streamMedia: e.target.checked })}
                    className="h-4 w-4 accent-[#1677E8]"
                  />
                </label>
                <label className="flex min-h-[44px] items-center justify-between gap-3 text-sm text-[#151B26] dark:text-[#ECF1F7]">
                  <span>Эскизы фото</span>
                  <input
                    type="checkbox"
                    checked={settings.thumbnails}
                    onChange={(e) => onChangeSettings({ thumbnails: e.target.checked })}
                    className="h-4 w-4 accent-[#1677E8]"
                  />
                </label>
                <label className="flex min-h-[44px] items-center justify-between gap-3 text-sm text-[#151B26] dark:text-[#ECF1F7]">
                  <span>Прокси HTTP / SOCKS5</span>
                  <input
                    type="checkbox"
                    checked={settings.globalProxy.enabled}
                    onChange={(e) =>
                      onChangeSettings({
                        globalProxy: { ...settings.globalProxy, enabled: e.target.checked },
                      })
                    }
                    className="h-4 w-4 accent-[#1677E8]"
                  />
                </label>
                <button
                  type="button"
                  onClick={onClearCache}
                  className="min-h-[44px] w-full rounded-xl border border-[#D7DEE8] text-sm font-medium text-[#151B26] dark:border-[#313E50] dark:text-[#ECF1F7]"
                >
                  Очистить кэш ({settings.cacheUsedGb.toFixed(1)} ГБ)
                </button>
              </div>
            </div>
          )}
        </div>

        {/* Нижняя панель навигации Android */}
        <nav
          className="grid h-16 grid-cols-4 border-t border-[#E5E9F0] bg-white px-1 dark:border-[#263140] dark:bg-[#18202B]"
          aria-label="Навигация Android"
        >
          {[
            { id: 'drives' as AppTab, label: 'Диски', icon: Cloud },
            { id: 'files' as AppTab, label: 'Файлы', icon: Folder },
            {
              id: 'transfers' as AppTab,
              label: activeTransfers > 0 ? `Очередь (${activeTransfers})` : 'Передачи',
              icon: ArrowLeftRight,
            },
            { id: 'settings' as AppTab, label: 'Настройки', icon: Settings },
          ].map((item) => {
            const Icon = item.icon;
            const active = tab === item.id && !safMode;
            return (
              <button
                key={item.id}
                type="button"
                onClick={() => {
                  setSafMode(false);
                  setTab(item.id);
                }}
                className={`flex min-h-[44px] flex-col items-center justify-center gap-0.5 text-[10px] font-semibold transition-colors ${
                  active
                    ? 'text-[#1677E8] dark:text-[#3B96FF]'
                    : 'text-[#5A6577] dark:text-[#96A4B7]'
                }`}
              >
                <Icon className="h-5 w-5" />
                <span className="truncate">{item.label}</span>
              </button>
            );
          })}
        </nav>
      </div>

      {/* Правая панель пояснения и переключения режима Android */}
      <div className="space-y-4">
        <div className="rounded-2xl border border-[#E5E9F0] bg-white p-6 dark:border-[#263140] dark:bg-[#18202B]">
          <div className="flex items-center gap-2 text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
            <Smartphone className="h-4 w-4 text-[#1677E8] dark:text-[#3B96FF]" />
            <span>Мобильная версия (Android)</span>
          </div>
          <p className="mt-2 text-sm leading-relaxed text-[#5A6577] dark:text-[#96A4B7]">
            Это то же самое состояние, что и на ПК: если переименовать папку, добавить новый диск или удалить файл в режиме Windows — изменения сразу видны здесь.
          </p>

          <div className="mt-5 flex flex-wrap gap-2">
            <button
              type="button"
              onClick={() => setSafMode(false)}
              className={`whitespace-nowrap shrink-0 rounded-xl px-4 py-2 text-sm font-medium transition-colors ${
                !safMode
                  ? 'bg-[#1677E8] text-white dark:bg-[#3B96FF] dark:text-[#081320]'
                  : 'border border-[#D7DEE8] text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]'
              }`}
            >
              Внутри приложения
            </button>
            <button
              type="button"
              onClick={() => setSafMode(true)}
              className={`whitespace-nowrap shrink-0 rounded-xl px-4 py-2 text-sm font-medium transition-colors ${
                safMode
                  ? 'bg-[#1677E8] text-white dark:bg-[#3B96FF] dark:text-[#081320]'
                  : 'border border-[#D7DEE8] text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]'
              }`}
            >
              Как видно в Android «Файлы»
            </button>
          </div>
        </div>

        <div className="rounded-2xl border border-[#E5E9F0] bg-white p-6 dark:border-[#263140] dark:bg-[#18202B]">
          <h3 className="text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
            Что можно проверить прямо в телефоне
          </h3>
          <ul className="mt-3 space-y-2 text-sm text-[#5A6577] dark:text-[#96A4B7]">
            <li>Нажать «+» и подключить ещё один аккаунт с произвольным именем папки.</li>
            <li>Перейти в «Файлы» и воспользоваться глобальным поиском сразу по всем облакам.</li>
            <li>Нажать «Войти» на СберДиске, чтобы увидеть восстановление одного аккаунта без остановки остальных.</li>
            <li>Открыть «Передачи», поставить загрузку на паузу или разобрать недогруженные файлы после сбоя.</li>
          </ul>
        </div>
      </div>
    </div>
  );
}
