import { useState } from 'react';
import {
  AlertTriangle,
  Archive,
  ArrowLeft,
  CopyCheck,
  FileSpreadsheet,
  FileText,
  Film,
  Folder,
  FolderOutput,
  FolderPlus,
  Image as ImageIcon,
  Lock,
  Play,
  RefreshCw,
  RotateCcw,
  Search,
  Trash2,
  Upload,
} from 'lucide-react';
import type { CloudAccount, CloudFile, HierarchyMode, VirtualDrive } from '../types/app';
import { formatSizeMb } from '../utils/format';
import { ServiceGlyph } from './ServiceGlyph';

interface FilesViewProps {
  drives: VirtualDrive[];
  accounts: CloudAccount[];
  files: CloudFile[];
  hierarchy: HierarchyMode;
  activeDriveId: string;
  selectedAccountId: string | null;
  onSelectDrive: (id: string) => void;
  onSelectAccount: (id: string | null) => void;
  onCreateFile: (accountId: string) => void;
  onRootWriteBlocked: () => void;
  onRequestTransfer: (file: CloudFile) => void;
  onRequestConflict: (file: CloudFile) => void;
  onRequestDelete: (file: CloudFile) => void;
  onRestoreTrash: (fileId: string) => void;
  onPreviewVideo: (file: CloudFile) => void;
  onRefresh: () => void;
}

function FileIcon({ kind }: { kind: CloudFile['kind'] }) {
  switch (kind) {
    case 'folder':
      return <Folder className="h-4 w-4 text-[#1677E8] dark:text-[#3B96FF]" />;
    case 'image':
      return <ImageIcon className="h-4 w-4 text-[#0D9488]" />;
    case 'video':
      return <Film className="h-4 w-4 text-[#7C3AED]" />;
    case 'archive':
      return <Archive className="h-4 w-4 text-[#D97706]" />;
    case 'sheet':
      return <FileSpreadsheet className="h-4 w-4 text-[#16A34A]" />;
    default:
      return <FileText className="h-4 w-4 text-[#5A6577] dark:text-[#96A4B7]" />;
  }
}

