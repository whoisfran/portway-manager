import assert from 'node:assert/strict';
import { test } from 'node:test';
import { highlight, logLevel, parseLog, plainText } from '../src/composables/useLogFormat.ts';

const ESC = '\x1b';
const text = (segments) => segments.map((s) => s.text).join('');
const classOf = (segments, value) => segments.find((s) => s.text === value)?.class;

test('honours ANSI colours and strips other escapes', () => {
	const segments = parseLog(`${ESC}[2K${ESC}[1;31mboom${ESC}[0m ok ${ESC}[38;5;196mred${ESC}[39m end`);
	assert.equal(text(segments), 'boom ok red end');
	assert.equal(classOf(segments, 'boom'), 'text-error font-bold');
	assert.deepEqual(segments.find((s) => s.text === 'red').style, { color: 'rgb(255,0,0)' });
	assert.equal(classOf(segments, ' end'), undefined);
});

test('ignores background arguments', () => {
	const segments = parseLog(`${ESC}[48;5;31;32mgreen${ESC}[0m`);
	assert.equal(classOf(segments, 'green'), 'text-success');
});

test('colours the tokens of a plain line without losing text', () => {
	const line = '[portway] Port 5432 opened for i-0abc1234def56789a at localhost:15432';
	const segments = parseLog(line);
	assert.equal(text(segments), line);
	assert.equal(classOf(segments, '5432'), 'text-log-cyan');
	assert.equal(classOf(segments, 'opened'), 'text-success');
	assert.equal(classOf(segments, 'i-0abc1234def56789a'), 'text-log-pink');
	assert.equal(classOf(segments, 'localhost:15432'), 'text-log-cyan');
});

test('levels', () => {
	const level = (line, source = 'stdout') => logLevel({ at: 1, source, line });
	assert.equal(level('[portway] reintento 1/3 fallo: timeout', 'app'), 'text-error');
	assert.equal(level('[portway] conexion restablecida (reintento 1/3)', 'app'), 'text-success');
	assert.equal(level('[portway] conexion perdida: EOF', 'app'), 'text-warning');
	assert.equal(level('plain output', 'stderr'), 'text-default');
});

test('highlight marks matches that span segments', () => {
	const segments = highlight(parseLog(`${ESC}[31mab${ESC}[0mcd`), 'BC');
	assert.equal(text(segments), 'abcd');
	assert.equal(segments.filter((s) => s.mark).map((s) => s.text).join(''), 'bc');
});

test('plainText removes escapes', () => {
	assert.equal(plainText(`${ESC}]0;title\x07a${ESC}[31mb${ESC}[0m`), 'ab');
});
