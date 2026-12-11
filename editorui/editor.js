import '/wails/runtime.js';
import { formatCommandLine, parseCommandLine } from './command-line.mjs';

const $ = id => document.getElementById(id);
const call = (method, ...args) => globalThis.wails.Call.ByName(`main.BookmarkEditor.${method}`, ...args);
const key = path => path.join('.');
const same = (a, b) => key(a) === key(b);
const includesPath = (path, prefix) => path.length >= prefix.length && same(path.slice(0, prefix.length), prefix);
const root = () => ({ Label: 'Raccourcis', Items: state.entries });
const at = path => path.reduce((entry, index) => entry?.Items?.[index], root());
const unfinished = entry => !entry.Items && !entry.Separator && !entry.Run && !entry.Open;
const type = entry => entry.Items ? 'Dossier' : entry.Separator ? 'Séparateur' : entry.Run ? 'Commande' : 'Fichier ou URL';
const collapsed = new Set();
let state = { entries: [], dirty: false };
let loaded = false;
let busy = false;
let selected = [];
let rows = [];
let drag = null;
let dropMark = null;
let folderFocusPending = true; // Catch requests queued before this document loaded.

const element = (tag, text, className) => {
  const el = document.createElement(tag);
  if (text) el.textContent = text;
  if (className) el.className = className;
  return el;
};

function status(message, error = false) {
  $('status').textContent = message;
  $('status').classList.toggle('error', error);
}

function buttons() {
  $('apply').disabled = busy || !$('details-form');
  for (const run of $('details').querySelectorAll('[data-runnable]')) run.disabled = busy;
  $('save').disabled = busy || !state.dirty || Boolean(state.unfinished);
  $('save').title = state.unfinished ? 'Save · Renseigner les cibles manquantes' : 'Save';
  $('reload').disabled = busy;
}

async function update(method, args = [], next = selected, message = '') {
  if (busy) return;
  busy = true;
  buttons();
  try {
    state = await call(method, ...args);
    loaded = true;
    $('version').textContent = state.version;
    selected = at(next) ? next : [];
    for (let depth = 0; depth < selected.length; depth++) collapsed.delete(key(selected.slice(0, depth)));
    render();
    status(message || (state.unfinished ? 'Cible manquante · terminez le raccourci avant d’enregistrer' : state.dirty ? 'Brouillon non enregistré' : 'À jour'));
    return true;
  } catch (error) {
    status(error.message || String(error), true);
  } finally {
    busy = false;
    buttons();
    if (folderFocusPending) revealFolder();
  }
}

async function revealFolder() {
  if (!loaded || busy) return;
  folderFocusPending = false;
  busy = true;
  buttons();
  try {
    const result = await call('TakeFolderFocus');
    if (!result) return;
    if (!result.path?.length || !at(result.path)?.Items) {
      status('Dossier introuvable dans le brouillon.');
      return;
    }
    selected = result.path;
    for (let n = 0; n <= selected.length; n++) collapsed.delete(key(selected.slice(0, n)));
    render();
    select(selected);
    selectedRow()?.el.scrollIntoView({ block: 'nearest' });
  } catch (error) {
    status(error.message || String(error), true);
  } finally {
    busy = false;
    buttons();
    if (folderFocusPending) revealFolder();
  }
}

function select(path, focus = true) {
  selected = path;
  for (const row of rows) {
    const active = same(row.path, path);
    row.item.tabIndex = active ? 0 : -1;
    row.item.setAttribute('aria-selected', active);
    row.el.classList.toggle('selected', active);
    if (active && focus) row.item.focus();
  }
  details();
  buttons();
}

function toggle(path) {
  const id = key(path);
  if (collapsed.has(id)) collapsed.delete(id);
  else collapsed.add(id);
  if (includesPath(selected, path)) selected = path;
  render();
  select(selected);
}

function clearDrop() {
  dropMark?.el.classList.remove(dropMark.mode);
  dropMark = null;
}

function dropDestination(path, entry, ev, row) {
  if (!path.length) return { parent: [], index: entry.Items.length, mode: 'inside' };
  const bounds = row.getBoundingClientRect();
  const y = (ev.clientY - bounds.top) / bounds.height;
  if (entry.Items && y > .28 && y < .72) return { parent: path, index: entry.Items.length, mode: 'inside' };
  const after = y >= .5;
  return { parent: path.slice(0, -1), index: path.at(-1) + Number(after), mode: after ? 'after' : 'before' };
}

