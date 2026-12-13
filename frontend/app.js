const icons = {
  book: '<path d="M2 6c4.4 0 7.5 1.9 10 4.8C14.3 8.7 17.7 7 22 7v12c-4.2 0-7.3 1-10 2.7C9.5 20.1 6.3 19 2 19zM12 11v10"/><path fill="currentColor" stroke="none" d="M13 0q.6 4 4.6 4.6Q13.6 5.2 13 9q-.6-3.8-4.5-4.4Q12.4 4 13 0Z"/>',
  library: '<path d="M4 4v16M8 4v16M13 6v14m3-16 5 15" stroke-width="2.2"/>',
  settings: '<circle cx="12" cy="12" r="3.2"/><path d="m9 4 .5-2h5l.5 2 2.5 1.5 2-.5 2.4 4.2-1.5 1.4v2.8l1.5 1.4-2.4 4.2-2-.5L15 20l-.5 2h-5L9 20l-2.5-1.5-2 .5-2.4-4.2 1.5-1.4v-2.8L2.1 9.2 4.5 5l2 .5Z"/>',
  star: '<path fill="currentColor" stroke="none" d="M10 1c1.2 7 2.7 9.3 9 11-6.3 1.6-7.8 4-9 11C8.7 16 7.2 13.6 1 12c6.2-1.7 7.7-4 9-11Zm9 0c.4 2.9 1.1 3.6 4 4-2.9.5-3.6 1.1-4 4-.5-2.9-1.1-3.5-4-4 2.9-.4 3.5-1.1 4-4Z"/>',
  history: '<path d="M3 5v5h5M3.3 10a9 9 0 1 1 1.3 7M12 7v5l3 2"/>',
  left: '<path d="m15 6-6 6 6 6"/>',
  right: '<path d="m9 6 6 6-6 6"/>',
  down: '<path d="m6 9 6 6 6-6"/>',
  sort: '<path d="M4 5h10M4 11h7M4 17h4M17 9v11m-4-4 4 4 4-4"/>',
  check: '<path d="m5 12 5 5 9-10"/>',
  search: '<circle cx="10.5" cy="10.5" r="5.5"/><path d="m15 15 4.5 4.5"/>',
  plus: '<path d="M12 5v14M5 12h14"/>',
  folder: '<path d="M3 7a2 2 0 0 1 2-2h4l2 2h8a2 2 0 0 1 2 2v8a2 2 0 0 1-2 2H5a2 2 0 0 1-2-2Z"/><path d="M3 10h18"/>',
  gamepad: '<path d="M7 8h10a3.6 3.6 0 0 1 3.5 3l1 4.5a2.6 2.6 0 0 1-4.3 2.4L15 16H9l-2.2 1.9a2.6 2.6 0 0 1-4.3-2.4l1-4.5A3.6 3.6 0 0 1 7 8Z"/><path d="M8 10.5v4m-2-2h4m6-1h.01m2 2h.01"/>',
  edit: '<path d="m14.6 5.4 4 4M4 20l4.6-.9L20 7.7a2 2 0 0 0 0-2.8l-.9-.9a2 2 0 0 0-2.8 0L4.9 15.4 4 20Z"/>',
  clock: '<circle cx="12" cy="12" r="8"/><path d="M12 8v4l2.5 2"/>',
  play: '<path fill="currentColor" stroke="none" d="M8 5.6a1 1 0 0 1 1.6-.8l9 6.4a1 1 0 0 1 0 1.6l-9 6.4A1 1 0 0 1 8 18.4V5.6Z"/>',
  running: '<path d="M5 10v4m5-9v14m5-12v10m5-7v4" stroke-width="2.4"/>',
  close: '<path d="m6 6 12 12M18 6 6 18"/>',
  info: '<circle cx="12" cy="12" r="9"/><path d="M12 11v5m0-8h.01"/>',
};

