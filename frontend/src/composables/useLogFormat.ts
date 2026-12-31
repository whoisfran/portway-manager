import type { LogEntry } from '@/types/domain';

export type LogSegment = { text: string; class?: string; style?: { color: string }; mark?: boolean };

// CSI (group 1: parameters, group 2: final byte), OSC, any other escape, and stray control characters.
const ESCAPES =
	/\x1b\[([0-?]*)[ -/]*([@-~])|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)?|\x1b[ -/]*[0-~]|[\x00-\x08\x0b-\x1f\x7f]/g;
const HAS_SGR = /\x1b\[[0-9;:]*m/;
const MAX_TOKENISED_LENGTH = 10_000;

const word = (alternatives: string) => `(?<![\\p{L}\\p{N}_])(?:${alternatives})(?![\\p{L}\\p{N}_])`;
const ERROR_WORDS = word('error|fatal|exception|denied|failed|fall[oó]');
const WARNING_WORDS = word('warn|warning');
const SUCCESS_WORDS = word('opened|accepted|listo|restablecida|correctamente|exitosa|connected|established');

const ERROR = new RegExp(`${ERROR_WORDS}|no se pudo|tunel desconectado:`, 'iu');
const WARNING = new RegExp(`${WARNING_WORDS}|conexion perdida|${word('reintento|reintentando|retrying')}`, 'iu');
const SUCCESS = new RegExp(SUCCESS_WORDS, 'iu');
const PROGRESS = new RegExp(word('conectando|iniciando|connecting|starting'), 'iu');

/** Base text class of a whole line; stderr alone does not make it an error. */
export function logLevel(entry: LogEntry): string {
	if (entry.source === 'session') return 'font-bold text-highlighted';
	const text = plainText(entry.line);
	if (ERROR.test(text)) return 'text-error';
	// A recovery mentions the retry it came from, so it goes before the warnings.
	if (/restablecida/i.test(text)) return 'text-success';
	if (WARNING.test(text)) return 'text-warning';
	if (SUCCESS.test(text)) return 'text-success';
	if (PROGRESS.test(text)) return 'text-link';
	return entry.source === 'app' ? 'text-muted' : 'text-default';
}

export function plainText(line: string): string {
	return line.replace(ESCAPES, '');
}

// Lookbehinds only try a match at the start of a token, which keeps long lines linear.
const TOKENS = new RegExp(
	[
		'(?<tag>\\[portway\\])',
		`(?<url>(?<![\\w])(?:https?|wss?|ssh|tcp)://[^\\s"'<>]+)`,
		`(?<quoted>"[^"\\n]*"|(?<![\\p{L}\\p{N}])'[^'\\n]*'(?![\\p{L}\\p{N}]))`,
		'(?<id>(?<![\\w-])(?:i|mi)-[0-9a-f]{8,}(?![\\w-])|(?<=SessionId[:=]?\\s?)[\\w.@-]+)',
		'(?<host>(?<![\\w.-])(?:(?:localhost|(?:\\d{1,3}\\.){3}\\d{1,3})(?::\\d{1,5})?|[a-z0-9-]+(?:\\.[a-z0-9-]+)+:\\d{1,5})(?![\\w-]))',
		'(?<port>(?<=(?<![a-z])(?:port|puerto)\\s)\\d{1,5}(?!\\d))',
		`(?<error>${ERROR_WORDS})`,
		`(?<warning>${WARNING_WORDS})`,
		`(?<success>${SUCCESS_WORDS})`,
	].join('|'),
	'giu',
);

const TOKEN_CLASS: Record<string, string> = {
	tag: 'text-muted',
	url: 'text-link underline',
	quoted: 'text-success',
	id: 'text-log-pink',
	host: 'text-log-cyan',
	port: 'text-log-cyan',
	error: 'text-error',
	warning: 'text-warning',
	success: 'text-success',
};

export function parseLog(line: string): LogSegment[] {
	if (HAS_SGR.test(line)) return parseAnsi(line);

	const text = plainText(line);
	if (text.length > MAX_TOKENISED_LENGTH) return [{ text }];

	const segments: LogSegment[] = [];
	let end = 0;
	for (const match of text.matchAll(TOKENS)) {
		if (match.index > end) segments.push({ text: text.slice(end, match.index) });
		const kind = Object.keys(match.groups!).find((name) => match.groups![name] !== undefined)!;
		segments.push({ text: match[0], class: TOKEN_CLASS[kind] });
		end = match.index + match[0].length;
	}
	if (end < text.length) segments.push({ text: text.slice(end) });
	return segments;
}

// Indexed by ANSI colour 0-7. Magenta is pink on purpose.
const ANSI_CLASS = [
	'text-dimmed',
	'text-error',
	'text-success',
	'text-warning',
	'text-link',
	'text-log-pink',
	'text-log-cyan',
	'text-toned',
];
const BRIGHT_CLASS = ['text-muted', ...ANSI_CLASS.slice(1, 7), 'text-highlighted'];

type Colour = Pick<LogSegment, 'class' | 'style'>;

function colour256(n: number): Colour {
	if (n < 8) return { class: ANSI_CLASS[n] };
	if (n < 16) return { class: BRIGHT_CLASS[n - 8] };
	if (n >= 232) {
		const gray = 8 + (n - 232) * 10;
		return { style: { color: `rgb(${gray},${gray},${gray})` } };
	}
	const level = (v: number) => (v === 0 ? 0 : 55 + v * 40);
	const cube = n - 16;
	return { style: { color: `rgb(${level(Math.floor(cube / 36))},${level(Math.floor(cube / 6) % 6)},${level(cube % 6)})` } };
}

function parseAnsi(line: string): LogSegment[] {
	const segments: LogSegment[] = [];
	let colour: Colour = {};
	let bold = false;
	let dim = false;
	let italic = false;
	let underline = false;
	let end = 0;

	function push(text: string) {
		if (!text) return;
		const classes = [colour.class, bold && 'font-bold', dim && 'opacity-70', italic && 'italic', underline && 'underline'];
		segments.push({ text, class: classes.filter(Boolean).join(' ') || undefined, style: colour.style });
	}

	function apply(codes: number[]) {
		for (let i = 0; i < codes.length; i++) {
			const code = codes[i];
			if (code === 0) {
				colour = {};
				bold = dim = italic = underline = false;
			} else if (code === 1) bold = true;
			else if (code === 2) dim = true;
			else if (code === 3) italic = true;
			else if (code === 4) underline = true;
			else if (code === 22) bold = dim = false;
			else if (code === 23) italic = false;
			else if (code === 24) underline = false;
			else if (code === 39) colour = {};
			else if (code >= 30 && code <= 37) colour = { class: ANSI_CLASS[code - 30] };
			else if (code >= 90 && code <= 97) colour = { class: BRIGHT_CLASS[code - 90] };
			else if (code === 38 || code === 48) {
				// Background (48) arguments are consumed and ignored.
				const mode = codes[i + 1];
				if (mode === 5) {
					if (code === 38 && codes[i + 2] <= 255) colour = colour256(codes[i + 2]);
					i += 2;
				} else if (mode === 2) {
					if (code === 38) colour = { style: { color: `rgb(${codes.slice(i + 2, i + 5).join(',')})` } };
					i += 4;
				}
			}
		}
	}

	for (const match of line.matchAll(ESCAPES)) {
		push(line.slice(end, match.index));
		end = match.index + match[0].length;
		if (match[2] === 'm') apply(match[1].split(/[;:]/).map(Number));
	}
	push(line.slice(end));
	return segments;
}

/** Splits the segments so that every case-insensitive occurrence of `query` is marked. */
export function highlight(segments: LogSegment[], query: string): LogSegment[] {
	if (!query) return segments;
	const pattern = new RegExp(query.replace(/[.*+?^${}()|[\]\\]/g, '\\$&'), 'gi');
	const ranges = [...segments.map((s) => s.text).join('').matchAll(pattern)].map((m) => [m.index, m.index + m[0].length]);
	if (ranges.length === 0) return segments;

	const result: LogSegment[] = [];
	let offset = 0;
	let next = 0;
	for (const segment of segments) {
		const stop = offset + segment.text.length;
		let from = offset;
		while (from < stop) {
			while (next < ranges.length && ranges[next][1] <= from) next++;
			const [start, end] = ranges[next] ?? [stop, stop];
			const mark = start <= from;
			const to = Math.min(stop, mark ? end : start);
			result.push({ ...segment, text: segment.text.slice(from - offset, to - offset), mark });
			from = to;
		}
		offset = stop;
	}
	return result;
}

const TIME = new Intl.DateTimeFormat('es', {
	day: 'numeric',
	month: 'short',
	hour: '2-digit',
	minute: '2-digit',
	second: '2-digit',
});
const FULL_DATE = new Intl.DateTimeFormat('es', { dateStyle: 'full', timeStyle: 'medium' });

/** `at` is in unix microseconds. */
export function formatLogTime(at: number): string {
	return TIME.format(at / 1000).replace(',', '');
}

export function formatLogDate(at: number): string {
	return FULL_DATE.format(at / 1000);
}
