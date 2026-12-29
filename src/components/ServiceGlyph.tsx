import { SERVICES } from '../data/seed';
import type { ServiceId } from '../types/app';

interface ServiceGlyphProps {
  service: ServiceId;
  size?: 'sm' | 'md' | 'lg';
}

export function ServiceGlyph({ service, size = 'md' }: ServiceGlyphProps) {
  const meta = SERVICES[service];
  const dims =
    size === 'sm'
      ? 'h-7 w-7 text-[11px] rounded-lg'
      : size === 'lg'
        ? 'h-11 w-11 text-sm rounded-xl'
        : 'h-9 w-9 text-xs rounded-xl';

  return (
    <span
      className={`${dims} inline-flex shrink-0 items-center justify-center font-bold tracking-tight text-white select-none`}
      style={{ backgroundColor: meta.accent }}
      aria-hidden="true"
    >
      {meta.short}
    </span>
  );
}