function afterMove(from, parent, index) {
  const sourceParent = from.slice(0, -1);
  const sourceIndex = from.at(-1);
  if (same(sourceParent, parent) && index > sourceIndex) index--;
  parent = parent.slice();
  if (parent.length > sourceParent.length && includesPath(parent, sourceParent) && parent[sourceParent.length] > sourceIndex) {
    parent[sourceParent.length]--;
  }
  return [...parent, index];
}

function render() {
  rows = [];
  $('tree').replaceChildren();
  if (!loaded) return;
  function add(entry, path, parent) {
    const folder = Boolean(entry.Items);
    const expanded = folder && !collapsed.has(key(path));
    const item = element('div');
    item.setAttribute('role', 'treeitem');
    item.setAttribute('aria-label', entry.Separator ? 'Séparateur' : entry.Label);
    if (folder) item.setAttribute('aria-expanded', expanded);
    const row = element('div', '', 'row');
    row.style.setProperty('--depth', path.length);
    row.draggable = path.length > 0 && !entry.Separator;
    const arrow = element('button', folder ? expanded ? '▾' : '▸' : '', 'toggle');
    arrow.type = 'button';
    arrow.tabIndex = -1;
    arrow.disabled = !folder;
    arrow.setAttribute('aria-label', expanded ? 'Replier' : 'Déplier');
    arrow.addEventListener('click', event => { event.stopPropagation(); toggle(path); });
    const glyph = element('span', folder ? '📁' : entry.Separator ? '─' : entry.Run ? '⌘' : '↗');
    glyph.setAttribute('aria-hidden', 'true');
    row.append(arrow, glyph, element('span', entry.Separator ? 'Séparateur' : entry.Label, 'label'));
    if (unfinished(entry)) row.append(element('span', 'Sans cible', 'badge'));
    row.addEventListener('click', () => select(path));
    row.addEventListener('contextmenu', ev => {
      if (ev.target.closest('input')) return;
      ev.preventDefault();
      ev.stopPropagation();
      showMenu(path, ev.clientX, ev.clientY);
    });
    row.addEventListener('dblclick', () => folder ? toggle(path) : inlineRename());
    row.addEventListener('dragstart', ev => {
      if (busy) { ev.preventDefault(); return; }
      select(path, false);
      drag = path;
      ev.dataTransfer.effectAllowed = 'move';
      ev.dataTransfer.setData('text/plain', key(path));
    });
    row.addEventListener('dragend', () => { drag = null; clearDrop(); });
    row.addEventListener('dragover', ev => {
      if (!drag || busy) return;
      const target = dropDestination(path, entry, ev, row);
      clearDrop();
      if (includesPath(target.parent, drag)) return;
      ev.preventDefault();
      ev.dataTransfer.dropEffect = 'move';
      row.classList.add(target.mode);
      dropMark = { el: row, ...target };
    });
    row.addEventListener('dragleave', ev => { if (!row.contains(ev.relatedTarget)) clearDrop(); });
    row.addEventListener('drop', async ev => {
      if (!drag || busy) return;
      ev.preventDefault();
      const from = drag;
      const { parent, index } = dropDestination(path, entry, ev, row);
      drag = null;
      clearDrop();
      if (includesPath(parent, from)) return;
      collapsed.clear();
      await update('Move', [from, parent, index], afterMove(from, parent, index));
      rows.find(row => same(row.path, selected))?.item.focus();
    });
    rows.push({ el: row, item, path, entry, expanded });
    item.append(row);
    if (expanded) {
      const group = element('div');
      group.setAttribute('role', 'group');
      entry.Items.forEach((child, index) => add(child, [...path, index], group));
      item.append(group);
    }
    parent.append(item);
  }
  add(root(), [], $('tree'));
  select(selected, false);
}

