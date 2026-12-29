import { Download, HardDrive, Trash2, Upload } from 'lucide-react';
import type { AppSettings, ConflictPolicy, DeletePolicy, MountMode } from '../types/app';
import { CONFLICT_LABELS, DELETE_LABELS } from '../utils/format';

interface SettingsViewProps {
  settings: AppSettings;
  onChange: (partial: Partial<AppSettings>) => void;
  onClearCache: () => void;
  onExportConfig: () => void;
  onImportConfig: () => void;
}

export function SettingsView({
  settings,
  onChange,
  onClearCache,
  onExportConfig,
  onImportConfig,
}: SettingsViewProps) {
  return (
    <div className="max-w-3xl space-y-6">
      <section className="rounded-2xl border border-[#E5E9F0] bg-white p-5 dark:border-[#263140] dark:bg-[#18202B]">
        <h2 className="text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
          Подключение диска в Windows
        </h2>
        <div className="mt-4 grid grid-cols-1 gap-3 sm:grid-cols-2">
          {[
            {
              id: 'winfsp' as MountMode,
              title: 'WinFsp (рекомендуется)',
              desc: 'Диск работает в Проводнике как настоящий жёсткий диск — стабильнее всего с Word, Excel и большими файлами.',
            },
            {
              id: 'webdav' as MountMode,
              title: 'Локальный WebDAV',
              desc: 'Запасной режим без установки драйвера. Подходит, если нет прав администратора.',
            },
          ].map((m) => (
            <button
              key={m.id}
              type="button"
              onClick={() => onChange({ mountMode: m.id })}
              className={`rounded-xl border p-3.5 text-left transition-colors ${
                settings.mountMode === m.id
                  ? 'border-[#1677E8] bg-[#F0F6FE] dark:border-[#3B96FF] dark:bg-[#182638]'
                  : 'border-[#E5E9F0] hover:bg-[#FAFBFD] dark:border-[#263140] dark:hover:bg-[#1C2633]'
              }`}
            >
              <div className="text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">{m.title}</div>
              <p className="mt-1 text-xs leading-relaxed text-[#5A6577] dark:text-[#96A4B7]">{m.desc}</p>
            </button>
          ))}
        </div>

        <div className="mt-4 flex flex-col gap-2 border-t border-[#ECEFF4] pt-4 text-xs text-[#5A6577] sm:flex-row sm:items-center sm:justify-between dark:border-[#232D3B] dark:text-[#96A4B7]">
          <span className="inline-flex items-center gap-2 tabular-nums">
            <HardDrive className="h-4 w-4" />
            Потребление памяти в тесте: {settings.ramUsageMb} МБ из лимита 300 МБ
          </span>
          <span>Работа 100% локальная · без телеметрии</span>
        </div>
      </section>

      <section className="space-y-4 rounded-2xl border border-[#E5E9F0] bg-white p-5 dark:border-[#263140] dark:bg-[#18202B]">
        <h2 className="text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
          Локальный кэш и медиа
        </h2>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <label className="block">
            <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
              Папка для кэша
            </span>
            <input
              type="text"
              value={settings.cachePath}
              onChange={(e) => onChange({ cachePath: e.target.value })}
              className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 font-mono text-xs text-[#151B26] dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
            />
          </label>
          <label className="block">
            <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
              Лимит кэша (ГБ)
            </span>
            <input
              type="number"
              min={1}
              max={500}
              value={settings.cacheLimitGb}
              onChange={(e) => onChange({ cacheLimitGb: Math.max(1, Number(e.target.value)) })}
              className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm tabular-nums text-[#151B26] dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
            />
          </label>
        </div>

        <div className="flex flex-wrap items-center justify-between gap-2 text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
          <span>
            Занято кэшем: {settings.cacheUsedGb.toFixed(1)} ГБ из {settings.cacheLimitGb} ГБ (старые файлы очищаются автоматически)
          </span>
          <button
            type="button"
            onClick={onClearCache}
            className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-lg border border-[#D7DEE8] px-3 py-1.5 text-xs font-medium text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
          >
            <Trash2 className="h-3.5 w-3.5" />
            <span>Очистить кэш</span>
          </button>
        </div>

        <div className="space-y-3 border-t border-[#ECEFF4] pt-4 dark:border-[#232D3B]">
          <label className="flex cursor-pointer items-center justify-between gap-4 text-sm">
            <div>
              <div className="font-medium text-[#151B26] dark:text-[#ECF1F7]">Потоковый просмотр видео</div>
              <div className="text-xs text-[#5A6577] dark:text-[#96A4B7]">Фильм играет сразу без полного скачивания</div>
            </div>
            <input
              type="checkbox"
              checked={settings.streamMedia}
              onChange={(e) => onChange({ streamMedia: e.target.checked })}
              className="h-4 w-4 accent-[#1677E8]"
            />
          </label>
          <label className="flex cursor-pointer items-center justify-between gap-4 text-sm">
            <div>
              <div className="font-medium text-[#151B26] dark:text-[#ECF1F7]">Миниатюры фото и видео в Проводнике</div>
              <div className="text-xs text-[#5A6577] dark:text-[#96A4B7]">Можно отключить для экономии трафика</div>
            </div>
            <input
              type="checkbox"
              checked={settings.thumbnails}
              onChange={(e) => onChange({ thumbnails: e.target.checked })}
              className="h-4 w-4 accent-[#1677E8]"
            />
          </label>
        </div>
      </section>

      <section className="space-y-4 rounded-2xl border border-[#E5E9F0] bg-white p-5 dark:border-[#263140] dark:bg-[#18202B]">
        <h2 className="text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
          Поведение и безопасность
        </h2>
        <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
          <label className="block">
            <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
              Конфликты файлов по умолчанию
            </span>
            <select
              value={settings.defaultConflict}
              onChange={(e) => onChange({ defaultConflict: e.target.value as ConflictPolicy })}
              className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm dark:border-[#313E50] dark:bg-[#0F141B]"
            >
              {Object.entries(CONFLICT_LABELS).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
          </label>
          <label className="block">
            <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
              Удаление файлов по умолчанию
            </span>
            <select
              value={settings.defaultDelete}
              onChange={(e) => onChange({ defaultDelete: e.target.value as DeletePolicy })}
              className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm dark:border-[#313E50] dark:bg-[#0F141B]"
            >
              {Object.entries(DELETE_LABELS).map(([k, v]) => (
                <option key={k} value={k}>
                  {v}
                </option>
              ))}
            </select>
          </label>
        </div>

        <div className="space-y-2.5 border-t border-[#ECEFF4] pt-4 dark:border-[#232D3B]">
          <label className="flex cursor-pointer items-center justify-between text-sm text-[#151B26] dark:text-[#ECF1F7]">
            <span>Запускать вместе с Windows</span>
            <input
              type="checkbox"
              checked={settings.autoStart}
              onChange={(e) => onChange({ autoStart: e.target.checked })}
              className="h-4 w-4 accent-[#1677E8]"
            />
          </label>
          <label className="flex cursor-pointer items-center justify-between text-sm text-[#151B26] dark:text-[#ECF1F7]">
            <span>Сворачивать в трей при закрытии окна</span>
            <input
              type="checkbox"
              checked={settings.minimizeToTray}
              onChange={(e) => onChange({ minimizeToTray: e.target.checked })}
              className="h-4 w-4 accent-[#1677E8]"
            />
          </label>
          <label className="flex cursor-pointer items-center justify-between text-sm text-[#151B26] dark:text-[#ECF1F7]">
            <span>Общий прокси HTTP / SOCKS5</span>
            <input
              type="checkbox"
              checked={settings.globalProxy.enabled}
              onChange={(e) =>
                onChange({ globalProxy: { ...settings.globalProxy, enabled: e.target.checked } })
              }
              className="h-4 w-4 accent-[#1677E8]"
            />
          </label>
          {settings.globalProxy.enabled && (
            <div className="grid grid-cols-3 gap-2">
              <select
                value={settings.globalProxy.protocol}
                onChange={(e) =>
                  onChange({
                    globalProxy: {
                      ...settings.globalProxy,
                      protocol: e.target.value as 'http' | 'socks5',
                    },
                  })
                }
                className="rounded-xl border border-[#D7DEE8] bg-white px-2.5 py-1.5 text-sm dark:border-[#313E50] dark:bg-[#0F141B]"
              >
                <option value="socks5">SOCKS5</option>
                <option value="http">HTTP</option>
              </select>
              <input
                type="text"
                value={settings.globalProxy.address}
                onChange={(e) =>
                  onChange({ globalProxy: { ...settings.globalProxy, address: e.target.value } })
                }
                placeholder="127.0.0.1:1080"
                className="col-span-2 rounded-xl border border-[#D7DEE8] bg-white px-3 py-1.5 font-mono text-sm dark:border-[#313E50] dark:bg-[#0F141B]"
              />
            </div>
          )}
        </div>
      </section>

      <section className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-[#E5E9F0] bg-white p-5 dark:border-[#263140] dark:bg-[#18202B]">
        <div>
          <h2 className="text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
            Резервная копия настроек
          </h2>
          <p className="text-xs text-[#5A6577] dark:text-[#96A4B7]">
            Экспорт списка дисков и имён папок без паролей (в нативной версии — с шифрованием AES-256-GCM).
          </p>
        </div>
        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={onExportConfig}
            className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-xl border border-[#D7DEE8] px-3.5 py-2 text-xs font-medium text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
          >
            <Download className="h-3.5 w-3.5" />
            <span>Экспорт</span>
          </button>
          <button
            type="button"
            onClick={onImportConfig}
            className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-xl border border-[#D7DEE8] px-3.5 py-2 text-xs font-medium text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
          >
            <Upload className="h-3.5 w-3.5" />
            <span>Импорт</span>
          </button>
        </div>
      </section>
    </div>
  );
}
