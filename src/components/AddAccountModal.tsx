import { useState } from 'react';
import { ArrowLeft, ExternalLink, KeyRound, Lock, ShieldAlert, X } from 'lucide-react';
import { SERVICE_LIST, SERVICES } from '../data/seed';
import type { CloudAccount, ServiceId, VirtualDrive } from '../types/app';
import { ServiceGlyph } from './ServiceGlyph';

interface AddAccountModalProps {
  open: boolean;
  drives: VirtualDrive[];
  defaultDriveId: string;
  onClose: () => void;
  onAdd: (account: CloudAccount) => void;
}

export function AddAccountModal({
  open,
  drives,
  defaultDriveId,
  onClose,
  onAdd,
}: AddAccountModalProps) {
  const [selectedService, setSelectedService] = useState<ServiceId | null>(null);
  const [regionTab, setRegionTab] = useState<'ru' | 'global' | 'custom'>('ru');
  const [email, setEmail] = useState('');
  const [secret, setSecret] = useState('');
  const [folderName, setFolderName] = useState('');
  const [group, setGroup] = useState('Работа');
  const [driveId, setDriveId] = useState(defaultDriveId);
  const [readOnly, setReadOnly] = useState(false);

  if (!open) return null;

  const meta = selectedService ? SERVICES[selectedService] : null;
  const regionServices = SERVICE_LIST.filter((s) => s.region === regionTab);

  const resetAndClose = () => {
    setSelectedService(null);
    setEmail('');
    setSecret('');
    setFolderName('');
    setReadOnly(false);
    onClose();
  };

  const handleSelect = (id: ServiceId) => {
    setSelectedService(id);
    const serviceName = SERVICES[id].name.split(' ')[0];
    setFolderName(`${serviceName} новый`);
    setDriveId(defaultDriveId);
  };

  const handleSubmit = (e: React.FormEvent) => {
    e.preventDefault();
    if (!selectedService || !folderName.trim()) return;
    const newAccount: CloudAccount = {
      id: `acc-${Date.now()}`,
      service: selectedService,
      email: email.trim() || (selectedService === 'sber' ? '+7 9•• •••-00-00' : 'user@example.ru'),
      folderName: folderName.trim(),
      group: group.trim() || 'Общее',
      driveId,
      usedGb: 4,
      totalGb:
        selectedService === 'mega'
          ? 20
          : selectedService === 'google' || selectedService === 'sber'
            ? 15
            : selectedService === 'pcloud' || selectedService === 'koofr' || selectedService === 'box' || selectedService === 'mts'
              ? 10
              : selectedService === 'mailru'
                ? 8
                : selectedService === 'dropbox'
                  ? 2
                  : selectedService === 'terabox'
                    ? 1024
                    : 100,
      state: 'online',
      readOnly,
      hidden: false,
      enabled: true,
      encryptE2EE: false,
      unionPool: false,
      conflictPolicy: 'ask',
      deletePolicy: 'trash',
      proxy: { enabled: false, protocol: 'socks5', address: '' },
    };
    onAdd(newAccount);
    resetAndClose();
  };

  return (
    <div
      className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4 backdrop-blur-[2px]"
      role="dialog"
      aria-modal="true"
      aria-label="Подключить облачный диск"
    >
      <div className="max-h-[90vh] w-full max-w-xl overflow-y-auto rounded-2xl border border-[#E5E9F0] bg-white shadow-2xl dark:border-[#263140] dark:bg-[#18202B]">
        <div className="flex items-center justify-between border-b border-[#E5E9F0] px-5 py-4 dark:border-[#263140]">
          <div className="flex items-center gap-2">
            {selectedService && (
              <button
                type="button"
                onClick={() => setSelectedService(null)}
                className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[#5A6577] transition-colors hover:bg-[#F4F6F9] hover:text-[#151B26] dark:text-[#96A4B7] dark:hover:bg-[#222C3A] dark:hover:text-[#ECF1F7]"
                aria-label="Назад к списку сервисов"
              >
                <ArrowLeft className="h-4 w-4" />
              </button>
            )}
            <h2 className="text-base font-semibold text-[#151B26] dark:text-[#ECF1F7]">
              {meta ? `Подключение: ${meta.name}` : 'Добавить облачный диск'}
            </h2>
          </div>
          <button
            type="button"
            onClick={resetAndClose}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[#5A6577] transition-colors hover:bg-[#F4F6F9] hover:text-[#151B26] dark:text-[#96A4B7] dark:hover:bg-[#222C3A] dark:hover:text-[#ECF1F7]"
            aria-label="Закрыть окно"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        {!meta ? (
          <div className="p-5">
            <div className="mb-4 flex items-center gap-1 rounded-xl bg-[#EAEFF5] p-1 dark:bg-[#121821]">
              {[
                { id: 'ru' as const, label: 'Российские (4)' },
                { id: 'global' as const, label: 'Зарубежные (8)' },
                { id: 'custom' as const, label: 'Свой сервер (2)' },
              ].map((t) => (
                <button
                  key={t.id}
                  type="button"
                  onClick={() => setRegionTab(t.id)}
                  className={`flex-1 whitespace-nowrap rounded-lg px-3 py-1.5 text-xs font-medium transition-colors ${
                    regionTab === t.id
                      ? 'bg-white text-[#151B26] shadow-xs dark:bg-[#242F3E] dark:text-[#ECF1F7]'
                      : 'text-[#5A6577] hover:text-[#151B26] dark:text-[#96A4B7] dark:hover:text-[#ECF1F7]'
                  }`}
                >
                  {t.label}
                </button>
              ))}
            </div>

            <div className="grid grid-cols-1 gap-2 sm:grid-cols-2">
              {regionServices.map((srv) => (
                <button
                  key={srv.id}
                  type="button"
                  onClick={() => handleSelect(srv.id)}
                  className="flex items-center gap-3 rounded-xl border border-[#E5E9F0] bg-[#FAFBFD] px-3.5 py-3 text-left transition-colors hover:border-[#1677E8]/50 hover:bg-[#F0F6FE] focus-visible:outline-2 focus-visible:outline-[#1677E8] dark:border-[#263140] dark:bg-[#131922] dark:hover:border-[#3B96FF]/50 dark:hover:bg-[#1C2838]"
                >
                  <ServiceGlyph service={srv.id} />
                  <div className="min-w-0">
                    <div className="truncate text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
                      {srv.name}
                    </div>
                    <div className="truncate text-xs text-[#5A6577] dark:text-[#96A4B7]">
                      {srv.freeTier} · {srv.authLabel}
                    </div>
                  </div>
                </button>
              ))}
            </div>
          </div>
        ) : (
          <form onSubmit={handleSubmit} className="space-y-4 p-5">
            <div className="flex items-start gap-3 rounded-xl bg-[#F4F6F9] p-3.5 text-sm text-[#394252] dark:bg-[#121821] dark:text-[#C5D0DF]">
              {meta.authMethod === 'oauth' ? (
                <ExternalLink className="mt-0.5 h-4 w-4 shrink-0 text-[#1677E8] dark:text-[#3B96FF]" />
              ) : meta.authMethod === 'session' ? (
                <ShieldAlert className="mt-0.5 h-4 w-4 shrink-0 text-[#D97706]" />
              ) : (
                <KeyRound className="mt-0.5 h-4 w-4 shrink-0 text-[#1677E8] dark:text-[#3B96FF]" />
              )}
              <div>
                <p className="font-medium text-[#151B26] dark:text-[#ECF1F7]">{meta.authLabel}</p>
                <p className="mt-1 text-xs leading-relaxed text-[#5A6577] dark:text-[#96A4B7]">
                  {meta.authDescription}
                </p>
                {meta.maxFileNote && (
                  <p className="mt-1 text-xs text-[#5A6577] dark:text-[#96A4B7]">
                    Ограничение: {meta.maxFileNote}
                  </p>
                )}
              </div>
            </div>

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <label className="block">
                <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
                  Имя папки на диске
                </span>
                <input
                  type="text"
                  required
                  value={folderName}
                  onChange={(e) => setFolderName(e.target.value)}
                  placeholder="Например: Мои фото"
                  className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm text-[#151B26] focus:border-[#1677E8] focus:outline-none dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
                />
              </label>

              <label className="block">
                <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
                  Группа (для вложенного вида)
                </span>
                <input
                  type="text"
                  value={group}
                  onChange={(e) => setGroup(e.target.value)}
                  placeholder="Работа, Личное, Архив"
                  className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm text-[#151B26] focus:border-[#1677E8] focus:outline-none dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
                />
              </label>
            </div>

            <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
              <label className="block">
                <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
                  {meta.id === 'sber' ? 'Номер телефона Сбер ID' : 'Логин / почта (для подписи)'}
                </span>
                <input
                  type="text"
                  value={email}
                  onChange={(e) => setEmail(e.target.value)}
                  placeholder={meta.id === 'sber' ? '+7 900 123-45-67' : 'account@example.ru'}
                  className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm text-[#151B26] focus:border-[#1677E8] focus:outline-none dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
                />
              </label>

              <label className="block">
                <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
                  Куда подключить
                </span>
                <select
                  value={driveId}
                  onChange={(e) => setDriveId(e.target.value)}
                  className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm text-[#151B26] focus:border-[#1677E8] focus:outline-none dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
                >
                  {drives.map((d) => (
                    <option key={d.id} value={d.id}>
                      {d.letter}\ {d.label}
                    </option>
                  ))}
                </select>
              </label>
            </div>

            {(meta.authMethod === 'app_password' || meta.authMethod === 'credentials') && (
              <label className="block">
                <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
                  {meta.authMethod === 'app_password'
                    ? 'Пароль приложения (сохранится в сейфе ОС)'
                    : 'Пароль или Secret Key (сохранится в сейфе ОС)'}
                </span>
                <input
                  type="password"
                  value={secret}
                  onChange={(e) => setSecret(e.target.value)}
                  placeholder="••••••••••••"
                  className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm text-[#151B26] focus:border-[#1677E8] focus:outline-none dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
                />
              </label>
            )}

            <label className="flex cursor-pointer items-center gap-2.5 text-sm text-[#394252] dark:text-[#C5D0DF]">
              <input
                type="checkbox"
                checked={readOnly}
                onChange={(e) => setReadOnly(e.target.checked)}
                className="h-4 w-4 rounded accent-[#1677E8]"
              />
              <Lock className="h-3.5 w-3.5 text-[#5A6577] dark:text-[#96A4B7]" />
              <span>Открыть в режиме «Только чтение» (защита архива)</span>
            </label>

            <div className="flex items-center justify-end gap-2 border-t border-[#E5E9F0] pt-4 dark:border-[#263140]">
              <button
                type="button"
                onClick={resetAndClose}
                className="whitespace-nowrap shrink-0 rounded-xl px-4 py-2 text-sm font-medium text-[#5A6577] transition-colors hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#222C3A]"
              >
                Отмена
              </button>
              <button
                type="submit"
                className="whitespace-nowrap shrink-0 rounded-xl bg-[#1677E8] px-4 py-2 text-sm font-semibold text-white transition-colors hover:bg-[#1266CA] dark:bg-[#3B96FF] dark:text-[#081320] dark:hover:bg-[#5BA7FF]"
              >
                {meta.authMethod === 'oauth'
                  ? 'Войти через браузер (демо)'
                  : meta.authMethod === 'session'
                    ? 'Открыть окно Сбер ID (демо)'
                    : 'Подключить диск'}
              </button>
            </div>
          </form>
        )}
      </div>
    </div>
  );
}