function inlineRename() {
  if (!commandEnabled('rename')) return;
  const row = rows.find(row => same(row.path, selected));
  const label = row?.el.querySelector('.label');
  if (!label) return;
  const input = element('input', '', 'inline');
  input.value = row.entry.Label;
  input.setAttribute('aria-label', 'Nouveau nom');
  input.addEventListener('click', ev => ev.stopPropagation());
  input.addEventListener('dblclick', ev => ev.stopPropagation());
  function restore() {
    input.removeEventListener('blur', restore);
    if (!input.isConnected) return;
    input.replaceWith(label);
    row.el.draggable = true;
  }
  input.addEventListener('blur', restore, { once: true });
  input.addEventListener('keydown', async ev => {
    if (!['Enter', 'Escape'].includes(ev.key)) return;
    ev.preventDefault();
    ev.stopPropagation();
    const name = input.value.trim();
    restore();
    if (ev.key === 'Enter' && name && name !== row.entry.Label) {
      await update('Edit', ['rename', row.path, { Label: name }], row.path);
    }
    if (ev.key === 'Enter' && unfinished(row.entry)) $('shortcut-target')?.focus();
    else rows.find(item => same(item.path, row.path))?.item.focus();
  });
  row.el.draggable = false;
  label.replaceWith(input);
  input.focus();
  input.select();
}

function details() {
  const entry = at(selected);
  const aside = $('details');
  aside.replaceChildren(element('h2', 'Propriétés'));
  if (!selected.length || entry?.Separator) {
    aside.append(element('p', entry?.Separator ? 'Séparateur de menu.' : 'Sélectionnez un raccourci ou un dossier.'));
    return;
  }
  const folder = Boolean(entry.Items);
  const form = element('form');
  form.id = 'details-form';
  const field = (label, control) => {
    const wrapper = element('label', label);
    wrapper.append(control);
    form.append(wrapper);
    return wrapper;
  };
  const name = element('input');
  name.required = true;
  name.value = entry.Label;
  field('Nom', name);
  const targetType = element('select');
  targetType.add(new Option('Fichier ou URL', 'open'));
  targetType.add(new Option('Commande', 'run'));
  targetType.value = entry.Run ? 'run' : 'open';
  const target = element('input');
  target.id = 'shortcut-target';
  target.value = entry.Open;
  const command = element('textarea');
  command.id = 'shortcut-command';
  command.rows = 2;
  command.spellcheck = false;
  command.placeholder = 'programme.exe "argument avec espaces"';
  command.value = formatCommandLine(entry.Run ?? []);
  const originalCommand = command.value;
  command.addEventListener('input', () => command.removeAttribute('aria-invalid'));
  const dir = element('input');
  dir.id = 'shortcut-directory';
  dir.value = entry.Dir;
  if (!folder) {
    field('Type', targetType);
    const openField = field('Cible', target);
    const runFields = [field('Programme et arguments', command), field('Dossier de travail (facultatif)', dir)];
    for (const field of runFields) field.classList.add('property-section');
    function showTarget() {
      const isRun = targetType.value === 'run';
      openField.hidden = isRun;
      for (const field of runFields) field.hidden = !isRun;
      target.required = !isRun;
      command.required = isRun;
    }
    targetType.addEventListener('change', showTarget);
    showTarget();
  }
  const path = selected;
  if (!folder) form.append(runButton(entry, path));
  form.addEventListener('submit', ev => {
    ev.preventDefault();
    const values = { Label: name.value.trim() };
    if (!folder && targetType.value === 'run') {
      try {
        values.Run = entry.Run && command.value === originalCommand ? entry.Run : parseCommandLine(command.value);
        values.Dir = dir.value;
      } catch (error) {
        command.setAttribute('aria-invalid', 'true');
        command.focus();
        status(error.message, true);
        return;
      }
    } else if (!folder) values.Open = target.value;
    update('Edit', ['properties', path, values], path);
  });
  aside.append(element('p', unfinished(entry) ? 'Choisissez la cible de ce raccourci.' : type(entry)), form);
  if (folder) aside.append(folderContents(entry, path));
}

function folderContents(entry, path) {
  const section = element('section', '', 'folder-contents');
  section.append(element('h3', 'Contenu du dossier'));
  if (!entry.Items.length) {
    section.append(element('p', 'Ce dossier est vide.'));
    return section;
  }
  const list = element('ul');
  entry.Items.forEach((child, index) => {
    const row = element('li');
    const childPath = [...path, index];
    if (child.Separator) {
      row.append(element('hr'));
    } else if (child.Items) {
      const folder = element('button', `📁 ${child.Label}`, 'open-subfolder');
      folder.type = 'button';
      folder.onclick = () => {
        if (collapsed.delete(key(path))) render();
        select(childPath);
        selectedRow()?.el.scrollIntoView({ block: 'nearest' });
      };
      row.append(folder);
    } else {
      row.append(element('span', child.Label), runButton(child, childPath));
    }
    list.append(row);
  });
  section.append(list);
  return section;
}

