import {
  AlertCircle,
  ArrowDown,
  ArrowLeftRight,
  ArrowUp,
  CheckCircle2,
  Moon,
  Pause,
  Play,
  RotateCcw,
  Trash2,
} from 'lucide-react';
import type { RecoveryTask, SpeedSchedule, TransferTask } from '../types/app';
import { formatSizeMb } from '../utils/format';

interface TransfersViewProps {
  transfers: TransferTask[];
  recoveryTasks: RecoveryTask[];
  speedLimitMbps: number;
  speedSchedule: SpeedSchedule;
  onChangeSpeedLimit: (limit: number) => void;
  onChangeSchedule: (next: SpeedSchedule) => void;
  onTogglePause: (id: string) => void;
  onRetry: (id: string) => void;
  onRemove: (id: string) => void;
  onClearCompleted: () => void;
  onOpenRecovery: () => void;
}

export function TransfersView({
  transfers,
  recoveryTasks,
  speedLimitMbps,
  speedSchedule,
  onChangeSpeedLimit,
  onChangeSchedule,
  onTogglePause,
  onRetry,
  onRemove,
  onClearCompleted,
  onOpenRecovery,
}: TransfersViewProps) {
  const activeCount = transfers.filter((t) => t.status === 'active').length;
  const totalSpeed = transfers
    .filter((t) => t.status === 'active')
    .reduce((s, t) => s + t.speedMbps, 0);

  const hour = new Date().getHours();
  const isDayNow =
    speedSchedule.dayStartHour < speedSchedule.nightStartHour
      ? hour >= speedSchedule.dayStartHour && hour < speedSchedule.nightStartHour
      : hour >= speedSchedule.dayStartHour || hour < speedSchedule.nightStartHour;

  return (
    <div className="space-y-5">
      {recoveryTasks.length > 0 && (
        <div className="flex flex-col gap-3 rounded-2xl border border-[#D97706]/35 bg-[#FFFBEB] px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between dark:border-[#D97706]/40 dark:bg-[#2A2112]">
          <div className="min-w-0">
            <div className="text-sm font-semibold text-[#92400E] dark:text-[#FCD34D]">
              После прошлого сбоя осталось {recoveryTasks.length} недогруженных файла
            </div>
            <div className="text-xs text-[#92400E]/85 dark:text-[#FDE68A]/80">
              Программа не запускает отправку без спроса — нажмите, чтобы решить, что с ними делать.
            </div>
          </div>
          <button
            type="button"
            onClick={onOpenRecovery}
            className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-xl bg-[#D97706] px-3.5 py-2 text-xs font-semibold text-white hover:bg-[#B45309]"
          >
            <RotateCcw className="h-3.5 w-3.5" />
            <span>Разобрать очередь</span>
          </button>
        </div>
      )}

      {/* Ночной режим скорости (расписание) */}
      <div className="rounded-2xl border border-[#E5E9F0] bg-white p-4 dark:border-[#263140] dark:bg-[#18202B]">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <div className="flex items-center gap-2.5">
            <Moon className="h-4 w-4 shrink-0 text-[#1677E8] dark:text-[#3B96FF]" />
            <div>
              <div className="text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
                Ночной режим скорости
              </div>
              <div className="text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                {speedSchedule.enabled
                  ? `Сейчас ${isDayNow ? 'дневной' : 'ночной'} лимит: ${
                      (isDayNow ? speedSchedule.dayLimitMbps : speedSchedule.nightLimitMbps) === 0
                        ? 'без ограничения'
                        : `${isDayNow ? speedSchedule.dayLimitMbps : speedSchedule.nightLimitMbps} МБ/с`
                    }`
                  : 'Днём можно ограничивать скорость для игр и звонков, ночью — качать на максимум'}
              </div>
            </div>
          </div>

          <button
            type="button"
            role="switch"
            aria-checked={speedSchedule.enabled}
            aria-label="Включить ночной режим скорости"
            onClick={() => onChangeSchedule({ ...speedSchedule, enabled: !speedSchedule.enabled })}
            className={`relative inline-flex h-5 w-9 shrink-0 items-center rounded-full transition-colors ${
              speedSchedule.enabled ? 'bg-[#1677E8] dark:bg-[#3B96FF]' : 'bg-[#CBD5E1] dark:bg-[#334155]'
            }`}
          >
            <span
              className={`inline-block h-3.5 w-3.5 rounded-full bg-white transition-transform ${
                speedSchedule.enabled ? 'translate-x-4.5' : 'translate-x-1'
              }`}
            />
          </button>
        </div>

        {speedSchedule.enabled && (
          <div className="mt-4 grid grid-cols-2 gap-3 border-t border-[#ECEFF4] pt-3.5 sm:grid-cols-4 dark:border-[#232D3B]">
            <label className="block text-xs text-[#5A6577] dark:text-[#96A4B7]">
              <span className="mb-1 block">День с (час)</span>
              <input
                type="number"
                min={0}
                max={23}
                value={speedSchedule.dayStartHour}
                onChange={(e) =>
                  onChangeSchedule({
                    ...speedSchedule,
                    dayStartHour: Math.max(0, Math.min(23, Number(e.target.value))),
                  })
                }
                className="w-full rounded-lg border border-[#D7DEE8] bg-white px-2.5 py-1.5 text-sm tabular-nums text-[#151B26] dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
              />
            </label>
            <label className="block text-xs text-[#5A6577] dark:text-[#96A4B7]">
              <span className="mb-1 block">Ночь с (час)</span>
              <input
                type="number"
                min={0}
                max={23}
                value={speedSchedule.nightStartHour}
                onChange={(e) =>
                  onChangeSchedule({
                    ...speedSchedule,
                    nightStartHour: Math.max(0, Math.min(23, Number(e.target.value))),
                  })
                }
                className="w-full rounded-lg border border-[#D7DEE8] bg-white px-2.5 py-1.5 text-sm tabular-nums text-[#151B26] dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
              />
            </label>
            <label className="block text-xs text-[#5A6577] dark:text-[#96A4B7]">
              <span className="mb-1 block">Лимит днём (МБ/с)</span>
              <input
                type="number"
                min={0}
                max={500}
                value={speedSchedule.dayLimitMbps}
                onChange={(e) =>
                  onChangeSchedule({
                    ...speedSchedule,
                    dayLimitMbps: Math.max(0, Number(e.target.value)),
                  })
                }
                className="w-full rounded-lg border border-[#D7DEE8] bg-white px-2.5 py-1.5 text-sm tabular-nums text-[#151B26] dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
              />
            </label>
            <label className="block text-xs text-[#5A6577] dark:text-[#96A4B7]">
              <span className="mb-1 block">Ночью (0 = макс.)</span>
              <input
                type="number"
                min={0}
                max={500}
                value={speedSchedule.nightLimitMbps}
                onChange={(e) =>
                  onChangeSchedule({
                    ...speedSchedule,
                    nightLimitMbps: Math.max(0, Number(e.target.value)),
                  })
                }
                className="w-full rounded-lg border border-[#D7DEE8] bg-white px-2.5 py-1.5 text-sm tabular-nums text-[#151B26] dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
              />
            </label>
          </div>
        )}
      </div>

      <div className="flex flex-wrap items-center justify-between gap-3">
        <div>
          <h2 className="text-base font-semibold text-[#151B26] dark:text-[#ECF1F7]">
            Очередь передач
          </h2>
          <p className="text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
            Активных: {activeCount} · Текущая скорость: {totalSpeed.toFixed(1)} МБ/с · Проверка целостности SHA-256
          </p>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <label className="flex items-center gap-2 text-xs text-[#5A6577] dark:text-[#96A4B7]">
            <span>Ручной лимит:</span>
            <select
              value={speedLimitMbps}
              disabled={speedSchedule.enabled}
              onChange={(e) => onChangeSpeedLimit(Number(e.target.value))}
              className="rounded-lg border border-[#D7DEE8] bg-white px-2.5 py-1.5 text-xs font-medium text-[#151B26] disabled:opacity-50 dark:border-[#313E50] dark:bg-[#18202B] dark:text-[#ECF1F7]"
            >
              <option value={0}>Без ограничения</option>
              <option value={5}>5 МБ/с</option>
              <option value={10}>10 МБ/с</option>
              <option value={25}>25 МБ/с</option>
            </select>
          </label>
          <button
            type="button"
            onClick={onClearCompleted}
            className="whitespace-nowrap shrink-0 rounded-lg border border-[#D7DEE8] px-3 py-1.5 text-xs font-medium text-[#5A6577] hover:bg-white dark:border-[#313E50] dark:text-[#96A4B7] dark:hover:bg-[#18202B]"
          >
            Очистить готовые
          </button>
        </div>
      </div>

      <div className="overflow-hidden rounded-2xl border border-[#E5E9F0] bg-white dark:border-[#263140] dark:bg-[#18202B]">
        {transfers.length === 0 ? (
          <div className="p-10 text-center text-sm text-[#5A6577] dark:text-[#96A4B7]">
            Активных передач сейчас нет.
          </div>
        ) : (
          <div className="divide-y divide-[#ECEFF4] dark:divide-[#232D3B]">
            {transfers.map((t) => (
              <div key={t.id} className="flex flex-col gap-3 px-4 py-3.5 sm:flex-row sm:items-center sm:justify-between">
                <div className="flex min-w-0 flex-1 items-start gap-3">
                  <span className="mt-0.5 inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-xl bg-[#F4F6F9] text-[#1677E8] dark:bg-[#121821] dark:text-[#3B96FF]">
                    {t.kind === 'cloud-to-cloud' ? (
                      <ArrowLeftRight className="h-4 w-4" />
                    ) : t.kind === 'upload' ? (
                      <ArrowUp className="h-4 w-4" />
                    ) : (
                      <ArrowDown className="h-4 w-4" />
                    )}
                  </span>
                  <div className="min-w-0 flex-1">
                    <div className="truncate text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
                      {t.fileName}
                    </div>
                    <div className="mt-0.5 text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                      {t.fromLabel} → {t.toLabel} · {formatSizeMb(t.sizeMb)}
                      {t.status === 'active' ? ` · ${t.speedMbps.toFixed(1)} МБ/с` : ''}
                    </div>
                    {t.status === 'error' && t.errorText ? (
                      <div className="mt-1 flex items-center gap-1 text-xs text-[#DC2626]">
                        <AlertCircle className="h-3.5 w-3.5 shrink-0" />
                        <span>{t.errorText}</span>
                      </div>
                    ) : t.status === 'done' ? (
                      <div className="mt-1 flex items-center gap-1 text-xs text-[#16A34A]">
                        <CheckCircle2 className="h-3.5 w-3.5 shrink-0" />
                        <span>Готово · проверено</span>
                      </div>
                    ) : (
                      <div className="mt-2 flex items-center gap-2.5">
                        <div className="h-1.5 flex-1 overflow-hidden rounded-full bg-[#EAEFF5] dark:bg-[#242F3E]">
                          <div
                            className={`h-full rounded-full transition-all duration-300 ${
                              t.status === 'paused' ? 'bg-[#94A3B8]' : 'bg-[#1677E8] dark:bg-[#3B96FF]'
                            }`}
                            style={{ width: `${t.progress}%` }}
                          />
                        </div>
                        <span className="w-10 text-right text-xs font-medium text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                          {Math.round(t.progress)}%
                        </span>
                      </div>
                    )}
                  </div>
                </div>

                <div className="flex shrink-0 items-center gap-1">
                  {(t.status === 'active' || t.status === 'paused') && (
                    <button
                      type="button"
                      onClick={() => onTogglePause(t.id)}
                      className="inline-flex h-8 w-8 items-center justify-center rounded-lg border border-[#D7DEE8] text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
                      aria-label={t.status === 'paused' ? 'Продолжить' : 'Пауза'}
                    >
                      {t.status === 'paused' ? <Play className="h-3.5 w-3.5" /> : <Pause className="h-3.5 w-3.5" />}
                    </button>
                  )}
                  {t.status === 'error' && (
                    <button
                      type="button"
                      onClick={() => onRetry(t.id)}
                      className="inline-flex items-center gap-1 rounded-lg bg-[#1677E8] px-2.5 py-1.5 text-xs font-semibold text-white hover:bg-[#1266CA] dark:bg-[#3B96FF] dark:text-[#081320]"
                    >
                      <RotateCcw className="h-3 w-3" />
                      <span>Повтор</span>
                    </button>
                  )}
                  <button
                    type="button"
                    onClick={() => onRemove(t.id)}
                    className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[#5A6577] hover:bg-[#DC2626]/10 hover:text-[#DC2626] dark:text-[#96A4B7]"
                    aria-label="Удалить задачу"
                  >
                    <Trash2 className="h-3.5 w-3.5" />
                  </button>
                </div>
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
