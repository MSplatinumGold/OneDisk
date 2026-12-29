import { useState } from 'react';
import {
  AlertCircle,
  CheckCircle2,
  Eye,
  EyeOff,
  FolderOpen,
  HardDrive,
  Lock,
  Plus,
  RefreshCw,
  Settings2,
} from 'lucide-react';
import { SERVICES } from '../data/seed';
import type { CloudAccount, HierarchyMode, VirtualDrive } from '../types/app';
import { formatGb } from '../utils/format';
import { ServiceGlyph } from './ServiceGlyph';

interface DrivesViewProps {
  drives: VirtualDrive[];
  accounts: CloudAccount[];
  hierarchy: HierarchyMode;
  activeDriveId: string;
  onSelectDrive: (id: string) => void;
  onAddDrive: () => void;
  onChangeHierarchy: (mode: HierarchyMode) => void;
  onAddAccount: () => void;
  onEditAccount: (acct: CloudAccount) => void;
  onReconnect: (id: string) => void;
  onToggleHidden: (id: string) => void;
  onToggleReadOnly: (id: string) => void;
  onToggleEnabled: (id: string) => void;
  onOpenInFiles: (accountId: string, driveId: string) => void;
}

export function DrivesView({
  drives,
  accounts,
  hierarchy,
  activeDriveId,
  onSelectDrive,
  onAddDrive,
  onChangeHierarchy,
  onAddAccount,
  onEditAccount,
  onReconnect,
  onToggleHidden,
  onToggleReadOnly,
  onToggleEnabled,
  onOpenInFiles,
}: DrivesViewProps) {
  const [filterDrive, setFilterDrive] = useState<'all' | string>('all');
  const [filterRegion, setFilterRegion] = useState<'all' | 'ru' | 'global'>('all');

  const filtered = accounts.filter((a) => {
    const driveOk = filterDrive === 'all' ? true : a.driveId === filterDrive;
    const region = SERVICES[a.service].region;
    const regionOk =
      filterRegion === 'all'
        ? true
        : filterRegion === 'ru'
          ? region === 'ru'
          : region !== 'ru';
    return driveOk && regionOk;
  });
  const totalUsed = accounts.reduce((s, a) => s + a.usedGb, 0);
  const totalCap = accounts.reduce((s, a) => s + a.totalGb, 0);
  const totalPct = totalCap > 0 ? Math.min(100, Math.round((totalUsed / totalCap) * 100)) : 0;

  const grouped: Record<string, CloudAccount[]> = {};
  for (const a of filtered) {
    const key = hierarchy === 'nested' ? a.group || 'Общее' : 'Все подключённые папки';
    grouped[key] = grouped[key] || [];
    grouped[key].push(a);
  }

  return (
    <div className="space-y-6">
      {/* Суммарная сводка */}
      <div className="flex flex-col gap-5 rounded-2xl border border-[#E5E9F0] bg-white p-5 sm:flex-row sm:items-center sm:justify-between dark:border-[#263140] dark:bg-[#18202B]">
        <div className="min-w-0 flex-1 space-y-2.5">
          <div className="flex flex-wrap items-baseline gap-x-3 gap-y-1">
            <h1 className="text-xl font-bold tracking-tight text-[#151B26] dark:text-[#ECF1F7]">
              Общее пространство: {formatGb(totalCap - totalUsed)} свободно
            </h1>
            <span className="text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
              Занято {formatGb(totalUsed)} из {formatGb(totalCap)} · {accounts.length} аккаунтов · {drives.length} диска
            </span>
          </div>
          <div className="h-2 w-full max-w-xl overflow-hidden rounded-full bg-[#EAEFF5] dark:bg-[#242F3E]">
            <div
              className="h-full rounded-full bg-[#1677E8] transition-all duration-300 dark:bg-[#3B96FF]"
              style={{ width: `${totalPct}%` }}
            />
          </div>
        </div>
        <div className="flex shrink-0 flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={onAddDrive}
            className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-xl border border-[#D7DEE8] px-3.5 py-2 text-sm font-medium text-[#151B26] transition-colors hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
          >
            <HardDrive className="h-4 w-4" />
            <span>Новый диск</span>
          </button>
          <button
            type="button"
            onClick={onAddAccount}
            className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-xl bg-[#1677E8] px-4 py-2 text-sm font-semibold text-white transition-colors hover:bg-[#1266CA] dark:bg-[#3B96FF] dark:text-[#081320] dark:hover:bg-[#5BA7FF]"
          >
            <Plus className="h-4 w-4" />
            <span>Добавить диск</span>
          </button>
        </div>
      </div>

      {/* Панель фильтров и иерархии */}
      <div className="flex flex-wrap items-center justify-between gap-3">
        <div className="flex flex-wrap items-center gap-1 rounded-xl bg-[#EAEFF5] p-1 dark:bg-[#151C26]">
          <button
            type="button"
            onClick={() => setFilterDrive('all')}
            className={`whitespace-nowrap shrink-0 rounded-lg px-3 py-1.5 text-xs font-medium transition-colors ${
              filterDrive === 'all'
                ? 'bg-white text-[#151B26] shadow-xs dark:bg-[#242F3E] dark:text-[#ECF1F7]'
                : 'text-[#5A6577] hover:text-[#151B26] dark:text-[#96A4B7] dark:hover:text-[#ECF1F7]'
            }`}
          >
            Все диски
          </button>
          {drives.map((d) => (
            <button
              key={d.id}
              type="button"
              onClick={() => {
                setFilterDrive(d.id);
                onSelectDrive(d.id);
              }}
              className={`whitespace-nowrap shrink-0 rounded-lg px-3 py-1.5 text-xs font-medium transition-colors ${
                filterDrive === d.id
                  ? 'bg-white text-[#151B26] shadow-xs dark:bg-[#242F3E] dark:text-[#ECF1F7]'
                  : 'text-[#5A6577] hover:text-[#151B26] dark:text-[#96A4B7] dark:hover:text-[#ECF1F7]'
              }`}
            >
              {d.letter}\ {d.label}
            </button>
          ))}
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <div className="flex items-center gap-1 rounded-xl bg-[#EAEFF5] p-1 dark:bg-[#151C26]">
            {[
              { id: 'all' as const, label: 'Все' },
              { id: 'ru' as const, label: 'Российские' },
              { id: 'global' as const, label: 'Зарубежные' },
            ].map((r) => (
              <button
                key={r.id}
                type="button"
                onClick={() => setFilterRegion(r.id)}
                className={`whitespace-nowrap shrink-0 rounded-lg px-3 py-1.5 text-xs font-medium transition-colors ${
                  filterRegion === r.id
                    ? 'bg-white text-[#151B26] shadow-xs dark:bg-[#242F3E] dark:text-[#ECF1F7]'
                    : 'text-[#5A6577] hover:text-[#151B26] dark:text-[#96A4B7] dark:hover:text-[#ECF1F7]'
                }`}
              >
                {r.label}
              </button>
            ))}
          </div>

          <div className="flex items-center gap-1 rounded-xl bg-[#EAEFF5] p-1 dark:bg-[#151C26]">
            <button
              type="button"
              onClick={() => onChangeHierarchy('nested')}
              className={`whitespace-nowrap shrink-0 rounded-lg px-3 py-1.5 text-xs font-medium transition-colors ${
                hierarchy === 'nested'
                  ? 'bg-white text-[#151B26] shadow-xs dark:bg-[#242F3E] dark:text-[#ECF1F7]'
                  : 'text-[#5A6577] hover:text-[#151B26] dark:text-[#96A4B7] dark:hover:text-[#ECF1F7]'
              }`}
            >
              С группами
            </button>
            <button
              type="button"
              onClick={() => onChangeHierarchy('flat')}
              className={`whitespace-nowrap shrink-0 rounded-lg px-3 py-1.5 text-xs font-medium transition-colors ${
                hierarchy === 'flat'
                  ? 'bg-white text-[#151B26] shadow-xs dark:bg-[#242F3E] dark:text-[#ECF1F7]'
                  : 'text-[#5A6577] hover:text-[#151B26] dark:text-[#96A4B7] dark:hover:text-[#ECF1F7]'
              }`}
            >
              Плоский список
            </button>
          </div>
        </div>
      </div>

      {/* Секции папок */}
      <div className="space-y-6">
        {filtered.length === 0 && (
          <div className="rounded-2xl border border-[#E5E9F0] bg-white px-6 py-10 text-center dark:border-[#263140] dark:bg-[#18202B]">
            <p className="text-sm font-medium text-[#151B26] dark:text-[#ECF1F7]">
              Ничего не найдено по выбранным фильтрам
            </p>
            <p className="mt-1 text-xs text-[#5A6577] dark:text-[#96A4B7]">
              Попробуйте сбросить фильтр диска или региона.
            </p>
            <button
              type="button"
              onClick={() => {
                setFilterDrive('all');
                setFilterRegion('all');
              }}
              className="mt-4 rounded-xl border border-[#D7DEE8] px-4 py-2 text-xs font-medium text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
            >
              Сбросить фильтры
            </button>
          </div>
        )}
        {Object.entries(grouped).map(([groupName, list]) => (
          <section key={groupName} className="space-y-2">
            <div className="flex items-center justify-between px-1">
              <h2 className="text-xs font-semibold text-[#5A6577] dark:text-[#96A4B7]">
                {groupName} · {list.length}
              </h2>
              {hierarchy === 'nested' && activeDriveId && (
                <span className="font-mono text-[11px] text-[#7D899B] dark:text-[#748296]">
                  \{groupName}\
                </span>
              )}
            </div>

            <div className="divide-y divide-[#ECEFF4] overflow-hidden rounded-2xl border border-[#E5E9F0] bg-white dark:divide-[#232D3B] dark:border-[#263140] dark:bg-[#18202B]">
              {list.map((acct) => {
                const srv = SERVICES[acct.service];
                const drv = drives.find((d) => d.id === acct.driveId);
                const pct = Math.min(100, Math.round((acct.usedGb / Math.max(1, acct.totalGb)) * 100));
                const stateText =
                  !acct.enabled
                    ? 'Выключен'
                    : acct.state === 'expired'
                      ? 'Нужен вход'
                      : acct.state === 'offline'
                        ? 'Нет сети'
                        : 'Подключён';

                return (
                  <div
                    key={acct.id}
                    className={`flex flex-col gap-3 px-4 py-3.5 transition-colors hover:bg-[#FAFBFD] md:flex-row md:items-center md:justify-between dark:hover:bg-[#1C2633] ${
                      !acct.enabled ? 'opacity-65' : ''
                    }`}
                  >
                    <div className="flex min-w-0 flex-1 items-center gap-3.5">
                      <ServiceGlyph service={acct.service} />
                      <div className="min-w-0 flex-1">
                        <div className="flex flex-wrap items-center gap-x-2 gap-y-0.5">
                          <button
                            type="button"
                            onClick={() => onOpenInFiles(acct.id, acct.driveId)}
                            className="truncate text-left text-sm font-semibold text-[#151B26] hover:text-[#1677E8] dark:text-[#ECF1F7] dark:hover:text-[#3B96FF]"
                          >
                            {acct.folderName}
                          </button>
                          <span className="text-xs text-[#5A6577] dark:text-[#96A4B7]">
                            {drv ? `${drv.letter}\\` : ''}
                            {hierarchy === 'nested' ? `${acct.group}\\` : ''}
                            {acct.folderName}
                          </span>
                        </div>
                        <div className="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-0.5 text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                          <span>{srv.name}</span>
                          <span aria-hidden="true">·</span>
                          <span>{srv.region === 'ru' ? 'РФ' : srv.region === 'custom' ? 'Свой' : 'Зарубежный'}</span>
                          <span aria-hidden="true">·</span>
                          <span>{acct.email}</span>
                          <span aria-hidden="true">·</span>
                          <span>
                            {formatGb(acct.usedGb)} из {formatGb(acct.totalGb)}
                          </span>
                          {acct.readOnly && (
                            <>
                              <span aria-hidden="true">·</span>
                              <span className="text-[#D97706]">Только чтение</span>
                            </>
                          )}
                          {acct.hidden && (
                            <>
                              <span aria-hidden="true">·</span>
                              <span>Скрыта</span>
                            </>
                          )}
                          {acct.unionPool && (
                            <>
                              <span aria-hidden="true">·</span>
                              <span className="text-[#1677E8] dark:text-[#3B96FF]">Union (бета)</span>
                            </>
                          )}
                          {acct.proxy.enabled && (
                            <>
                              <span aria-hidden="true">·</span>
                              <span>Прокси</span>
                            </>
                          )}
                        </div>
                        {acct.state === 'expired' && acct.errorText && (
                          <p className="mt-1 text-xs text-[#DC2626]">{acct.errorText}</p>
                        )}
                      </div>
                    </div>

                    <div className="flex flex-wrap items-center gap-3 md:justify-end">
                      <div className="hidden w-28 sm:block">
                        <div className="h-1.5 w-full overflow-hidden rounded-full bg-[#EAEFF5] dark:bg-[#242F3E]">
                          <div
                            className={`h-full rounded-full ${
                              acct.state === 'expired'
                                ? 'bg-[#D97706]'
                                : pct > 85
                                  ? 'bg-[#DC2626]'
                                  : 'bg-[#1677E8] dark:bg-[#3B96FF]'
                            }`}
                            style={{ width: `${pct}%` }}
                          />
                        </div>
                        <div className="mt-1 flex items-center gap-1 text-[11px] font-medium">
                          {acct.state === 'expired' ? (
                            <AlertCircle className="h-3 w-3 text-[#D97706]" />
                          ) : (
                            <CheckCircle2 className="h-3 w-3 text-[#16A34A]" />
                          )}
                          <span
                            className={
                              acct.state === 'expired'
                                ? 'text-[#D97706]'
                                : !acct.enabled
                                  ? 'text-[#5A6577] dark:text-[#96A4B7]'
                                  : 'text-[#16A34A]'
                            }
                          >
                            {stateText}
                          </span>
                        </div>
                      </div>

                      <div className="flex items-center gap-1">
                        {acct.state === 'expired' ? (
                          <button
                            type="button"
                            onClick={() => onReconnect(acct.id)}
                            className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-lg bg-[#D97706] px-3 py-1.5 text-xs font-semibold text-white transition-colors hover:bg-[#B45309]"
                          >
                            <RefreshCw className="h-3.5 w-3.5" />
                            <span>Переподключить</span>
                          </button>
                        ) : (
                          <button
                            type="button"
                            onClick={() => onOpenInFiles(acct.id, acct.driveId)}
                            className="inline-flex items-center gap-1 whitespace-nowrap shrink-0 rounded-lg border border-[#D7DEE8] px-2.5 py-1.5 text-xs font-medium text-[#151B26] transition-colors hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
                            title="Открыть папку"
                          >
                            <FolderOpen className="h-3.5 w-3.5" />
                            <span>Открыть</span>
                          </button>
                        )}

                        <button
                          type="button"
                          onClick={() => onToggleReadOnly(acct.id)}
                          title={acct.readOnly ? 'Разрешить запись' : 'Перевести в только чтение'}
                          aria-label={acct.readOnly ? 'Разрешить запись' : 'Только чтение'}
                          className={`inline-flex h-8 w-8 items-center justify-center rounded-lg transition-colors ${
                            acct.readOnly
                              ? 'bg-[#D97706]/15 text-[#D97706]'
                              : 'text-[#5A6577] hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#222C3A]'
                          }`}
                        >
                          <Lock className="h-3.5 w-3.5" />
                        </button>

                        <button
                          type="button"
                          onClick={() => onToggleHidden(acct.id)}
                          title={acct.hidden ? 'Показать в Проводнике' : 'Скрыть в Проводнике'}
                          aria-label={acct.hidden ? 'Показать папку' : 'Скрыть папку'}
                          className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[#5A6577] transition-colors hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#222C3A]"
                        >
                          {acct.hidden ? <EyeOff className="h-3.5 w-3.5" /> : <Eye className="h-3.5 w-3.5" />}
                        </button>

                        <button
                          type="button"
                          onClick={() => onEditAccount(acct)}
                          title="Настроить или переименовать папку"
                          aria-label="Настроить папку"
                          className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[#5A6577] transition-colors hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#222C3A]"
                        >
                          <Settings2 className="h-3.5 w-3.5" />
                        </button>

                        <button
                          type="button"
                          role="switch"
                          aria-checked={acct.enabled}
                          aria-label={acct.enabled ? 'Отключить диск' : 'Включить диск'}
                          onClick={() => onToggleEnabled(acct.id)}
                          className={`relative ml-1 inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors ${
                            acct.enabled ? 'bg-[#1677E8] dark:bg-[#3B96FF]' : 'bg-[#CBD5E1] dark:bg-[#334155]'
                          }`}
                        >
                          <span
                            className={`inline-block h-3.5 w-3.5 rounded-full bg-white transition-transform ${
                              acct.enabled ? 'translate-x-4.5' : 'translate-x-1'
                            }`}
                          />
                        </button>
                      </div>
                    </div>
                  </div>
                );
              })}
            </div>
          </section>
        ))}
      </div>
    </div>
  );
}