export function FilesView({
  drives,
  accounts,
  files,
  hierarchy,
  activeDriveId,
  selectedAccountId,
  onSelectDrive,
  onSelectAccount,
  onCreateFile,
  onRootWriteBlocked,
  onRequestTransfer,
  onRequestConflict,
  onRequestDelete,
  onRestoreTrash,
  onPreviewVideo,
  onRefresh,
}: FilesViewProps) {
  const [search, setSearch] = useState('');
  const [showTrash, setShowTrash] = useState(false);
  const [showDuplicates, setShowDuplicates] = useState(false);

  const drive = drives.find((d) => d.id === activeDriveId) ?? drives[0];
  const driveAccounts = accounts.filter((a) => a.driveId === drive?.id && a.enabled && !a.hidden);
  const currentAccount = selectedAccountId ? accounts.find((a) => a.id === selectedAccountId) ?? null : null;

  const query = search.trim().toLowerCase();
  const globalMatches = query
    ? files.filter((f) => !f.deleted && f.name.toLowerCase().includes(query))
    : [];
  const trashItems = files.filter((f) => f.deleted);
  const folderFiles = currentAccount
    ? files.filter((f) => f.accountId === currentAccount.id && !f.deleted)
    : [];

  // Группировка дубликатов между всеми облаками по хэшу SHA-256 и размеру
  const duplicateMap = new Map<string, CloudFile[]>();
  for (const f of files) {
    if (f.deleted || f.kind === 'folder' || !f.sha256) continue;
    const key = `${f.sha256}:${f.sizeMb}`;
    const bucket = duplicateMap.get(key) ?? [];
    bucket.push(f);
    duplicateMap.set(key, bucket);
  }
  const duplicateGroups = Array.from(duplicateMap.values()).filter((g) => g.length >= 2);
  const reclaimableMb = duplicateGroups.reduce(
    (sum, g) => sum + g.slice(1).reduce((s, f) => s + f.sizeMb, 0),
    0,
  );

  const handleUploadClick = () => {
    if (!currentAccount) {
      onRootWriteBlocked();
      return;
    }
    if (currentAccount.readOnly) {
      onRootWriteBlocked();
      return;
    }
    onCreateFile(currentAccount.id);
  };

  return (
    <div className="space-y-4">
      {/* Выбор диска и глобальный поиск */}
      <div className="flex flex-col gap-3 lg:flex-row lg:items-center lg:justify-between">
        <div className="flex flex-wrap items-center gap-2">
          <div className="flex items-center gap-1 rounded-xl bg-[#EAEFF5] p-1 dark:bg-[#151C26]">
            {drives.map((d) => (
              <button
                key={d.id}
                type="button"
                onClick={() => {
                  onSelectDrive(d.id);
                  onSelectAccount(null);
                  setShowTrash(false);
                  setShowDuplicates(false);
                }}
                className={`whitespace-nowrap shrink-0 rounded-lg px-3 py-1.5 text-xs font-medium transition-colors ${
                  drive?.id === d.id && !showTrash && !showDuplicates
                    ? 'bg-white text-[#151B26] shadow-xs dark:bg-[#242F3E] dark:text-[#ECF1F7]'
                    : 'text-[#5A6577] hover:text-[#151B26] dark:text-[#96A4B7] dark:hover:text-[#ECF1F7]'
                }`}
              >
                {d.letter}\ {d.label}
              </button>
            ))}
          </div>

          <button
            type="button"
            onClick={() => {
              setShowDuplicates((v) => !v);
              setShowTrash(false);
              onSelectAccount(null);
            }}
            className={`inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-xl px-3 py-2 text-xs font-medium transition-colors ${
              showDuplicates
                ? 'bg-[#1677E8] text-white dark:bg-[#3B96FF] dark:text-[#081320]'
                : 'border border-[#D7DEE8] text-[#5A6577] hover:bg-white dark:border-[#313E50] dark:text-[#96A4B7] dark:hover:bg-[#18202B]'
            }`}
          >
            <CopyCheck className="h-3.5 w-3.5" />
            <span>Дубликаты ({duplicateGroups.length})</span>
          </button>

          <button
            type="button"
            onClick={() => {
              setShowTrash((v) => !v);
              setShowDuplicates(false);
              onSelectAccount(null);
            }}
            className={`inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-xl px-3 py-2 text-xs font-medium transition-colors ${
              showTrash
                ? 'bg-[#1677E8] text-white dark:bg-[#3B96FF] dark:text-[#081320]'
                : 'border border-[#D7DEE8] text-[#5A6577] hover:bg-white dark:border-[#313E50] dark:text-[#96A4B7] dark:hover:bg-[#18202B]'
            }`}
          >
            <Trash2 className="h-3.5 w-3.5" />
            <span>Корзина ({trashItems.length})</span>
          </button>
        </div>

        <div className="relative w-full lg:max-w-sm">
          <Search className="pointer-events-none absolute top-1/2 left-3 h-4 w-4 -translate-y-1/2 text-[#7D899B]" />
          <input
            type="text"
            value={search}
            onChange={(e) => setSearch(e.target.value)}
            placeholder="Поиск сразу по всем облакам…"
            className="w-full rounded-xl border border-[#D7DEE8] bg-white py-2 pr-3 pl-9 text-sm text-[#151B26] placeholder:text-[#7D899B] focus:border-[#1677E8] focus:outline-none dark:border-[#313E50] dark:bg-[#18202B] dark:text-[#ECF1F7]"
          />
        </div>
      </div>

      {/* Адресная строка и кнопки действий */}
      <div className="flex flex-wrap items-center justify-between gap-3 rounded-2xl border border-[#E5E9F0] bg-white px-4 py-3 dark:border-[#263140] dark:bg-[#18202B]">
        <div className="flex min-w-0 items-center gap-2 text-sm">
          {(currentAccount || showTrash || showDuplicates) && (
            <button
              type="button"
              onClick={() => {
                onSelectAccount(null);
                setShowTrash(false);
                setShowDuplicates(false);
              }}
              className="inline-flex h-8 w-8 shrink-0 items-center justify-center rounded-lg text-[#5A6577] hover:bg-[#F4F6F9] dark:text-[#96A4B7] dark:hover:bg-[#222C3A]"
              aria-label="Назад"
            >
              <ArrowLeft className="h-4 w-4" />
            </button>
          )}
          <span className="truncate font-mono text-xs text-[#151B26] dark:text-[#ECF1F7]">
            {showDuplicates
              ? `Дубликаты между облаками · можно освободить ${formatSizeMb(reclaimableMb)}`
              : showTrash
                ? 'Недавно удалённые (общая корзина)'
                : query
                  ? `Поиск: «${search}»`
                  : currentAccount
                    ? `${drive?.letter}\\${hierarchy === 'nested' ? `${currentAccount.group}\\` : ''}${currentAccount.folderName}`
                    : `${drive?.letter}\\ (корень · только чтение)`}
          </span>
          {currentAccount?.readOnly && !showTrash && !showDuplicates && (
            <span className="inline-flex items-center gap-1 whitespace-nowrap shrink-0 text-xs font-medium text-[#D97706]">
              <Lock className="h-3 w-3" /> Только чтение
            </span>
          )}
        </div>

        <div className="flex items-center gap-2">
          <button
            type="button"
            onClick={onRefresh}
            className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-lg border border-[#D7DEE8] px-3 py-1.5 text-xs font-medium text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
          >
            <RefreshCw className="h-3.5 w-3.5" />
            <span>Обновить</span>
          </button>
          {!showTrash && !showDuplicates && (
            <button
              type="button"
              onClick={handleUploadClick}
              className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-lg bg-[#1677E8] px-3 py-1.5 text-xs font-semibold text-white hover:bg-[#1266CA] dark:bg-[#3B96FF] dark:text-[#081320]"
            >
              {currentAccount ? <Upload className="h-3.5 w-3.5" /> : <FolderPlus className="h-3.5 w-3.5" />}
              <span>{currentAccount ? 'Загрузить тест' : 'Создать в корне'}</span>
            </button>
          )}
        </div>
      </div>

      {/* Таблица содержимого */}
      <div className="overflow-hidden rounded-2xl border border-[#E5E9F0] bg-white dark:border-[#263140] dark:bg-[#18202B]">
        {showDuplicates ? (
          duplicateGroups.length === 0 ? (
            <div className="p-10 text-center text-sm text-[#5A6577] dark:text-[#96A4B7]">
              Дубликатов между подключёнными облаками не найдено.
            </div>
          ) : (
            <div className="divide-y divide-[#ECEFF4] dark:divide-[#232D3B]">
              {duplicateGroups.map((group) => (
                <div key={`${group[0].sha256}-${group[0].sizeMb}`} className="p-4">
                  <div className="mb-2 flex flex-wrap items-center justify-between gap-2">
                    <span className="text-xs font-semibold text-[#151B26] dark:text-[#ECF1F7]">
                      {group.length} одинаковые копии · {formatSizeMb(group[0].sizeMb)} каждая
                    </span>
                    <span className="font-mono text-[11px] text-[#7D899B] dark:text-[#8494A8]">
                      SHA-256: {group[0].sha256}
                    </span>
                  </div>
                  <div className="divide-y divide-[#F0F3F8] rounded-xl border border-[#ECEFF4] dark:divide-[#202A37] dark:border-[#263140]">
                    {group.map((f, idx) => {
                      const owner = accounts.find((a) => a.id === f.accountId);
                      return (
                        <div key={f.id} className="flex flex-wrap items-center justify-between gap-3 px-3.5 py-2.5 text-sm">
                          <div className="flex min-w-0 items-center gap-2.5">
                            <FileIcon kind={f.kind} />
                            <div className="min-w-0">
                              <div className="truncate font-medium text-[#151B26] dark:text-[#ECF1F7]">
                                {f.name}
                              </div>
                              <div className="text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                                {owner?.folderName ?? 'Диск'} · {f.updatedAt}
                                {idx === 0 ? ' · Оригинал' : ' · Лишняя копия'}
                              </div>
                            </div>
                          </div>
                          <button
                            type="button"
                            disabled={owner?.readOnly}
                            onClick={() => onRequestDelete(f)}
                            className="inline-flex items-center gap-1 whitespace-nowrap shrink-0 rounded-lg border border-[#DC2626]/35 px-2.5 py-1 text-xs font-medium text-[#DC2626] hover:bg-[#DC2626]/10 disabled:cursor-not-allowed disabled:opacity-40"
                          >
                            <Trash2 className="h-3 w-3" />
                            <span>{owner?.readOnly ? 'Только чтение' : 'Удалить копию'}</span>
                          </button>
                        </div>
                      );
                    })}
                  </div>
                </div>
              ))}
            </div>
          )
        ) : showTrash ? (
          trashItems.length === 0 ? (
            <div className="p-10 text-center text-sm text-[#5A6577] dark:text-[#96A4B7]">
              Корзина пуста.
            </div>
          ) : (
            <div className="divide-y divide-[#ECEFF4] dark:divide-[#232D3B]">
              {trashItems.map((f) => {
                const owner = accounts.find((a) => a.id === f.accountId);
                return (
                  <div key={f.id} className="flex items-center justify-between gap-3 px-4 py-3 text-sm">
                    <div className="flex min-w-0 items-center gap-3">
                      <FileIcon kind={f.kind} />
                      <div className="min-w-0">
                        <div className="truncate font-medium text-[#151B26] dark:text-[#ECF1F7]">
                          {f.name}
                        </div>
                        <div className="text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                          {owner?.folderName ?? 'Облако'} · {formatSizeMb(f.sizeMb)} · удалено {f.deletedAt}
                        </div>
                      </div>
                    </div>
                    <button
                      type="button"
                      onClick={() => onRestoreTrash(f.id)}
                      className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-lg border border-[#D7DEE8] px-3 py-1.5 text-xs font-medium text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
                    >
                      <RotateCcw className="h-3.5 w-3.5" />
                      <span>Восстановить</span>
                    </button>
                  </div>
                );
              })}
            </div>
          )
        ) : query ? (
          globalMatches.length === 0 ? (
            <div className="p-10 text-center text-sm text-[#5A6577] dark:text-[#96A4B7]">
              По запросу «{search}» ничего не найдено.
            </div>
          ) : (
            <div className="divide-y divide-[#ECEFF4] dark:divide-[#232D3B]">
              {globalMatches.map((f) => {
                const owner = accounts.find((a) => a.id === f.accountId);
                return (
                  <div key={f.id} className="flex flex-wrap items-center justify-between gap-3 px-4 py-3 text-sm hover:bg-[#FAFBFD] dark:hover:bg-[#1C2633]">
                    <div className="flex min-w-0 items-center gap-3">
                      <FileIcon kind={f.kind} />
                      <div className="min-w-0">
                        <div className="truncate font-medium text-[#151B26] dark:text-[#ECF1F7]">{f.name}</div>
                        <div className="text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                          {owner?.folderName ?? 'Диск'} · {formatSizeMb(f.sizeMb)} · {f.updatedAt}
                        </div>
                      </div>
                    </div>
                    <button
                      type="button"
                      onClick={() => {
                        setSearch('');
                        if (owner) {
                          onSelectDrive(owner.driveId);
                          onSelectAccount(owner.id);
                        }
                      }}
                      className="whitespace-nowrap shrink-0 rounded-lg border border-[#D7DEE8] px-3 py-1.5 text-xs font-medium text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
                    >
                      Открыть папку
                    </button>
                  </div>
                );
              })}
            </div>
          )
        ) : !currentAccount ? (
          driveAccounts.length === 0 ? (
            <div className="p-10 text-center text-sm text-[#5A6577] dark:text-[#96A4B7]">
              На этом виртуальном диске пока нет видимых папок.
            </div>
          ) : (
            <div className="divide-y divide-[#ECEFF4] dark:divide-[#232D3B]">
              {driveAccounts.map((a) => (
                <button
                  key={a.id}
                  type="button"
                  onClick={() => onSelectAccount(a.id)}
                  className="flex w-full items-center justify-between gap-3 px-4 py-3.5 text-left transition-colors hover:bg-[#FAFBFD] dark:hover:bg-[#1C2633]"
                >
                  <div className="flex min-w-0 items-center gap-3">
                    <ServiceGlyph service={a.service} size="sm" />
                    <div className="min-w-0">
                      <div className="truncate text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
                        {hierarchy === 'nested' ? `${a.group} / ${a.folderName}` : a.folderName}
                      </div>
                      <div className="truncate text-xs text-[#5A6577] dark:text-[#96A4B7]">
                        {a.email}
                        {a.readOnly ? ' · Только чтение' : ''}
                        {a.state === 'expired' ? ' · Требуется вход' : ''}
                      </div>
                    </div>
                  </div>
                  <span className="whitespace-nowrap shrink-0 text-xs font-medium text-[#1677E8] dark:text-[#3B96FF]">
                    Открыть
                  </span>
                </button>
              ))}
            </div>
          )
        ) : currentAccount.state === 'expired' ? (
          <div className="p-10 text-center">
            <AlertTriangle className="mx-auto h-6 w-6 text-[#D97706]" />
            <p className="mt-2 text-sm font-semibold text-[#151B26] dark:text-[#ECF1F7]">
              Сессия аккаунта «{currentAccount.folderName}» истекла
            </p>
            <p className="mt-1 text-xs text-[#5A6577] dark:text-[#96A4B7]">
              Остальные диски работают в обычном режиме. Переподключите этот аккаунт во вкладке «Диски».
            </p>
          </div>
        ) : folderFiles.length === 0 ? (
          <div className="p-10 text-center text-sm text-[#5A6577] dark:text-[#96A4B7]">
            В этой папке пока нет файлов.
          </div>
        ) : (
          <div className="divide-y divide-[#ECEFF4] dark:divide-[#232D3B]">
            {folderFiles.map((f) => (
              <div
                key={f.id}
                className="flex flex-col gap-2 px-4 py-3 text-sm transition-colors hover:bg-[#FAFBFD] sm:flex-row sm:items-center sm:justify-between dark:hover:bg-[#1C2633]"
              >
                <div className="flex min-w-0 items-center gap-3">
                  <FileIcon kind={f.kind} />
                  <div className="min-w-0">
                    <div className="truncate font-medium text-[#151B26] dark:text-[#ECF1F7]">
                      {f.name}
                    </div>
                    <div className="text-xs text-[#5A6577] tabular-nums dark:text-[#96A4B7]">
                      {formatSizeMb(f.sizeMb)} · {f.updatedAt}
                      {f.pinnedOffline ? ' · Доступен офлайн' : ''}
                    </div>
                  </div>
                </div>

                {f.kind !== 'folder' && (
                  <div className="flex flex-wrap items-center gap-1.5">
                    {f.kind === 'video' && (
                      <button
                        type="button"
                        onClick={() => onPreviewVideo(f)}
                        className="inline-flex items-center gap-1 whitespace-nowrap shrink-0 rounded-lg border border-[#D7DEE8] px-2.5 py-1 text-xs font-medium text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
                      >
                        <Play className="h-3 w-3" />
                        <span>Смотреть</span>
                      </button>
                    )}
                    <button
                      type="button"
                      onClick={() => onRequestTransfer(f)}
                      className="inline-flex items-center gap-1 whitespace-nowrap shrink-0 rounded-lg border border-[#D7DEE8] px-2.5 py-1 text-xs font-medium text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
                      title="Скопировать или перенести в другое облако"
                    >
                      <FolderOutput className="h-3 w-3" />
                      <span>В другое облако</span>
                    </button>
                    <button
                      type="button"
                      onClick={() => onRequestConflict(f)}
                      className="inline-flex items-center gap-1 whitespace-nowrap shrink-0 rounded-lg border border-[#D7DEE8] px-2.5 py-1 text-xs font-medium text-[#5A6577] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#96A4B7] dark:hover:bg-[#222C3A]"
                      title="Проверить окно конфликта версий"
                    >
                      <AlertTriangle className="h-3 w-3" />
                      <span>Конфликт</span>
                    </button>
                    <button
                      type="button"
                      disabled={currentAccount.readOnly}
                      onClick={() => onRequestDelete(f)}
                      className="inline-flex h-7 w-7 items-center justify-center rounded-lg text-[#DC2626] transition-colors hover:bg-[#DC2626]/10 disabled:cursor-not-allowed disabled:opacity-40"
                      aria-label="Удалить файл"
                    >
                      <Trash2 className="h-3.5 w-3.5" />
                    </button>
                  </div>
                )}
              </div>
            ))}
          </div>
        )}
      </div>
    </div>
  );
}