function runButton(entry, path) {
  const run = element('button', 'Run', 'run-shortcut');
  run.type = 'button';
  run.setAttribute('aria-label', `Run : ${entry.Label}`);
  run.title = unfinished(entry) ? 'Ce raccourci n’a pas de cible.' : 'Lancer la cible du brouillon.';
  run.disabled = unfinished(entry);
  if (!run.disabled) run.dataset.runnable = '';
  run.onclick = () => runShortcut(path);
  return run;
}

async function runShortcut(path) {
  if (busy) return;
  busy = true;
  buttons();
  try {
    await call('Run', path);
    status('Raccourci lancé.');
  } catch (error) {
    status(error.message || String(error), true);
  } finally {
    busy = false;
    buttons();
    if (folderFocusPending) revealFolder();
  }
}

async function createNode(action, label) {
  const entry = at(selected);
  const parent = entry.Items ? selected : selected.slice(0, -1);
  const next = [...parent, at(parent).Items.length];
  if (await update('Edit', [action, entry.Separator ? parent : selected, { Label: label }], next)) inlineRename();
}

$('tree').addEventListener('keydown', ev => {
  if (ev.target.matches('input')) return;
  const index = rows.findIndex(row => same(row.path, selected));
  const row = rows[index];
  if (!row) return;
  switch (ev.key) {
    case 'ArrowDown': if (rows[index + 1]) select(rows[index + 1].path); break;
    case 'ArrowUp': if (rows[index - 1]) select(rows[index - 1].path); break;
    case 'ArrowRight':
      if (row.entry.Items && !row.expanded) toggle(row.path);
      else if (row.entry.Items?.length) select([...row.path, 0]);
      break;
    case 'ArrowLeft':
      if (row.expanded) toggle(row.path);
      else if (row.path.length) select(row.path.slice(0, -1));
      break;
    default: return;
  }
  ev.preventDefault();
});

const commands = [
  ['folder', 'Nouveau dossier', 'Ctrl+Maj+N'],
  ['item', 'Nouveau raccourci', 'Ctrl+N'],
  null,
  ['rename', 'Renommer', 'F2'],
  ['duplicate', 'Dupliquer', 'Ctrl+D'],
  ['copy', 'Copier', 'Ctrl+C'],
  ['paste', 'Coller', 'Ctrl+V'],
  null,
  ['delete', 'Supprimer', 'Suppr'],
];
const menu = $('tree-menu');
const selectedRow = () => rows.find(row => same(row.path, selected));

function closeMenu(focus = false) {
  if (menu.hidden) return;
  menu.hidden = true;
  if (focus) selectedRow()?.item.focus();
}

function commandEnabled(action) {
  if (!loaded || busy) return false;
  if (action === 'paste') return state.canPaste;
  if (action === 'folder' || action === 'item') return true;
  return selected.length > 0 && (action !== 'rename' || !at(selected).Separator);
}

async function runCommand(action) {
  if (!commandEnabled(action)) return;
  closeMenu(true);
  if (action === 'copy') {
    await update('Copy', [selected], selected, 'Copié dans le presse-papiers de l’éditeur');
    selectedRow()?.item.focus();
  } else if (action === 'paste') {
    const into = at(selected).Items;
    const parent = into ? selected : selected.slice(0, -1);
    const index = into ? into.length : selected.at(-1) + 1;
    collapsed.clear();
    await update('Paste', [parent, index], [...parent, index]);
    selectedRow()?.item.focus();
  } else {
    treeActions[action]();
  }
}

function showMenu(path, x, y) {
  if (busy || !loaded) return;
  select(path);
  menu.replaceChildren();
  for (const command of commands) {
    if (!command) {
      const separator = element('hr');
      separator.setAttribute('role', 'separator');
      menu.append(separator);
      continue;
    }
    const [action, label, shortcut] = command;
    const item = element('button', label);
    item.type = 'button';
    item.setAttribute('role', 'menuitem');
    item.append(element('kbd', shortcut));
    item.disabled = !commandEnabled(action);
    item.onclick = () => runCommand(action);
    menu.append(item);
  }
  menu.hidden = false;
  menu.style.left = `${Math.max(0, Math.min(x, window.innerWidth - menu.offsetWidth - 4))}px`;
  menu.style.top = `${Math.max(0, Math.min(y, window.innerHeight - menu.offsetHeight - 4))}px`;
  menu.querySelector('button:not(:disabled)')?.focus();
}