function insertIcons(root) {
  for (const target of root.querySelectorAll('[data-icon]')) {
    setIcon(target, target.dataset.icon);
  }
}

function setIcon(target, name) {
  target.dataset.icon = name;
  target.innerHTML = `<svg viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">${icons[name]}</svg>`;
}

const byId = (id) => document.getElementById(id);
const api = window.go?.main?.App;
const dateFormat = new Intl.DateTimeFormat('zh-CN', {
  year: 'numeric', month: '2-digit', day: '2-digit', hour: '2-digit', minute: '2-digit', hour12: false,
});
const shortDate = new Intl.DateTimeFormat('zh-CN', { month: '2-digit', day: '2-digit' });
const nameOrder = new Intl.Collator('zh-CN', { numeric: true });
const search = byId('search');
const addButton = byId('add-game');
const emptyAction = byId('empty-action');
const settingsButton = byId('open-settings');
const grid = byId('game-grid');
const template = byId('game-template');
const editDialog = byId('edit-dialog');
const spotlight = byId('spotlight');
const featureTitle = byId('feature-title');
const featureLaunch = byId('feature-launch');
const markers = byId('markers');
const sort = byId('sort');
const motion = window.matchMedia('(prefers-reduced-motion: reduce)');
const tones = ['gold', 'lilac', 'blue'];
const backgrounds = [...spotlight.querySelectorAll('.scenery img')];
const artStage = byId('art-stage');
const artPreview = byId('art-preview');
const chooseArt = byId('choose-art');
const restoreArt = byId('restore-art');
const settingsDialog = byId('settings-dialog');
const nameInput = byId('name-input');
const exeInput = byId('exe-input');
const browseExe = byId('browse-exe');
const exeMissing = byId('exe-missing');
const wineInput = byId('wine-input');
const launching = new Set();
let library;
let request = 0;
let importing = false;
let editingId;
let draft;
let drag;
let imageRequest = 0;
let selectedId;
let visibleGames = [];
let toastTimer;

insertIcons(document);
insertIcons(template.content);

function picture(game) {
  const name = game.artwork || game.defaultArtwork;
  return name ? new URL('artwork/' + encodeURIComponent(name), document.baseURI).href : '';
}

function position(game) {
  return `${50 + (game.artworkX || 0)}% ${30 + (game.artworkY || 0)}%`;
}

// Decode the next image offscreen. A slow earlier request must never win
// when the user holds an arrow key or changes the search quickly.
async function showBackdrop(game) {
  const version = ++imageRequest;
  const src = picture(game);
  const current = backgrounds.find((img) => img.classList.contains('visible'));
  if (!src) {
    current?.classList.remove('visible');
    return;
  }
  const target = current?.src === src ? current : backgrounds.find((img) => img !== current);
  target.style.objectPosition = position(game);
  if (target === current) return;
  target.src = src;
  try {
    await target.decode();
    if (version !== imageRequest) return;
    current?.classList.remove('visible');
    target.classList.add('visible');
  } catch {
    if (version === imageRequest) current?.classList.remove('visible');
  }
}

function notify(message, persistent = false) {
  clearTimeout(toastTimer);
  byId('toast-text').textContent = message;
  byId('toast').hidden = false;
  if (!persistent) toastTimer = setTimeout(hideToast, 3500);
}

function hideToast() {
  byId('toast').hidden = true;
}

function errorText(error) {
  return error instanceof Error ? error.message : String(error);
}

function formatTime(seconds) {
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor(seconds / 60) % 60;
  if (hours) return minutes ? `${hours} 小时 ${minutes} 分钟` : `${hours} 小时`;
  if (minutes) return `${minutes} 分钟`;
  return seconds ? `${seconds} 秒` : '0 分钟';
}

function playSeconds(game, now) {
  const elapsed = game.startedAt ? Math.max(0, Math.floor((now - Date.parse(game.startedAt)) / 1000)) : 0;
  return game.playSeconds + elapsed;
}

