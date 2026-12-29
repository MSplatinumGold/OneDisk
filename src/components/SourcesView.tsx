import { useMemo, useState } from 'react';
import JSZip from 'jszip';
import { Check, Copy, Download, FileCode2, FolderArchive } from 'lucide-react';

const RAW_FILES = import.meta.glob<string>(
  [
    '/native/**/*',
    '!/native/build/**',
    '!/native/dist/**',
    '!/native/**/build/**',
    '!/native/**/.dart_tool/**',
    '!/native/**/*.{exe,zip,apk,aab,aar,dll,so}',
  ],
  {
    query: '?raw',
    import: 'default',
    eager: true,
  },
);

interface SourceEntry {
  path: string;
  label: string;
  content: string;
}

export function SourcesView() {
  const entries = useMemo<SourceEntry[]>(() => {
    return Object.entries(RAW_FILES)
      .map(([fullPath, content]) => ({
        path: fullPath.replace(/^\/native\//, ''),
        label: fullPath.replace(/^\/native\//, ''),
        content: typeof content === 'string' ? content : '',
      }))
      .sort((a, b) => a.path.localeCompare(b.path));
  }, []);

  const [selectedPath, setSelectedPath] = useState(entries[0]?.path ?? 'README.md');
  const [copied, setCopied] = useState(false);
  const [downloading, setDownloading] = useState(false);

  const current = entries.find((e) => e.path === selectedPath) ?? entries[0];

  const handleCopy = async () => {
    if (!current) return;
    await navigator.clipboard.writeText(current.content);
    setCopied(true);
    setTimeout(() => setCopied(false), 1600);
  };

  const handleDownloadZip = async () => {
    setDownloading(true);
    try {
      const zip = new JSZip();
      for (const entry of entries) {
        zip.file(`onedisk-native/${entry.path}`, entry.content);
      }
      const blob = await zip.generateAsync({ type: 'blob' });
      const url = URL.createObjectURL(blob);
      const a = document.createElement('a');
      a.href = url;
      a.download = 'onedisk-windows-android-project.zip';
      document.body.appendChild(a);
      a.click();
      a.remove();
      URL.revokeObjectURL(url);
    } finally {
      setDownloading(false);
    }
  };

  return (
    <div className="space-y-5">
      <div className="flex flex-col gap-4 rounded-2xl border border-[#E5E9F0] bg-white p-5 sm:flex-row sm:items-center sm:justify-between dark:border-[#263140] dark:bg-[#18202B]">
        <div className="flex items-start gap-3">
          <FolderArchive className="mt-0.5 h-5 w-5 shrink-0 text-[#1677E8] dark:text-[#3B96FF]" />
          <div>
            <h1 className="text-lg font-bold text-[#151B26] dark:text-[#ECF1F7]">
              Исходный проект нативной программы (ПК + Android)
            </h1>
            <p className="mt-1 text-sm text-[#5A6577] dark:text-[#96A4B7]">
              Go-ядро с плагинами облаков, LRU-кэшем, журналом сбоев и автотестами · адаптер WinFsp для Windows · SAF DocumentsProvider для Android · Flutter-приложение · GitHub Actions CI.
            </p>
          </div>
        </div>
        <button
          type="button"
          onClick={handleDownloadZip}
          disabled={downloading || entries.length === 0}
          className="inline-flex items-center justify-center gap-2 whitespace-nowrap shrink-0 rounded-xl bg-[#1677E8] px-4 py-2.5 text-sm font-semibold text-white transition-colors hover:bg-[#1266CA] disabled:opacity-60 dark:bg-[#3B96FF] dark:text-[#081320]"
        >
          <Download className="h-4 w-4" />
          <span>{downloading ? 'Сборка архива…' : `Скачать проект (.zip, ${entries.length} файлов)`}</span>
        </button>
      </div>

      <div className="rounded-xl border border-[#E5E9F0] bg-[#FAFBFD] px-4 py-3 text-xs leading-relaxed text-[#5A6577] dark:border-[#263140] dark:bg-[#131922] dark:text-[#96A4B7]">
        Сборка нативного Windows <code className="font-mono text-[#151B26] dark:text-[#ECF1F7]">.exe</code> (с драйвером WinFsp) и Android <code className="font-mono text-[#151B26] dark:text-[#ECF1F7]">.apk</code> выполняется на компьютере с Go 1.22+ и Flutter 3.24+ либо автоматически через приложенный файл <code className="font-mono text-[#151B26] dark:text-[#ECF1F7]">ci/build-windows-android.yml</code>. Команда проверки ядра: <code className="font-mono text-[#151B26] dark:text-[#ECF1F7]">cd core && go test -race -v ./...</code>
      </div>

      <div className="grid grid-cols-1 gap-4 lg:grid-cols-[290px_1fr]">
        {/* Список файлов */}
        <aside className="overflow-hidden rounded-2xl border border-[#E5E9F0] bg-white dark:border-[#263140] dark:bg-[#18202B]">
          <div className="border-b border-[#ECEFF4] px-4 py-2.5 text-xs font-semibold text-[#5A6577] dark:border-[#232D3B] dark:text-[#96A4B7]">
            Файлы проекта ({entries.length})
          </div>
          <div className="max-h-[540px] divide-y divide-[#F0F3F8] overflow-y-auto dark:divide-[#202A37]">
            {entries.map((entry) => {
              const active = entry.path === current?.path;
              return (
                <button
                  key={entry.path}
                  type="button"
                  onClick={() => setSelectedPath(entry.path)}
                  className={`flex w-full items-center gap-2 px-3.5 py-2.5 text-left text-xs transition-colors ${
                    active
                      ? 'bg-[#F0F6FE] font-semibold text-[#1677E8] dark:bg-[#1A293B] dark:text-[#3B96FF]'
                      : 'text-[#394252] hover:bg-[#FAFBFD] dark:text-[#C5D0DF] dark:hover:bg-[#1C2633]'
                  }`}
                >
                  <FileCode2 className="h-3.5 w-3.5 shrink-0 opacity-75" />
                  <span className="truncate font-mono">{entry.label}</span>
                </button>
              );
            })}
          </div>
        </aside>

        {/* Просмотр кода */}
        <section className="overflow-hidden rounded-2xl border border-[#E5E9F0] bg-white dark:border-[#263140] dark:bg-[#18202B]">
          <div className="flex items-center justify-between border-b border-[#ECEFF4] px-4 py-2.5 dark:border-[#232D3B]">
            <span className="truncate font-mono text-xs font-medium text-[#151B26] dark:text-[#ECF1F7]">
              {current?.path}
            </span>
            <button
              type="button"
              onClick={handleCopy}
              className="inline-flex items-center gap-1.5 whitespace-nowrap shrink-0 rounded-lg border border-[#D7DEE8] px-2.5 py-1 text-xs font-medium text-[#151B26] hover:bg-[#F4F6F9] dark:border-[#313E50] dark:text-[#ECF1F7] dark:hover:bg-[#222C3A]"
            >
              {copied ? <Check className="h-3.5 w-3.5 text-[#16A34A]" /> : <Copy className="h-3.5 w-3.5" />}
              <span>{copied ? 'Скопировано' : 'Копировать'}</span>
            </button>
          </div>
          <pre className="max-h-[540px] overflow-auto bg-[#F8FAFC] p-4 font-mono text-xs leading-relaxed text-[#1E293B] dark:bg-[#0F141B] dark:text-[#CBD5E1]">
            <code>{current?.content}</code>
          </pre>
        </section>
      </div>
    </div>
  );
}