$('tree-pane').addEventListener('contextmenu', ev => {
  if (ev.target.closest('input')) return;
  ev.preventDefault();
  showMenu([], ev.clientX, ev.clientY);
});
document.addEventListener('pointerdown', ev => {
  if (!menu.contains(ev.target)) closeMenu();
});
$('tree-pane').addEventListener('scroll', () => closeMenu(true));
menu.addEventListener('keydown', ev => {
  if (ev.key === 'Escape' || ev.key === 'Tab') {
    closeMenu(true);
    if (ev.key === 'Escape') ev.preventDefault();
    return;
  }
  if (!['ArrowDown', 'ArrowUp', 'Home', 'End'].includes(ev.key)) return;
  ev.preventDefault();
  const items = [...menu.querySelectorAll('button:not(:disabled)')];
  const current = items.indexOf(document.activeElement);
  const step = ev.key === 'ArrowDown' ? 1 : -1;
  const next = ev.key === 'Home' ? 0 : ev.key === 'End' ? items.length - 1 : (current + step + items.length) % items.length;
  items[next]?.focus();
});

document.addEventListener('keydown', ev => {
  if (document.querySelector('dialog[open]') || ev.target.closest('input, textarea, select')) return;
  const treeFocus = ev.target.closest('#tree, #tree-menu');
  const key = ev.key.toLowerCase();
  if (treeFocus && (key === 'contextmenu' || ev.shiftKey && key === 'f10')) {
    ev.preventDefault();
    const bounds = selectedRow()?.el.getBoundingClientRect();
    if (bounds) showMenu(selected, bounds.left + 20, bounds.bottom);
    return;
  }
  let action;
  if (key === 'f2') action = 'rename';
  if (ev.ctrlKey && !ev.altKey && key === 'n') action = ev.shiftKey ? 'folder' : 'item';
  if (treeFocus && key === 'delete') action = 'delete';
  if (treeFocus && ev.ctrlKey && !ev.shiftKey && !ev.altKey) action ||= ({ c: 'copy', d: 'duplicate', v: 'paste' })[key];
  if (!action) return;
  ev.preventDefault();
  runCommand(action);
});

function ask(title, message, action) {
  const dialog = $('confirm-dialog');
  $('confirm-title').textContent = title;
  $('confirm-message').textContent = message;
  $('confirm-action').textContent = title;
  dialog.returnValue = 'cancel';
  dialog.addEventListener('close', function () {
    if (dialog.returnValue === 'confirm') action();
  }, { once: true });
  dialog.showModal();
}

async function editStructure(action, path, next) {
  collapsed.clear();
  await update('Edit', [action, path, {}], next);
  rows.find(row => same(row.path, selected))?.item.focus();
}

const treeActions = {
  folder: () => createNode('folder', 'Nouveau dossier'),
  item: () => createNode('item', 'Nouveau raccourci'),
  rename: inlineRename,
  duplicate: () => editStructure('duplicate', selected, [...selected.slice(0, -1), selected.at(-1) + 1]),
  delete: () => {
    const path = selected;
    const entry = at(path);
    const name = entry.Separator ? 'ce séparateur' : `« ${entry.Label} »`;
    const children = entry.Items?.length ? ' et tout son contenu' : '';
    ask('Supprimer', `Retirer ${name}${children} du brouillon ? Aucun fichier cible ne sera supprimé.`, () => {
      const parent = path.slice(0, -1);
      const length = at(parent).Items.length;
      const next = length > 1 ? [...parent, Math.min(path.at(-1), length - 2)] : parent;
      editStructure('delete', path, next);
    });
  },
};
$('reload').onclick = () => {
  if (state.dirty) ask('Recharger', 'Abandonner le brouillon et relire le fichier ?', () => update('Reload', [], []));
  else update('Reload', [], []);
};
$('save').onclick = () => update('Save', [], selected, 'Enregistré · menu rechargé');
$('open').onclick = async () => {
  try {
    await call('Open');
  } catch (error) {
    status(error.message || String(error), true);
  }
};
for (const [button, method] of Object.entries({
  'minimize-window': 'Minimise', 'maximize-window': 'ToggleMaximise', 'close-window': 'Close',
})) {
  $(button).onclick = async () => {
    try {
      await globalThis.wails.Window[method]();
    } catch (error) {
      status(error.message || String(error), true);
    }
  };
}
globalThis.wails.Events.On('traymark:reveal-folder', () => {
  folderFocusPending = true;
  revealFolder();
});
update('Reload', [], []);