function compactTime(seconds) {
  const hours = Math.floor(seconds / 3600);
  const minutes = Math.floor(seconds / 60) % 60;
  if (hours && minutes) return `${hours}小时${minutes}分`;
  return formatTime(seconds);
}

function renderTime() {
  const now = Date.now();
  const totals = new Map(library.games.map((game) => [game.id, playSeconds(game, now)]));
  const total = [...totals.values()].reduce((sum, seconds) => sum + seconds, 0);
  byId('total-time').textContent = formatTime(total);
  if (totals.has(selectedId)) {
    byId('feature-time').textContent = `游玩 ${formatTime(totals.get(selectedId))}`;
  }
  for (const card of grid.children) {
    const time = card.querySelector('.playtime');
    const seconds = totals.get(card.dataset.id);
    time.textContent = compactTime(seconds);
    time.title = `游玩时长 ${formatTime(seconds)}`;
  }
}

function fileName(path) {
  return path.slice(Math.max(path.lastIndexOf('/'), path.lastIndexOf('\\')) + 1);
}

function setLaunchState(button, game) {
  const state = game.startedAt ? 'running' : launching.has(game.id) ? 'launching' : 'ready';
  const label = { running: '正在运行', launching: '正在启动', ready: '启动游戏' }[state];
  button.dataset.state = state;
  button.disabled = state !== 'ready';
  button.title = `${label} · ${game.name}`;
  button.setAttribute('aria-label', button.title);
  setIcon(button.querySelector('[data-icon]'), state === 'running' ? 'running' : 'play');
  if (button === featureLaunch) button.querySelector('.launch-label').textContent = label;
}

function createCard(game, index) {
  const card = template.content.firstElementChild.cloneNode(true);
  card.dataset.id = game.id;
  card.dataset.scene = game.tone;
  const select = card.querySelector('.card-select');
  select.addEventListener('click', () => selectGame(index));
  const cover = card.querySelector('.cover-image');
  const src = picture(game);
  if (src) {
    cover.style.objectPosition = position(game);
    cover.addEventListener('error', () => { cover.hidden = true; }, { once: true });
    cover.src = src;
    cover.hidden = false;
  }
  if (game.icon?.startsWith('data:image/png;base64,')) {
    const slot = card.querySelector('.game-icon');
    const fallback = slot.firstElementChild;
    const img = new Image();
    img.alt = '';
    img.addEventListener('error', () => slot.replaceChildren(fallback), { once: true });
    img.src = game.icon;
    slot.replaceChildren(img);
  }
  const heading = card.querySelector('.game-title');
  heading.textContent = game.name;
  heading.title = `${game.name}\n${game.path}`;
  const last = card.querySelector('.last-launch');
  last.textContent = game.lastLaunched ? shortDate.format(new Date(game.lastLaunched)) : '未启动';
  last.title = game.lastLaunched ? `最后启动 ${dateFormat.format(new Date(game.lastLaunched))}` : '从未启动';
  const launch = card.querySelector('.card-launch');
  setLaunchState(launch, game);
  launch.addEventListener('click', () => {
    selectGame(index);
    launchGame(game);
  });
  const edit = card.querySelector('.rename');
  edit.setAttribute('aria-label', `编辑游戏 ${game.name}`);
  edit.addEventListener('click', () => openEditor(game));
  return card;
}

function renderPager() {
  byId('pager').hidden = visibleGames.length < 2;
  markers.replaceChildren();
  if (visibleGames.length > 7) return;
  visibleGames.forEach((game, index) => {
    const marker = document.createElement('button');
    marker.title = game.name;
    marker.setAttribute('aria-label', `切换到 ${game.name}`);
    marker.addEventListener('click', () => selectGame(index));
    markers.append(marker);
  });
}

function selectedGame() {
  return visibleGames.find((game) => game.id === selectedId);
}

