// How the dashboard writes numbers, dates, times and names: in Brazilian
// Portuguese, as its screens are (docs/adr/0041, 0044).

const locale = 'pt-BR';

/** A number with a fixed count of decimals and the decimal comma: 4,2. */
const decimal = (value: number, digits = 0) =>
	value.toLocaleString(locale, { minimumFractionDigits: digits, maximumFractionDigits: digits, useGrouping: false });

export function formatBytes(bytes: number): string {
	if (bytes < 1024) return `${bytes} B`;
	const units = ['KB', 'MB', 'GB'];
	let value = bytes / 1024;
	let unit = 0;
	while (value >= 1024 && unit < units.length - 1) {
		value /= 1024;
		unit++;
	}
	return `${decimal(value, value < 10 ? 1 : 0)} ${units[unit]}`;
}

export function formatDate(iso: string): string {
	return new Date(iso).toLocaleString(locale, { dateStyle: 'medium', timeStyle: 'short' });
}

/** A day, short: "4 dez", with the year when it is not this one. */
export function formatDay(iso: string, today = new Date()): string {
	const day = new Date(iso);
	const month = day.toLocaleString(locale, { month: 'short' }).replace('.', '');
	return `${day.getDate()} ${month}${day.getFullYear() === today.getFullYear() ? '' : ` ${day.getFullYear()}`}`;
}

export function formatTime(iso: string): string {
	return new Date(iso).toLocaleTimeString(locale, { hour12: false });
}

/** Seconds between two timestamps, e.g. "3,4 s". */
export function formatDuration(start: string | null, end: string | null): string {
	if (!start || !end) return '';
	const s = (new Date(end).getTime() - new Date(start).getTime()) / 1000;
	return s < 60 ? `${decimal(s, 1)} s` : `${Math.floor(s / 60)} min ${Math.round(s % 60)} s`;
}

/** Seconds with tenths: "4,7 s". */
export const formatSeconds = (seconds: number) => `${decimal(seconds, 1)} s`;

/** How long a video or a clip is, in round words: "45 s", "38 min", "2 h 14 min". */
export function formatLength(seconds: number): string {
	const total = Math.round(seconds);
	if (total < 60) return `${total} s`;
	const minutes = Math.round(total / 60);
	if (minutes < 60) return `${minutes} min`;
	return minutes % 60 === 0 ? `${minutes / 60} h` : `${Math.floor(minutes / 60)} h ${minutes % 60} min`;
}

const clipFormatLabels: Record<string, string> = {
	original: 'Original',
	vertical: '9:16',
	'vertical-face': '9:16 rosto',
	'vertical-blur': '9:16 fundo'
};

export const clipFormatLabel = (format: string) => clipFormatLabels[format] ?? format;

const captionStyleLabels: Record<string, string> = {
	highlight: 'Palavra destacada',
	box: 'Caixa na palavra',
	karaoke: 'Karaokê',
	'one-word': 'Uma palavra por vez',
	lines: 'Linhas'
};

export const captionStyleLabel = (style: string) => captionStyleLabels[style] ?? style;

const captionPositionLabels: Record<string, string> = { bottom: 'Embaixo', middle: 'No meio', top: 'Em cima' };

export const captionPositionLabel = (position: string) => captionPositionLabels[position] ?? position;

const captionColorLabels: Record<string, string> = {
	yellow: 'Amarelo',
	green: 'Verde',
	pink: 'Rosa',
	blue: 'Azul',
	violet: 'Violeta'
};

export const captionColorLabel = (color: string) => captionColorLabels[color] ?? color;

const languageNames = new Intl.DisplayNames([locale], { type: 'language' });

/** "en" → "inglês"; falls back to the code. */
export function languageName(code: string): string {
	try {
		return languageNames.of(code) ?? code;
	} catch {
		return code;
	}
}

/** A video's or a step's state: the word that says it and the tone of the design system's Selo. */
const states: Record<string, { word: string; tone: 'ok' | 'erro' | 'atencao' | 'aberto' }> = {
	uploading: { word: 'Enviando', tone: 'atencao' },
	processing: { word: 'Processando', tone: 'atencao' },
	ready: { word: 'Pronto', tone: 'ok' },
	failed: { word: 'Falhou', tone: 'erro' },
	pending: { word: 'Na fila', tone: 'aberto' },
	running: { word: 'Rodando', tone: 'atencao' },
	done: { word: 'Concluída', tone: 'ok' }
};

