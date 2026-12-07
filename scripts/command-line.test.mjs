import assert from 'node:assert/strict';
import test from 'node:test';
import { formatCommandLine, parseCommandLine } from '../editorui/command-line.mjs';

test('parses complete commands without evaluating shell syntax', () => {
  assert.deepEqual(parseCommandLine(`tool.exe -c "echo 'two words'" && literal`),
    ['tool.exe', '-c', "echo 'two words'", '&&', 'literal']);
  assert.deepEqual(parseCommandLine(`tool.exe -c 'echo "two words"' O'Brien`),
    ['tool.exe', '-c', 'echo "two words"', "O'Brien"]);
  assert.deepEqual(parseCommandLine(String.raw`"C:\Program Files\Tool\tool.exe" C:\logs\ "" %USERPROFILE%`),
    [String.raw`C:\Program Files\Tool\tool.exe`, 'C:\\logs\\', '', '%USERPROFILE%']);
});

test('formats argv without changing path separators, empty args, or quotes', () => {
  for (const argv of [
    ['tool.exe', '--flag', ''],
    ['C:\\Program Files\\tool.exe', 'C:\\some folder\\', '\\', 'x\\\\"y', 'a\nb', "'quote"],
    ['tool.exe', 'one "quoted" word', '\\"', '"', '""', '"""'],
  ]) assert.deepEqual(parseCommandLine(formatCommandLine(argv)), argv);
});

test('rejects missing programs and unfinished quotes', () => {
  for (const line of ['', '  ', '"" argument', 'tool.exe "open', "tool.exe 'open"]) {
    assert.throws(() => parseCommandLine(line));
  }
});