function selectGame(index, direction, reveal = true) {
  const game = visibleGames[index];
  if (!game) return;
  const previousIndex = visibleGames.findIndex((item) => item.id === selectedId);
  const changed = selectedId && selectedId !== game.id;
  selectedId = game.id;
  spotlight.dataset.scene = game.tone;
  showBackdrop(game);
  featureTitle.textContent = featureTitle.title = game.name;
  featureTitle.classList.toggle('long', [...game.name].length > 8);
  byId('feature-status').textContent = game.startedAt ? '正在运行' : game.lastLaunched ? '继续游玩' : '开始游玩';
  byId('feature-date').textContent = game.lastLaunched
    ? `上次启动 ${dateFormat.format(new Date(game.lastLaunched))}` : '从未启动';
  byId('feature-time').textContent = `游玩 ${formatTime(playSeconds(game, Date.now()))}`;
  setLaunchState(featureLaunch, game);
  if (visibleGames.length > 7) {
    markers.textContent = `${index + 1} / ${visibleGames.length}`;
  } else {
    Array.from(markers.children).forEach((marker, i) => marker.setAttribute('aria-current', String(i === index)));
  }

  Array.from(grid.children).forEach((card, i) => {
    card.classList.toggle('selected', i === index);
    card.querySelector('.card-select').setAttribute('aria-pressed', String(i === index));
  });
  if (reveal) grid.children[index].scrollIntoView({ block: 'nearest', behavior: motion.matches ? 'auto' : 'smooth' });

  if (changed && !motion.matches) {
    const step = direction ?? (index < previousIndex ? -1 : 1);
    const details = byId('feature-details');
    for (const animation of details.getAnimations()) animation.cancel();
    details.animate([
      { opacity: 0, transform: `translateX(${step * 24}px)` },
      { opacity: 1, transform: 'translateX(0)' },
    ], { duration: 390, easing: 'cubic-bezier(.2,.7,.2,1)' });
  }
}

function stepGame(direction) {
  if (visibleGames.length < 2) return;
  const current = visibleGames.findIndex((game) => game.id === selectedId);
  const next = (current + direction + visibleGames.length) % visibleGames.length;
  selectGame(next, direction);
}

function renderLibrary() {
  if (!library) return;
  const { games } = library;
  const query = search.value.trim().toLocaleLowerCase();
  visibleGames = games.filter((game) => [game.name, fileName(game.path)].some((value) => value.toLocaleLowerCase().includes(query)));
  const now = Date.now();
  const byTitle = (a, b) => nameOrder.compare(a.name, b.name);
  switch (sort.value) {
    case 'added':
      visibleGames.reverse();
      break;
    case 'title':
      visibleGames.sort(byTitle);
      break;
    case 'time':
      visibleGames.sort((a, b) => playSeconds(b, now) - playSeconds(a, now) || byTitle(a, b));
      break;
    default:
      visibleGames.sort((a, b) => (Date.parse(b.lastLaunched) || 0) - (Date.parse(a.lastLaunched) || 0) || byTitle(a, b));
  }

  const hasMatches = visibleGames.length > 0;
  byId('game-count').textContent = query ? `${visibleGames.length} / ${games.length}` : games.length;
  search.disabled = !games.length;
  sort.disabled = !games.length;
  settingsButton.hidden = library.windows;
  document.documentElement.classList.toggle('windows', library.windows);
  byId('search-shortcut').textContent = library.windows ? 'Ctrl K' : '⌘ K';
  addButton.title = library.windows ? '添加游戏 (Ctrl+O)' : '添加游戏 (⌘O)';
  grid.replaceChildren(...visibleGames.map(createCard));
  grid.hidden = !hasMatches;
  byId('empty').hidden = hasMatches;
  byId('feature-meta').hidden = !hasMatches;
  byId('feature-actions').hidden = !hasMatches;
  byId('intro').hidden = hasMatches;
  renderPager();
  if (hasMatches) {
    const current = visibleGames.findIndex((game) => game.id === selectedId);
    selectGame(Math.max(0, current), undefined, false);
  } else {
    featureTitle.classList.remove('long');
    featureTitle.textContent = featureTitle.title = '我的游戏库';
    byId('feature-status').textContent = 'Galunch';
    byId('intro').textContent = games.length ? '搜索游戏名称或 EXE 文件名' : '从第一款喜爱的游戏开始。';
    byId('empty-title').textContent = games.length ? '未找到匹配的游戏' : '还没有添加游戏';
    byId('empty-description').textContent = games.length ? '试试其他名称或关键词。' : '选择游戏主程序，可一次添加多个 EXE 文件。';
    emptyAction.textContent = games.length ? '清空搜索' : '选择 EXE 文件';
  }
  addButton.disabled = emptyAction.disabled = importing;
  renderTime();
}

