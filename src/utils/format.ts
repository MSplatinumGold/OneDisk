export function formatSizeMb(mb: number): string {
  if (mb <= 0) return '—';
  if (mb >= 1024) {
    return `${(mb / 1024).toFixed(mb >= 10240 ? 0 : 1)} ГБ`;
  }
  return `${mb.toFixed(mb >= 100 ? 0 : 1)} МБ`;
}

export function formatGb(gb: number): string {
  if (gb >= 1024) {
    return `${(gb / 1024).toFixed(1)} ТБ`;
  }
  return `${Math.round(gb)} ГБ`;
}

export const CONFLICT_LABELS: Record<string, string> = {
  ask: 'Спрашивать меня',
  keep_local: 'Оставлять локальный',
  keep_remote: 'Оставлять облачный',
  rename_copy: 'Сохранять копию с датой',
};

export const DELETE_LABELS: Record<string, string> = {
  ask: 'Спрашивать каждый раз',
  trash: 'В корзину облака',
  purge: 'Удалять навсегда',
};
