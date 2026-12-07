// Split argv for the editor only. No shell expansion or interpretation.
export function parseCommandLine(line) {
  const argv = [];
  let i = 0;
  while (i < line.length) {
    if (/\s/.test(line[i])) {
      i++;
      continue;
    }
    let arg = '';
    let quoted = false;
    if (line[i] === "'") {
      const end = line.indexOf("'", i + 1);
      if (end < 0) throw new Error('Guillemet simple non fermé.');
      arg = line.slice(i + 1, end);
      i = end + 1;
    }
    while (i < line.length && (quoted || !/\s/.test(line[i]))) {
      if (line[i] === '\\') {
        const start = i;
        while (line[i] === '\\') i++;
        const count = i - start;
        // Windows paths keep their backslashes except immediately before a double quote.
        if (line[i] !== '"') {
          arg += '\\'.repeat(count);
          continue;
        }
        arg += '\\'.repeat(Math.floor(count / 2));
        if (count % 2) {
          arg += '"';
          i++;
          continue;
        }
      }
      if (line[i] === '"') {
        if (quoted && line[i + 1] === '"') {
          arg += '"';
          i += 2;
          continue;
        }
        quoted = !quoted;
      } else arg += line[i];
      i++;
    }
    if (quoted) throw new Error('Guillemet double non fermé.');
    argv.push(arg);
  }
  if (!argv[0]?.trim()) throw new Error('Indiquez le programme à lancer.');
  return argv;
}

export function formatCommandLine(argv) {
  return argv.map(arg => {
    if (arg && !/[\s"]/.test(arg) && !arg.startsWith("'")) return arg;
    const escaped = arg.replace(/(\\*)"/g, '$1$1\\"').replace(/\\+$/, '$&$&');
    return `"${escaped}"`;
  }).join(' ');
}