async function refreshLibrary() {
  const current = ++request;
  try {
    const result = await api.GetLibrary();
    if (current === request) {
      result.games.forEach((game, i) => { game.tone = tones[i % tones.length]; });
      library = result;
      renderLibrary();
    }
  } catch (error) {
    if (current !== request) return;
    if (!library) {
      byId('intro').textContent = errorText(error);
    } else {
      notify(errorText(error), true);
    }
  }
}

async function importGames() {
  if (importing || !library) return;
  importing = true;
  addButton.disabled = emptyAction.disabled = true;
  try {
    const { added, duplicates, skipped } = await api.PickGames();
    const messages = [];
    if (added) {
      search.value = '';
      messages.push(`已添加 ${added} 款游戏`);
      await refreshLibrary();
    }
    if (duplicates) messages.push(`${duplicates} 款游戏已在库中`);
    if (skipped?.length) messages.push(`无法添加 ${skipped.join('、')}`);
    if (messages.length) notify(messages.join(' · '), Boolean(skipped?.length));
  } catch (error) {
    notify(errorText(error), true);
  } finally {
    importing = false;
    addButton.disabled = emptyAction.disabled = false;
  }
}

async function launchGame(game) {
  if (!game || game.startedAt || launching.has(game.id)) return;
  launching.add(game.id);
  setLaunchState(featureLaunch, game);
  const index = visibleGames.indexOf(game);
  setLaunchState(grid.children[index].querySelector('.card-launch'), game);
  try {
    const warning = await api.LaunchGame(game.id);
    if (warning) notify(warning, true);
  } catch (error) {
    const available = await api.GamePathAvailable(game.id).catch(() => true);
    if (!available && !document.querySelector('dialog[open]')) {
      openEditor(game, true);
    } else {
      notify(errorText(error), true);
    }
  } finally {
    launching.delete(game.id);
    await refreshLibrary();
  }
}

function setFormError(id, message = '') {
  const field = byId(id);
  field.textContent = message;
  field.hidden = !message;
}

function showExePath(path) {
  exeInput.value = exeInput.title = path;
  exeInput.scrollLeft = exeInput.scrollWidth;
}

function openEditor(game, missing = false) {
  if (!game) return;
  editingId = game.id;
  nameInput.value = game.name;
  exeMissing.hidden = !missing;
  editDialog.dataset.scene = game.tone;
  draft = {
    artwork: game.artwork || '', defaultArtwork: game.defaultArtwork,
    artworkX: game.artworkX || 0, artworkY: game.artworkY || 0,
  };
  artStage.style.aspectRatio = String(spotlight.clientWidth / spotlight.clientHeight);
  renderPreview();
  setFormError('edit-error');
  editDialog.showModal();
  showExePath(game.path);
  if (missing) {
    browseExe.focus();
  } else {
    nameInput.select();
    const active = draft;
    api.GamePathAvailable(game.id).then((available) => {
      if (draft === active && exeInput.value === game.path) exeMissing.hidden = available;
    }).catch(() => {});
  }
}

