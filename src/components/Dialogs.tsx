import { useState } from 'react';
import { AlertTriangle, FolderOutput, RotateCcw, Shield, Trash2, X } from 'lucide-react';
import type {
  CloudAccount,
  CloudFile,
  ConflictPolicy,
  DeletePolicy,
  RecoveryTask,
  VirtualDrive,
} from '../types/app';
import { CONFLICT_LABELS, DELETE_LABELS, formatSizeMb } from '../utils/format';

interface EditAccountModalProps {
  account: CloudAccount | null;
  drives: VirtualDrive[];
  onClose: () => void;
  onSave: (updated: CloudAccount) => void;
  onRemove: (id: string) => void;
}

export function EditAccountModal({
  account,
  drives,
  onClose,
  onSave,
  onRemove,
}: EditAccountModalProps) {
  const [draft, setDraft] = useState<CloudAccount | null>(account);

  if (!account) return null;
  const current = draft && draft.id === account.id ? draft : account;

  const patch = (partial: Partial<CloudAccount>) => {
    setDraft({ ...current, ...partial });
  };

  const handleClose = () => {
    setDraft(null);
    onClose();
  };

  const trimmedName = current.folderName.trim();
  const invalidName =
    trimmedName.length === 0 || /[\\/:*?"<>|]/.test(trimmedName);

  const handleSave = () => {
    if (invalidName) return;
    onSave({ ...current, folderName: trimmedName, group: current.group.trim() });
    handleClose();
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4 backdrop-blur-[2px]" role="dialog" aria-modal="true">
      <div className="max-h-[90vh] w-full max-w-lg overflow-y-auto rounded-2xl border border-[#E5E9F0] bg-white shadow-2xl dark:border-[#263140] dark:bg-[#18202B]">
        <div className="flex items-center justify-between border-b border-[#E5E9F0] px-5 py-4 dark:border-[#263140]">
          <h2 className="text-base font-semibold text-[#151B26] dark:text-[#ECF1F7]">
            Настройки папки-диска
          </h2>
          <button
            type="button"
            onClick={handleClose}
            className="inline-flex h-8 w-8 items-center justify-center rounded-lg text-[#5A6577] hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#222C3A]"
            aria-label="Закрыть"
          >
            <X className="h-4 w-4" />
          </button>
        </div>

        <div className="space-y-4 p-5">
          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <label className="block">
              <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
                Название папки (можно кириллицей)
              </span>
              <input
                type="text"
                value={current.folderName}
                onChange={(e) => patch({ folderName: e.target.value })}
                className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm text-[#151B26] focus:border-[#1677E8] focus:outline-none dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
              />
              {invalidName && (
                <span className="mt-1 block text-[11px] text-[#DC2626]">
                  Укажите имя без символов \ / : * ? &quot; &lt; &gt; |
                </span>
              )}
            </label>
            <label className="block">
              <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
                Группа (папка верхнего уровня)
              </span>
              <input
                type="text"
                value={current.group}
                onChange={(e) => patch({ group: e.target.value })}
                className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm text-[#151B26] focus:border-[#1677E8] focus:outline-none dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
              />
            </label>
          </div>

          <label className="block">
            <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
              Виртуальный диск
            </span>
            <select
              value={current.driveId}
              onChange={(e) => patch({ driveId: e.target.value })}
              className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm text-[#151B26] focus:border-[#1677E8] focus:outline-none dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
            >
              {drives.map((d) => (
                <option key={d.id} value={d.id}>
                  {d.letter}\ {d.label}
                </option>
              ))}
            </select>
          </label>

          <div className="grid grid-cols-1 gap-3 sm:grid-cols-2">
            <label className="block">
              <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
                При конфликте версий
              </span>
              <select
                value={current.conflictPolicy}
                onChange={(e) => patch({ conflictPolicy: e.target.value as ConflictPolicy })}
                className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm text-[#151B26] focus:border-[#1677E8] focus:outline-none dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
              >
                {Object.entries(CONFLICT_LABELS).map(([k, label]) => (
                  <option key={k} value={k}>
                    {label}
                  </option>
                ))}
              </select>
            </label>

            <label className="block">
              <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
                При удалении файлов
              </span>
              <select
                value={current.deletePolicy}
                onChange={(e) => patch({ deletePolicy: e.target.value as DeletePolicy })}
                className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm text-[#151B26] focus:border-[#1677E8] focus:outline-none dark:border-[#313E50] dark:bg-[#0F141B] dark:text-[#ECF1F7]"
              >
                {Object.entries(DELETE_LABELS).map(([k, label]) => (
                  <option key={k} value={k}>
                    {label}
                  </option>
                ))}
              </select>
            </label>
          </div>

          <div className="space-y-2.5 border-t border-[#E5E9F0] pt-4 dark:border-[#263140]">
            {[
              { key: 'readOnly' as const, label: 'Только чтение (защита от случайного удаления)' },
              { key: 'hidden' as const, label: 'Скрыть папку в Проводнике (не отключая аккаунт)' },
              { key: 'encryptE2EE' as const, label: 'Шифровать файлы на устройстве (E2EE, по желанию)' },
              { key: 'unionPool' as const, label: 'Включить в общее объединение Union (бета)' },
            ].map((item) => (
              <label key={item.key} className="flex cursor-pointer items-center justify-between gap-3 text-sm text-[#151B26] dark:text-[#ECF1F7]">
                <span>{item.label}</span>
                <input
                  type="checkbox"
                  checked={current[item.key]}
                  onChange={(e) => patch({ [item.key]: e.target.checked })}
                  className="h-4 w-4 shrink-0 accent-[#1677E8]"
                />
              </label>
            ))}
          </div>

          <div className="space-y-2 border-t border-[#E5E9F0] pt-4 dark:border-[#263140]">
            <label className="flex cursor-pointer items-center justify-between gap-3 text-sm text-[#151B26] dark:text-[#ECF1F7]">
              <span className="inline-flex items-center gap-2">
                <Shield className="h-4 w-4 text-[#5A6577] dark:text-[#96A4B7]" />
                Отдельный прокси для этого аккаунта
              </span>
              <input
                type="checkbox"
                checked={current.proxy.enabled}
                onChange={(e) => patch({ proxy: { ...current.proxy, enabled: e.target.checked } })}
                className="h-4 w-4 accent-[#1677E8]"
              />
            </label>
            {current.proxy.enabled && (
              <div className="grid grid-cols-3 gap-2">
                <select
                  value={current.proxy.protocol}
                  onChange={(e) =>
                    patch({
                      proxy: { ...current.proxy, protocol: e.target.value as 'http' | 'socks5' },
                    })
                  }
                  className="rounded-xl border border-[#D7DEE8] bg-white px-2.5 py-1.5 text-sm dark:border-[#313E50] dark:bg-[#0F141B]"
                >
                  <option value="socks5">SOCKS5</option>
                  <option value="http">HTTP</option>
                </select>
                <input
                  type="text"
                  value={current.proxy.address}
                  onChange={(e) => patch({ proxy: { ...current.proxy, address: e.target.value } })}
                  placeholder="127.0.0.1:1080"
                  className="col-span-2 rounded-xl border border-[#D7DEE8] bg-white px-3 py-1.5 text-sm font-mono dark:border-[#313E50] dark:bg-[#0F141B]"
                />
              </div>
            )}
          </div>

          <div className="flex items-center justify-between border-t border-[#E5E9F0] pt-4 dark:border-[#263140]">
            <button
              type="button"
              onClick={() => {
                onRemove(current.id);
                handleClose();
              }}
              className="whitespace-nowrap shrink-0 rounded-xl px-3 py-2 text-sm font-medium text-[#DC2626] transition-colors hover:bg-[#DC2626]/10"
            >
              Отключить
            </button>
            <div className="flex items-center gap-2">
              <button
                type="button"
                onClick={handleClose}
                className="whitespace-nowrap shrink-0 rounded-xl px-4 py-2 text-sm font-medium text-[#5A6577] hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#222C3A]"
              >
                Отмена
              </button>
              <button
                type="button"
                disabled={invalidName}
                onClick={handleSave}
                className="whitespace-nowrap shrink-0 rounded-xl bg-[#1677E8] px-4 py-2 text-sm font-semibold text-white hover:bg-[#1266CA] disabled:opacity-50 dark:bg-[#3B96FF] dark:text-[#081320]"
              >
                Сохранить
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
}

interface ConflictModalProps {
  file: CloudFile | null;
  folderName: string;
  onClose: () => void;
  onResolve: (choice: ConflictPolicy, remember: boolean) => void;
}

export function ConflictModal({ file, folderName, onClose, onResolve }: ConflictModalProps) {
  const [remember, setRemember] = useState(false);
  if (!file) return null;

  const pick = (choice: ConflictPolicy) => {
    const keepRule = remember;
    setRemember(false);
    onResolve(choice, keepRule);
  };

  const handleClose = () => {
    setRemember(false);
    onClose();
  };

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4 backdrop-blur-[2px]" role="dialog" aria-modal="true">
      <div className="w-full max-w-md rounded-2xl border border-[#E5E9F0] bg-white p-5 shadow-2xl dark:border-[#263140] dark:bg-[#18202B]">
        <div className="flex items-start gap-3">
          <AlertTriangle className="mt-0.5 h-5 w-5 shrink-0 text-[#D97706]" />
          <div>
            <h3 className="text-base font-semibold text-[#151B26] dark:text-[#ECF1F7]">
              Конфликт версий файла
            </h3>
            <p className="mt-1 text-sm text-[#5A6577] dark:text-[#96A4B7]">
              Файл <span className="font-medium text-[#151B26] dark:text-[#ECF1F7]">«{file.name}»</span> в папке «{folderName}» изменился и на вашем устройстве, и в облаке.
            </p>
          </div>
        </div>

        <div className="mt-4 space-y-2">
          <button
            type="button"
            onClick={() => pick('rename_copy')}
            className="w-full rounded-xl bg-[#1677E8] px-4 py-2.5 text-left text-sm font-semibold text-white transition-colors hover:bg-[#1266CA] dark:bg-[#3B96FF] dark:text-[#081320]"
          >
            Сохранить обе версии (копия с датой)
          </button>
          <button
            type="button"
            onClick={() => pick('keep_local')}
            className="w-full rounded-xl border border-[#D7DEE8] px-4 py-2.5 text-left text-sm font-medium text-[#151B26] transition-colors hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
          >
            Оставить версию с этого устройства
          </button>
          <button
            type="button"
            onClick={() => pick('keep_remote')}
            className="w-full rounded-xl border border-[#D7DEE8] px-4 py-2.5 text-left text-sm font-medium text-[#151B26] transition-colors hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
          >
            Заменить версией из облака
          </button>
        </div>

        <label className="mt-4 flex cursor-pointer items-center gap-2 text-xs text-[#5A6577] dark:text-[#96A4B7]">
          <input
            type="checkbox"
            checked={remember}
            onChange={(e) => setRemember(e.target.checked)}
            className="h-4 w-4 accent-[#1677E8]"
          />
          <span>Запомнить это правило для папки «{folderName}»</span>
        </label>

        <div className="mt-3 flex justify-end">
          <button
            type="button"
            onClick={handleClose}
            className="rounded-lg px-3 py-1.5 text-xs font-medium text-[#5A6577] hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#222C3A]"
          >
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}

interface DeleteModalProps {
  file: CloudFile | null;
  onClose: () => void;
  onConfirm: (moveToTrash: boolean) => void;
}

export function DeleteModal({ file, onClose, onConfirm }: DeleteModalProps) {
  if (!file) return null;
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4 backdrop-blur-[2px]" role="dialog" aria-modal="true">
      <div className="w-full max-w-sm rounded-2xl border border-[#E5E9F0] bg-white p-5 shadow-2xl dark:border-[#263140] dark:bg-[#18202B]">
        <div className="flex items-start gap-3">
          <Trash2 className="mt-0.5 h-5 w-5 shrink-0 text-[#DC2626]" />
          <div>
            <h3 className="text-base font-semibold text-[#151B26] dark:text-[#ECF1F7]">
              Удалить файл?
            </h3>
            <p className="mt-1 text-sm text-[#5A6577] dark:text-[#96A4B7]">
              «{file.name}» ({formatSizeMb(file.sizeMb)})
            </p>
          </div>
        </div>
        <div className="mt-5 flex flex-col gap-2">
          <button
            type="button"
            onClick={() => onConfirm(true)}
            className="w-full rounded-xl bg-[#1677E8] px-4 py-2.5 text-sm font-semibold text-white hover:bg-[#1266CA] dark:bg-[#3B96FF] dark:text-[#081320]"
          >
            В корзину облака (можно вернуть)
          </button>
          <button
            type="button"
            onClick={() => onConfirm(false)}
            className="w-full rounded-xl border border-[#DC2626]/40 px-4 py-2.5 text-sm font-medium text-[#DC2626] hover:bg-[#DC2626]/10"
          >
            Удалить навсегда
          </button>
          <button
            type="button"
            onClick={onClose}
            className="w-full rounded-xl px-4 py-2 text-sm font-medium text-[#5A6577] hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#222C3A]"
          >
            Отмена
          </button>
        </div>
      </div>
    </div>
  );
}

interface TransferPickerModalProps {
  file: CloudFile | null;
  accounts: CloudAccount[];
  onClose: () => void;
  onConfirm: (targetAccountId: string, mode: 'copy' | 'move') => void;
}

export function TransferPickerModal({
  file,
  accounts,
  onClose,
  onConfirm,
}: TransferPickerModalProps) {
  const candidates = file ? accounts.filter((a) => a.id !== file.accountId && !a.readOnly && a.enabled) : [];
  const [targetId, setTargetId] = useState(candidates[0]?.id ?? '');

  if (!file) return null;
  const effectiveTarget = candidates.some((c) => c.id === targetId) ? targetId : candidates[0]?.id ?? '';

  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4 backdrop-blur-[2px]" role="dialog" aria-modal="true">
      <div className="w-full max-w-md rounded-2xl border border-[#E5E9F0] bg-white p-5 shadow-2xl dark:border-[#263140] dark:bg-[#18202B]">
        <div className="flex items-start gap-3">
          <FolderOutput className="mt-0.5 h-5 w-5 shrink-0 text-[#1677E8] dark:text-[#3B96FF]" />
          <div>
            <h3 className="text-base font-semibold text-[#151B26] dark:text-[#ECF1F7]">
              Перенос между облаками
            </h3>
            <p className="mt-1 text-sm text-[#5A6577] dark:text-[#96A4B7]">
              Файл «{file.name}» пойдёт потоком через локальный кэш с проверкой целостности.
            </p>
          </div>
        </div>

        <label className="mt-4 block">
          <span className="mb-1 block text-xs font-medium text-[#5A6577] dark:text-[#96A4B7]">
            Папка назначения
          </span>
          <select
            value={effectiveTarget}
            onChange={(e) => setTargetId(e.target.value)}
            className="w-full rounded-xl border border-[#D7DEE8] bg-white px-3 py-2 text-sm dark:border-[#313E50] dark:bg-[#0F141B]"
          >
            {candidates.map((a) => (
              <option key={a.id} value={a.id}>
                {a.folderName} ({a.email})
              </option>
            ))}
          </select>
        </label>

        <div className="mt-5 flex items-center justify-end gap-2">
          <button
            type="button"
            onClick={onClose}
            className="rounded-xl px-4 py-2 text-sm font-medium text-[#5A6577] hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#222C3A]"
          >
            Отмена
          </button>
          <button
            type="button"
            disabled={!effectiveTarget}
            onClick={() => onConfirm(effectiveTarget, 'copy')}
            className="rounded-xl border border-[#D7DEE8] px-4 py-2 text-sm font-medium text-[#151B26] hover:bg-[#F4F6F9] disabled:opacity-50 dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
          >
            Копировать
          </button>
          <button
            type="button"
            disabled={!effectiveTarget}
            onClick={() => onConfirm(effectiveTarget, 'move')}
            className="rounded-xl bg-[#1677E8] px-4 py-2 text-sm font-semibold text-white hover:bg-[#1266CA] disabled:opacity-50 dark:bg-[#3B96FF] dark:text-[#081320]"
          >
            Перенести
          </button>
        </div>
      </div>
    </div>
  );
}

interface RecoveryModalProps {
  tasks: RecoveryTask[];
  open: boolean;
  onClose: () => void;
  onResumeAll: () => void;
  onDiscardAll: () => void;
}

export function RecoveryModal({
  tasks,
  open,
  onClose,
  onResumeAll,
  onDiscardAll,
}: RecoveryModalProps) {
  if (!open || tasks.length === 0) return null;
  return (
    <div className="fixed inset-0 z-50 flex items-center justify-center bg-black/45 p-4 backdrop-blur-[2px]" role="dialog" aria-modal="true">
      <div className="w-full max-w-md rounded-2xl border border-[#E5E9F0] bg-white p-5 shadow-2xl dark:border-[#263140] dark:bg-[#18202B]">
        <div className="flex items-start gap-3">
          <RotateCcw className="mt-0.5 h-5 w-5 shrink-0 text-[#1677E8] dark:text-[#3B96FF]" />
          <div>
            <h3 className="text-base font-semibold text-[#151B26] dark:text-[#ECF1F7]">
              Найдены недогруженные файлы
            </h3>
            <p className="mt-1 text-sm text-[#5A6577] dark:text-[#96A4B7]">
              В прошлом сеансе загрузка прервалась. Файлы сохранены в локальном кэше — продолжить отправку?
            </p>
          </div>
        </div>
        <div className="mt-4 divide-y divide-[#E5E9F0] rounded-xl border border-[#E5E9F0] dark:divide-[#263140] dark:border-[#263140]">
          {tasks.map((t) => (
            <div key={t.id} className="px-3.5 py-2.5 text-sm">
              <div className="font-medium text-[#151B26] dark:text-[#ECF1F7]">{t.fileName}</div>
              <div className="mt-0.5 text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                {t.targetFolder} · {formatSizeMb(t.sizeMb)} · сохранено {t.percentSaved}%
              </div>
            </div>
          ))}
        </div>
        <div className="mt-5 flex flex-wrap justify-end gap-2">
          <button
            type="button"
            onClick={onClose}
            className="rounded-xl px-3 py-2 text-sm font-medium text-[#5A6577] hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#222C3A]"
          >
            Позже
          </button>
          <button
            type="button"
            onClick={onDiscardAll}
            className="rounded-xl border border-[#D7DEE8] px-3 py-2 text-sm font-medium text-[#DC2626] hover:bg-[#DC2626]/10 dark:border-[#313E50]"
          >
            Удалить из очереди
          </button>
          <button
            type="button"
            onClick={onResumeAll}
            className="rounded-xl bg-[#1677E8] px-4 py-2 text-sm font-semibold text-white hover:bg-[#1266CA] dark:bg-[#3B96FF] dark:text-[#081320]"
          >
            Возобновить все
          </button>
        </div>
      </div>
    </div>
  );
}