export const stateOf = (status: string) => states[status] ?? { word: status, tone: 'aberto' as const };

/** The symbol that goes before a state's word, by its tone: "✓ Concluída", "→ Processando". */
export const stateSymbol = { ok: '✓', erro: '✗', aberto: '○', atencao: '→' } as const;

/** A whole number with the thousands apart: 12.480. */
export const formatNumber = (n: number) => n.toLocaleString(locale);

/** "inglês" → "Inglês", for the start of a line or an option. */
export const capital = (s: string) => (s ? s[0].toUpperCase() + s.slice(1) : s);

/** "1 corte", "3 cortes". */
export const plural = (n: number, one: string, many: string) => `${n} ${n === 1 ? one : many}`;

/** Names in a sentence: "a", "a e b", "a, b e c". */
export function inWords(items: string[]): string {
	if (items.length < 2) return items.join('');
	return `${items.slice(0, -1).join(', ')} e ${items[items.length - 1]}`;
}

/** Media length as m:ss or h:mm:ss. */
export function formatClock(seconds: number): string {
	const total = Math.round(seconds);
	const h = Math.floor(total / 3600);
	const m = Math.floor((total % 3600) / 60);
	const s = String(total % 60).padStart(2, '0');
	return h > 0 ? `${h}:${String(m).padStart(2, '0')}:${s}` : `${m}:${s}`;
}

/** Like formatClock, with tenths of a second: "1:08,4". */
export function formatClockTenths(seconds: number): string {
	const tenths = Math.round(seconds * 10);
	const whole = Math.floor(tenths / 10);
	return `${formatClock(whole)},${tenths % 10}`;
}

/** A moment of the video for a time element's datetime: "PT12M43S". */
export function isoDuration(seconds: number): string {
	const total = Math.max(0, Math.round(seconds));
	const h = Math.floor(total / 3600);
	const m = Math.floor((total % 3600) / 60);
	return `PT${h ? `${h}H` : ''}${h || m ? `${m}M` : ''}${total % 60}S`;
}

export function formatResolution(width?: number, height?: number): string {
	return width && height ? `${width}×${height}` : '';
}

export function formatBitrate(bitsPerSecond?: number): string {
	if (!bitsPerSecond) return '';
	return bitsPerSecond >= 1e6 ? `${decimal(bitsPerSecond / 1e6, 1)} Mb/s` : `${Math.round(bitsPerSecond / 1e3)} kb/s`;
}

/** Token counts, compact: 950, 4,1K, 12K, 4,1M. */
export function formatTokens(n: number): string {
	if (n < 1000) return String(n);
	if (n < 1_000_000) return `${decimal(n / 1000, n < 10_000 ? 1 : 0)}K`;
	return `${decimal(n / 1_000_000, 1)}M`;
}

/** US dollars, with the decimals small amounts need: US$ 0,00035, US$ 0,12, US$ 3,40. */
export function formatUsd(v: number): string {
	if (v === 0) return 'US$ 0';
	const digits = v >= 1 ? 2 : Math.min(6, Math.max(2, 1 - Math.floor(Math.log10(v)))); // two significant digits
	return `US$ ${decimal(v, digits)}`;
}

/** The cost of a group of calls: "—" when no call had a price, with "+" when some did not. */
export function formatCost(g: { calls: number; unpricedCalls: number; costUsd: number }): string {
	if (g.unpricedCalls === g.calls) return '—';
	return formatUsd(g.costUsd) + (g.unpricedCalls > 0 ? '+' : '');
}

/** What a preset's captions are, on one line: "Caixa na palavra, em cima, rosa, maiúsculas · inglês". */
export function describeCaptions(p: {
	captions: boolean;
	captionStyle: string;
	captionPosition: string;
	captionColor: string;
	captionCaps: boolean | null;
	captionLanguage: string;
}): string {
	if (!p.captions) return 'Sem legenda';
	const parts = [captionStyleLabel(p.captionStyle)];
	if (p.captionPosition && p.captionPosition !== 'bottom') parts.push(captionPositionLabel(p.captionPosition).toLowerCase());
	if (p.captionColor) parts.push(captionColorLabel(p.captionColor).toLowerCase());
	if (p.captionCaps !== null) parts.push(p.captionCaps ? 'maiúsculas' : 'sem maiúsculas');
	return parts.join(', ') + (p.captionLanguage ? ` · ${languageName(p.captionLanguage)}` : ' · idioma do vídeo');
}