exeInput.addEventListener('input', () => {
  exeInput.title = exeInput.value;
  exeMissing.hidden = true;
  setFormError('edit-error');
});

browseExe.addEventListener('click', async () => {
  const active = draft;
  browseExe.disabled = true;
  try {
    const path = await api.PickGameExecutable(exeInput.value);
    if (!path || draft !== active) return;
    showExePath(path);
    exeMissing.hidden = true;
    setFormError('edit-error');
  } catch (error) {
    if (draft === active) setFormError('edit-error', errorText(error));
  } finally {
    browseExe.disabled = false;
  }
});

function renderPreview() {
  const src = picture(draft);
  artPreview.hidden = !src;
  byId('art-placeholder').hidden = Boolean(src);
  if (src) {
    artPreview.src = src;
    artPreview.style.objectPosition = position(draft);
    artStage.tabIndex = 0;
  } else {
    artPreview.removeAttribute('src');
    artStage.removeAttribute('tabindex');
  }
  restoreArt.disabled = !draft.artwork && !draft.artworkX && !draft.artworkY;
  const formats = library.windows ? '支持 JPG、PNG 和 WebP。' : '支持 JPG、PNG、WebP 和 HEIC。';
  byId('art-hint').textContent = src ? '拖动图片调整位置，保存后会同步更新封面和背景。' : formats;
}

chooseArt.addEventListener('click', async () => {
  const active = draft;
  chooseArt.disabled = true;
  setFormError('edit-error');
  try {
    const artwork = await api.PickArtwork();
    if (!artwork || draft !== active) return;
    Object.assign(draft, { artwork, artworkX: 0, artworkY: 20 });
    renderPreview();
  } catch (error) {
    setFormError('edit-error', errorText(error));
  } finally {
    chooseArt.disabled = false;
  }
});

restoreArt.addEventListener('click', () => {
  Object.assign(draft, { artwork: '', artworkX: 0, artworkY: 0 });
  setFormError('edit-error');
  renderPreview();
});

function movePreview(x, y) {
  draft.artworkX = Math.round(Math.max(-50, Math.min(50, x)));
  draft.artworkY = Math.round(Math.max(-30, Math.min(70, y)));
  artPreview.style.objectPosition = position(draft);
  restoreArt.disabled = !draft.artwork && !draft.artworkX && !draft.artworkY;
}

artStage.addEventListener('pointerdown', (event) => {
  if (event.button !== 0 || artPreview.hidden || !artPreview.naturalWidth) return;
  const { clientWidth: w, clientHeight: h, naturalWidth, naturalHeight } = artPreview;
  const scale = Math.max(w / naturalWidth, h / naturalHeight);
  drag = {
    left: event.clientX, top: event.clientY, x: draft.artworkX, y: draft.artworkY,
    overflowX: naturalWidth * scale - w, overflowY: naturalHeight * scale - h,
  };
  artStage.setPointerCapture(event.pointerId);
});
artStage.addEventListener('pointermove', (event) => {
  if (!drag || !artStage.hasPointerCapture(event.pointerId)) return;
  movePreview(
    drag.x - (drag.overflowX > 1 ? (event.clientX - drag.left) * 100 / drag.overflowX : 0),
    drag.y - (drag.overflowY > 1 ? (event.clientY - drag.top) * 100 / drag.overflowY : 0),
  );
});
artStage.addEventListener('lostpointercapture', () => { drag = null; });
artStage.addEventListener('keydown', (event) => {
  const step = { ArrowLeft: [3, 0], ArrowRight: [-3, 0], ArrowUp: [0, 3], ArrowDown: [0, -3] }[event.key];
  if (!step || artPreview.hidden) return;
  event.preventDefault();
  movePreview(draft.artworkX + step[0], draft.artworkY + step[1]);
});
editDialog.addEventListener('close', () => {
  draft = drag = null;
  artPreview.removeAttribute('src');
  api.DiscardArtwork();
});

async function openSettings() {
  await refreshLibrary();
  if (!library || settingsDialog.open) return;
  wineInput.value = library.winePath;
  byId('settings-status').textContent = library.foundWine ? `找到 Wine · ${library.foundWine}` : '未找到 Wine，请先安装或选择已有的可执行文件。';
  setFormError('settings-error');
  settingsDialog.showModal();
}

async function submit(form, errorId, save) {
  const submitButton = form.querySelector('[type="submit"]');
  if (submitButton.disabled) return;
  submitButton.disabled = true;
  setFormError(errorId);
  try {
    await save();
    form.closest('dialog').close();
    await refreshLibrary();
  } catch (error) {
    setFormError(errorId, errorText(error));
  } finally {
    submitButton.disabled = false;
  }
}

function updateResults() {
  renderLibrary();
  byId('shelf').scrollTop = 0;
}

search.addEventListener('input', updateResults);
sort.addEventListener('change', updateResults);
byId('previous').addEventListener('click', () => stepGame(-1));
byId('next').addEventListener('click', () => stepGame(1));
byId('feature-edit').addEventListener('click', () => openEditor(selectedGame()));
featureLaunch.addEventListener('click', () => launchGame(selectedGame()));
addButton.addEventListener('click', importGames);
emptyAction.addEventListener('click', () => {
  if (!library.games.length) return importGames();
  search.value = '';
  updateResults();
  search.focus();
});
settingsButton.addEventListener('click', openSettings);
byId('close-toast').addEventListener('click', hideToast);

for (const button of document.querySelectorAll('.dismiss')) {
  button.addEventListener('click', () => button.closest('dialog').close());
}
byId('edit-form').addEventListener('submit', (event) => {
  event.preventDefault();
  if (chooseArt.disabled || browseExe.disabled) return;
  submit(event.currentTarget, 'edit-error', () => api.EditGame(editingId, nameInput.value, exeInput.value,
    draft.artwork, draft.artworkX, draft.artworkY));
});
byId('settings-form').addEventListener('submit', (event) => {
  event.preventDefault();
  submit(event.currentTarget, 'settings-error', () => api.SetWinePath(wineInput.value));
});
byId('browse-wine').addEventListener('click', async (event) => {
  const button = event.currentTarget;
  button.disabled = true;
  try {
    const path = await api.PickWine();
    if (path) wineInput.value = path;
  } catch (error) {
    setFormError('settings-error', errorText(error));
  } finally {
    button.disabled = false;
  }
});
document.addEventListener('keydown', (event) => {
  if (!library || event.altKey || event.shiftKey || document.querySelector('dialog[open]')) return;
  if (library.windows ? event.metaKey : event.ctrlKey) return;
  const shortcut = library.windows ? event.ctrlKey : event.metaKey;
  if (!shortcut) {
    if (event.target.closest('input, select, textarea, [contenteditable]')) return;
    if (event.key === 'ArrowLeft' || event.key === 'ArrowRight') {
      event.preventDefault();
      stepGame(event.key === 'ArrowLeft' ? -1 : 1);
      if (event.target.closest('.game-card')) {
        grid.querySelector('.selected .card-select')?.focus({ preventScroll: true });
      }
    }
    return;
  }
  const key = event.key.toLowerCase();
  if (key === 'o') {
    event.preventDefault();
    importGames();
  } else if (key === 'k' && !search.disabled) {
    event.preventDefault();
    search.focus();
    search.select();
  }
});

if (api) {
  window.runtime.EventsOn('library:changed', (message) => {
    if (message) notify(message, true);
    refreshLibrary();
  });
  refreshLibrary();
  setInterval(() => {
    if (library?.games.some((game) => game.startedAt)) renderTime();
  }, 1000);
} else {
  byId('intro').textContent = '请从 Galunch 应用打开';
}
