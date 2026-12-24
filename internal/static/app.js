'use strict';
/* LeadHelper frontend: пастельная тема, иконки, полная модель данных. */

/* ============================ Константы ============================ */
const DEFAULT_SCOPE_ITEMS = [
  'Написать/поправить UT',
  'Локально проверить работоспособность',
  'Написать/поправить ИТ'
];
const DEFAULT_DOD_ITEMS = [
  'Реализация проверена и соответствует постановке',
  'Дополнен swagger',
  'UT написаны/поправлены и успешно проходят',
  'Новые методы задокументированы',
  'Работоспособность проверена локально',
  'Добавленный код проходит по codestyle-у и linter-у',
  'Получено минимум 2 approve-а от команды разработки'
];
const DEFAULT_INFO_ITEMS = [
  'Основная постановка находится в корневой задаче'
];
const TASK_TYPES = ['IDEV', 'Requirement', 'BUG', 'Task', 'Story'];
const LINK_TYPES = [
  { value: 'depends', label: 'Depends on' },
  { value: 'contained', label: 'Contained in' }
];
const REF_LABELS = ['Statement', 'Specification', 'Document', 'Repository', 'Task', 'Other'];
const EXTERNAL_LINK_TYPES = [
  { value: '', label: '— тип связи —' },
  { value: 'depends', label: 'Зависит от' },
  { value: 'after', label: 'Должна быть сделана после' },
  { value: 'before', label: 'Должна быть сделана до' },
  { value: 'duplicate', label: 'Дубликат' },
  { value: 'relates', label: 'Связано' }
];
const TABS = [
  { id: 'main', icon: '🏠', label: 'Проект' },
  { id: 'repos', icon: '🗄️', label: 'Репозитории' },
  { id: 'decomps', icon: '🧩', label: 'Декомпозиции' },
  { id: 'branches', icon: '🌿', label: 'Ветки' },
  { id: 'labels', icon: '🏷️', label: 'Метки' },
  { id: 'notes', icon: '📝', label: 'Заметки' },
  { id: 'releases', icon: '🚀', label: 'Релизы' },
  { id: 'files', icon: '📁', label: 'Файлы' },
  { id: 'settings', icon: '⚙️', label: 'Настройки' }
];

/* ============================ Состояние ============================ */
const state = {
  user: null,
  projects: [],
  repos: [],
  projectId: null,
  repoReturnProject: null,
  projectRepos: [],
  branches: [],
  labels: [],
  checklists: { scope: [], dod: [], info: [] },
  tab: 'main',
  mainTab: 'projects',
  repoTab: 'branches',
  repoViewId: null,
  decomposition: null,
  tasks: []
};
let modalInstance = null;
let authMode = 'login';
let editingTaskId = null;

/* ============================ Хелперы ============================ */
function el(id) { return document.getElementById(id); }
function val(id) { const n = el(id); return n ? n.value : ''; }
function esc(s) {
  return String(s == null ? '' : s)
    .replace(/&/g, '&amp;').replace(/</g, '&lt;').replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;').replace(/'/g, '&#39;');
}

async function api(path, opts) {
  opts = opts || {};
  const headers = Object.assign({ 'Accept': 'application/json' }, opts.headers || {});
  let body = opts.body;
  if (body !== undefined && !(body instanceof FormData) && typeof body !== 'string') {
    headers['Content-Type'] = 'application/json';
    body = JSON.stringify(body);
  }
  const res = await fetch('/api' + path, {
    method: opts.method || 'GET', headers, body, credentials: 'same-origin'
  });
  if (!res.ok) {
    let msg = 'Ошибка запроса (' + res.status + ')';
    try { const d = await res.json(); if (d && d.error) msg = d.error; } catch (_) {}
    const err = new Error(msg); err.status = res.status; throw err;
  }
  if (res.status === 204) return null;
  const ctype = res.headers.get('Content-Type') || '';
  if (ctype.indexOf('application/json') >= 0) return res.json();
  return res.text();
}

function toast(msg, isError) {
  const wrap = el('toasts'); if (!wrap) return;
  const box = document.createElement('div');
  box.className = 'toast-soft' + (isError ? ' toast-err' : '');
  box.textContent = msg;
  wrap.appendChild(box);
  setTimeout(() => { box.classList.add('out'); setTimeout(() => box.remove(), 350); }, 3200);
}

function fmtDate(v) {
  if (!v) return '—';
  const d = new Date(v); if (isNaN(d)) return '—';
  return d.toLocaleDateString('ru-RU');
}
function isoDate(v) {
  if (!v) return '';
  const d = new Date(v); if (isNaN(d)) return '';
  return d.toISOString().slice(0, 10);
}
function typeBadge(type) {
  const t = String(type || 'Task');
  let cls = 'badge-soft';
  if (t === 'IDEV') cls = 'badge-soft-blue';
  else if (t === 'Requirement') cls = 'badge-soft-green';
  else if (t === 'BUG') cls = 'badge-soft-rose';
  else if (t === 'Task') cls = 'badge-soft-amber';
  return '<span class="' + cls + '">' + esc(t) + '</span>';
}
function projectName(id) { const p = state.projects.find(p => p.id === id); return p ? p.name : 'проект #' + id; }
function repoName(id) { const r = state.repos.find(r => r.id === id); return r ? r.name : 'репозиторий #' + id; }
function repoNames(ids) { return (ids || []).map(repoName).join(', '); }
function labelNames(ids) {
  return (ids || []).map(id => { const l = state.labels.find(l => l.id === id); return l ? l.name : 'метка #' + id; }).join(', ');
}
function branchName(id) { if (!id) return ''; const b = state.branches.find(b => b.id === id); return b ? b.name : 'ветка #' + id; }
function taskTitle(id) { const t = state.tasks.find(t => t.id === id); return t ? t.title : 'задача #' + id; }

async function downloadFile(path) {
  const res = await fetch('/api' + path, { credentials: 'same-origin' });
  if (!res.ok) {
    let msg = 'Ошибка экспорта (' + res.status + ')';
    try { const d = await res.json(); if (d && d.error) msg = d.error; } catch (_) {}
    throw new Error(msg);
  }
  let filename = 'export';
  const cd = res.headers.get('Content-Disposition') || '';
  const m = cd.match(/filename="?([^"]+)"?/);
  if (m) filename = m[1];
  const blob = await res.blob();
  const url = URL.createObjectURL(blob);
  const a = document.createElement('a');
  a.href = url; a.download = filename;
  document.body.appendChild(a); a.click(); a.remove();
  setTimeout(() => URL.revokeObjectURL(url), 1000);
}

function openModal(title, bodyHtml, footerHtml) {
  el('modal-title').textContent = title;
  el('modal-body').innerHTML = bodyHtml;
  el('modal-footer').innerHTML = footerHtml || '';
  const node = el('modal');
  if (!modalInstance) modalInstance = new bootstrap.Modal(node);
  modalInstance.show();
}
function closeModal() { if (modalInstance) modalInstance.hide(); }
function setTopbar(title) {
  el('topbar-title').textContent = title || 'LeadHelper';
  el('topbar-login').textContent = state.user ? state.user.login : '';
}

/* ============================ Авторизация ============================ */
function showAuth() {
  el('auth-view').classList.remove('d-none');
  el('app-view').classList.add('d-none');
  el('auth-error').textContent = '';
}
function setAuthMode(mode) {
  authMode = mode;
  el('tab-login').classList.toggle('active', mode === 'login');
  el('tab-register').classList.toggle('active', mode === 'register');
  el('auth-submit').textContent = mode === 'login' ? 'Войти' : 'Зарегистрироваться';
  el('auth-error').textContent = '';
}
async function submitAuth(ev) {
  ev.preventDefault();
  const login = val('auth-login').trim();
  const password = val('auth-password');
  const remember = el('auth-remember').checked;
  el('auth-error').textContent = '';
  try {
    const path = authMode === 'login' ? '/user/login' : '/user/register';
    const data = await api(path, { method: 'POST', body: { login, password, remember } });
    state.user = data.user;
    await enterApp();
  } catch (err) {
    el('auth-error').textContent = err.message;
  }
}
async function boot() {
  try {
    state.user = await api('/user/me');
    await enterApp();
    const m = location.hash.match(/^#\/task\/(\d+)$/);
    if (m) await renderTaskPage(parseInt(m[1], 10));
  } catch (_) { showAuth(); }
}
async function enterApp() {
  el('auth-view').classList.add('d-none');
  el('app-view').classList.remove('d-none');
  state.projects = await api('/projects');
  state.repos = await api('/repositories');
  state.projectId = null;
  state.repoReturnProject = null;
  state.repoViewId = null;
  state.decomposition = null;
  state.tab = 'main';
  state.mainTab = 'projects';
  state.repoTab = 'branches';
  renderSidebar();
  await render();
}
async function logout() {
  try { await api('/user/logout', { method: 'POST' }); } catch (_) {}
  state.user = null;
  showAuth();
}

/* ============================ Сайдбар ============================ */
function renderSidebar() {
  const nav = el('sidebar-nav');
  const footer = el('sidebar-footer');
  if (state.repoViewId !== null) {
    nav.innerHTML =
      '<button class="nav-item-btn" data-tab="back">← Назад</button>' +
      '<button class="nav-item-btn' + (state.repoTab === 'branches' ? ' active' : '') + '" data-tab="repo-branches">🌿 Ветки</button>' +
      '<button class="nav-item-btn' + (state.repoTab === 'notes' ? ' active' : '') + '" data-tab="repo-notes">📝 Заметки</button>';
  } else if (state.projectId === null) {
    nav.innerHTML =
      '<button class="nav-item-btn' + (state.mainTab === 'projects' ? ' active' : '') + '" data-tab="main-projects">Проекты</button>' +
      '<button class="nav-item-btn' + (state.mainTab === 'repos' ? ' active' : '') + '" data-tab="main-repos">Репозитории</button>';
  } else {
    nav.innerHTML = TABS.map(t =>
      '<button class="nav-item-btn' + (state.tab === t.id ? ' active' : '') + '" data-tab="' + t.id + '">' +
      t.icon + ' ' + esc(t.label) + '</button>').join('');
  }
  footer.innerHTML = state.user
    ? '<span class="muted small">Вы: ' + esc(state.user.login) + '</span>' : '';
}
function bindSidebar() {
  el('sidebar-nav').addEventListener('click', ev => {
    const btn = ev.target.closest('[data-tab]');
    if (!btn) return;
    const tab = btn.dataset.tab;
    if (tab === 'back') { repoBack(); return; }
    if (tab === 'repo-branches' || tab === 'repo-notes') {
      state.repoTab = tab === 'repo-notes' ? 'notes' : 'branches';
      renderSidebar();
      render().catch(err => toast(err.message, true));
      return;
    }
    if (tab === 'main-projects' || tab === 'main-repos') {
      state.mainTab = tab === 'main-repos' ? 'repos' : 'projects';
      renderSidebar();
      render().catch(err => toast(err.message, true));
      return;
    }
    state.tab = tab;
    state.decomposition = null;
    renderSidebar();
    render().catch(err => toast(err.message, true));
  });
}

/* ============================ Навигация ============================ */
async function selectProject(pid) {
  state.projectId = pid;
  state.repoViewId = null;
  state.decomposition = null;
  state.tab = 'main';
  await loadProjectData();
  renderSidebar();
  await render();
}
async function loadProjectData() {
  const pid = state.projectId;
  state.projectRepos = await api('/projects/' + pid + '/repositories');
  state.branches = await api('/projects/' + pid + '/branches');
  state.labels = await api('/projects/' + pid + '/labels');
  await loadChecklistItems(pid);
}
async function backToProjects() {
  state.projectId = null;
  state.repoViewId = null;
  state.repoReturnProject = null;
  state.decomposition = null;
  state.tab = 'main';
  renderSidebar();
  await render();
}
async function openRepo(id) {
  state.repoReturnProject = state.projectId;
  state.repoViewId = id;
  state.repoTab = 'branches';
  renderSidebar();
  await render();
}
async function repoBack() {
  const back = state.repoReturnProject;
  state.repoViewId = null;
  state.repoReturnProject = null;
  if (back) {
    state.projectId = back;
    state.tab = 'repos';
    await loadProjectData();
    renderSidebar();
    await render();
  } else {
    await backToProjects();
  }
}

/* ============================ Диспетчер render ============================ */
async function render() {
  const content = el('content');
  try {
    if (state.repoViewId !== null) { await renderRepoDetail(content); return; }
    if (state.projectId === null) { await renderMain(content); return; }
    switch (state.tab) {
      case 'repos': await renderProjectRepos(content); break;
      case 'decomps': await renderDecomps(content); break;
      case 'branches': await renderBranches(content); break;
      case 'labels': await renderLabels(content); break;
      case 'notes': await renderNotes(content); break;
      case 'releases': await renderReleases(content); break;
      case 'files': await renderFiles(content); break;
      case 'settings': await renderSettings(content); break;
      default: await renderProjectMain(content);
    }
  } catch (err) { toast(err.message, true); }
}

/* ============================ Главный экран ============================ */
function pageHead(title, btnsHtml) {
  return '<div class="page-head"><h4>' + esc(title) + '</h4><div>' + (btnsHtml || '') + '</div></div>';
}
function listItemHtml(title, sub, actionsHtml, act, id) {
  const clickable = act ? ' clickable' : '';
  const attrs = act ? ' data-act="' + act + '"' + (id != null ? ' data-id="' + id + '"' : '') : '';
  return '<div class="list-item' + clickable + '"' + attrs + '>' +
    '<div class="item-title">' + title + '</div>' +
    '<div class="item-sub">' + sub + '</div>' +
    (actionsHtml ? '<div class="item-actions">' + actionsHtml + '</div>' : '') +
    '</div>';
}
async function renderMain(content) {
  if (state.mainTab === 'repos') {
    setTopbar('Репозитории');
    const reposHtml = state.repos.length
      ? state.repos.map(r =>
          '<div class="list-item clickable" data-act="open-repo" data-id="' + r.id + '">' +
          '<div class="item-title">' + esc(r.name) + '</div>' +
          '<div class="item-sub">' + esc(r.description || '') +
          (r.link ? ' · <a href="' + esc(r.link) + '" target="_blank">ссылка</a>' : '') +
          (r.project_ids && r.project_ids.length
            ? ' · ' + r.project_ids.map(projectName).join(', ')
            : ' · вне проектов') +
          '</div>' +
          '<div class="item-actions">' +
          '<button class="btn btn-sm btn-outline-secondary" data-act="edit-repo" data-id="' + r.id + '">✏️</button> ' +
          '<button class="btn btn-sm btn-outline-danger" data-act="del-repo" data-id="' + r.id + '">🗑️</button>' +
          '</div></div>').join('')
      : '<div class="muted">Репозиториев пока нет.</div>';
    content.innerHTML =
      pageHead('Репозитории',
        '<button class="btn btn-sm btn-primary" data-act="new-repo">＋ Репозиторий</button>') +
      '<div class="card-soft">' + reposHtml + '</div>';
    return;
  }
  setTopbar('Проекты');
  const projectsHtml = state.projects.length
    ? state.projects.map(p =>
        '<div class="list-item clickable" data-act="open-project" data-id="' + p.id + '">' +
        '<div class="item-title">' + esc(p.name) + '</div>' +
        '<div class="item-sub">' + esc(p.description || '') + '</div>' +
        '<div class="item-actions">' +
        '<button class="btn btn-sm btn-outline-secondary" data-act="edit-project" data-id="' + p.id + '">✏️</button> ' +
        '<button class="btn btn-sm btn-outline-danger" data-act="del-project" data-id="' + p.id + '">🗑️</button>' +
        '</div></div>').join('')
    : '<div class="muted">Проектов пока нет.</div>';
  content.innerHTML =
    pageHead('Проекты',
      '<button class="btn btn-sm btn-primary" data-act="new-project">＋ Проект</button>') +
    '<div class="card-soft">' + projectsHtml + '</div>';
}

/* ============================ Репозиторий: деталь ============================ */
async function renderRepoDetail(content) {
  const rid = state.repoViewId;
  const repo = await api('/repositories/' + rid);
  setTopbar('Репозиторий: ' + repo.name);
  const projIds = repo.project_ids || [];
  const infoCard =
    '<div class="card-soft mb-3"><p class="mb-1">' + esc(repo.description || '') + '</p>' +
    (repo.link ? '<p class="mb-1"><a href="' + esc(repo.link) + '" target="_blank">' + esc(repo.link) + '</a></p>' : '') +
    '<p class="mb-0 muted small">Проекты: ' + (projIds.length ? projIds.map(projectName).join(', ') : 'вне проектов') + '</p></div>';
  if (state.repoTab === 'notes') {
    const notes = await api('/repositories/' + rid + '/notes');
    const noteHtml = notes.length
      ? notes.map(n => listItemHtml(esc(n.title), esc(n.content || ''), '', 'edit-repo-note', n.id)).join('')
      : '<div class="muted">Заметок нет.</div>';
    content.innerHTML =
      pageHead('Заметки репозитория',
        '<button class="btn btn-sm btn-primary me-2" data-act="new-repo-note" data-id="' + rid + '">＋ Заметка</button>' +
        '<button class="btn btn-sm btn-outline-success" data-act="export-repo-notes" data-id="' + rid + '">⬇️ Экспорт в MD</button>') +
      infoCard +
      '<div class="card-soft">' + noteHtml + '</div>';
    return;
  }
  const branches = await api('/repositories/' + rid + '/branches');
  const branchHtml = branches.length
    ? branches.map(b => listItemHtml(
        esc(b.name),
        esc(b.purpose || '') + (b.link ? ' · <a href="' + esc(b.link) + '" target="_blank">ссылка</a>' : ''),
        '<button class="btn btn-sm btn-outline-secondary" data-act="edit-branch" data-id="' + b.id + '">✏️</button> ' +
        '<button class="btn btn-sm btn-outline-danger" data-act="del-branch" data-id="' + b.id + '">🗑️</button>',
        'edit-branch', b.id
      )).join('')
    : '<div class="muted">Веток нет.</div>';
  content.innerHTML =
    pageHead('Ветки репозитория',
      '<button class="btn btn-sm btn-primary" data-act="new-branch" data-id="' + rid + '">＋ Ветка</button>') +
    infoCard +
    '<div class="card-soft">' + branchHtml + '</div>';
}

/* ============================ Репозитории проекта ============================ */
async function renderProjectRepos(content) {
  setTopbar(projectName(state.projectId) + ' — Репозитории');
  const list = state.projectRepos.length
    ? state.projectRepos.map(r => listItemHtml(
        esc(r.name),
        esc(r.description || '') + (r.link ? ' · <a href="' + esc(r.link) + '" target="_blank">ссылка</a>' : ''),
        '<button class="btn btn-sm btn-outline-secondary" data-act="edit-repo" data-id="' + r.id + '">✏️</button> ' +
        '<button class="btn btn-sm btn-outline-danger" data-act="del-repo" data-id="' + r.id + '">🗑️</button>',
        'open-repo', r.id
      )).join('')
    : '<div class="muted">У проекта нет репозиториев.</div>';
  content.innerHTML = pageHead('Репозитории проекта',
    '<button class="btn btn-sm btn-primary" data-act="new-repo">＋ Репозиторий</button>') +
    '<div class="card-soft">' + list + '</div>';
}

function projectCheckboxes(selectedIds) {
  return state.projects.map(p =>
    '<div class="form-check"><input class="form-check-input" type="checkbox" id="rf-proj-' + p.id + '" value="' + p.id + '"' +
    ((selectedIds || []).indexOf(p.id) >= 0 ? ' checked' : '') +
    '><label class="form-check-label" for="rf-proj-' + p.id + '">' + esc(p.name) + '</label></div>').join('');
}
function repoForm(repo, presetProjectId) {
  const isEdit = !!repo;
  const sel = isEdit ? repo.project_ids : (presetProjectId ? [presetProjectId] : []);
  openModal(isEdit ? 'Изменить репозиторий' : 'Новый репозиторий',
    '<div class="mb-2"><label class="form-label">Название</label>' +
    '<input class="form-control" id="rf-name" value="' + esc(isEdit ? repo.name : '') + '"></div>' +
    '<div class="mb-2"><label class="form-label">Описание</label>' +
    '<textarea class="form-control" id="rf-desc" rows="2">' + esc(isEdit ? repo.description : '') + '</textarea></div>' +
    '<div class="mb-2"><label class="form-label">Ссылка</label>' +
    '<input class="form-control" id="rf-link" value="' + esc(isEdit ? repo.link : '') + '"></div>' +
    '<div class="mb-2"><label class="form-label">Проекты</label>' + projectCheckboxes(sel) + '</div>',
    '<button class="btn btn-secondary" data-bs-dismiss="modal">Отмена</button>' +
    '<button class="btn btn-primary" id="rf-save">Сохранить</button>');
  el('rf-save').addEventListener('click', async () => {
    const name = val('rf-name').trim();
    if (!name) { toast('Укажите название', true); return; }
    const projectIds = Array.from(document.querySelectorAll('#modal input[id^="rf-proj-"]:checked'))
      .map(c => parseInt(c.value, 10));
    const body = { name, description: val('rf-desc'), link: val('rf-link'), project_ids: projectIds };
    try {
      if (isEdit) await api('/repositories/' + repo.id, { method: 'PUT', body });
      else await api('/repositories', { method: 'POST', body });
      closeModal();
      state.repos = await api('/repositories');
      if (state.projectId) state.projectRepos = await api('/projects/' + state.projectId + '/repositories');
      toast(isEdit ? 'Репозиторий обновлён' : 'Репозиторий создан');
      await render();
    } catch (err) { toast(err.message, true); }
  });
}
async function deleteRepo(id) {
  if (!confirm('Удалить репозиторий?')) return;
  try {
    await api('/repositories/' + id, { method: 'DELETE' });
    state.repos = await api('/repositories');
    if (state.projectId) state.projectRepos = await api('/projects/' + state.projectId + '/repositories');
    if (state.repoViewId === id) { await repoBack(); return; }
    toast('Репозиторий удалён');
    await render();
  } catch (err) { toast(err.message, true); }
}

/* ============================ Ветки ============================ */
async function renderBranches(content) {
  setTopbar(projectName(state.projectId) + ' — Ветки');
  const list = state.branches.length
    ? state.branches.map(b => listItemHtml(
        esc(b.name),
        'репозиторий: ' + esc(repoName(b.repository_id)) + ' · ' + esc(b.purpose || '') +
        (b.link ? ' · <a href="' + esc(b.link) + '" target="_blank">ссылка</a>' : ''),
        '<button class="btn btn-sm btn-outline-secondary" data-act="edit-branch" data-id="' + b.id + '">✏️</button> ' +
        '<button class="btn btn-sm btn-outline-danger" data-act="del-branch" data-id="' + b.id + '">🗑️</button>',
        'edit-branch', b.id
      )).join('')
    : '<div class="muted">Веток нет.</div>';
  content.innerHTML = pageHead('Ветки',
    '<button class="btn btn-sm btn-primary" data-act="new-branch">＋ Ветка</button>') +
    '<div class="card-soft">' + list + '</div>';
}
function repoSelectOptions(selectedRepoId) {
  return state.repos.map(r =>
    '<option value="' + r.id + '"' + (r.id === selectedRepoId ? ' selected' : '') + '>' + esc(r.name) + '</option>').join('');
}
function branchForm(branch, presetRepoId) {
  const isEdit = !!branch;
  if (!isEdit && !presetRepoId && state.projectId) {
    const pr = (state.repos || []).find(r => (r.project_ids || []).indexOf(state.projectId) >= 0);
    if (pr) presetRepoId = pr.id;
  }
  openModal(isEdit ? 'Изменить ветку' : 'Новая ветка',
    '<div class="mb-2"><label class="form-label">Репозиторий</label>' +
    '<select class="form-select" id="bf-repo">' + repoSelectOptions(isEdit ? branch.repository_id : presetRepoId) + '</select></div>' +
    '<div class="mb-2"><label class="form-label">Название</label>' +
    '<input class="form-control" id="bf-name" value="' + esc(isEdit ? branch.name : '') + '"></div>' +
    '<div class="mb-2"><label class="form-label">Назначение</label>' +
    '<textarea class="form-control" id="bf-purpose" rows="2">' + esc(isEdit ? branch.purpose : '') + '</textarea></div>' +
    '<div class="mb-2"><label class="form-label">Ссылка</label>' +
    '<input class="form-control" id="bf-link" value="' + esc(isEdit ? branch.link : '') + '"></div>',
    '<button class="btn btn-secondary" data-bs-dismiss="modal">Отмена</button>' +
    '<button class="btn btn-primary" id="bf-save">Сохранить</button>');
  el('bf-save').addEventListener('click', async () => {
    const name = val('bf-name').trim();
    if (!name) { toast('Укажите название', true); return; }
    const repoId = parseInt(val('bf-repo'), 10);
    if (!repoId) { toast('Выберите репозиторий', true); return; }
    const body = { name, purpose: val('bf-purpose'), link: val('bf-link'), repository_id: repoId };
    try {
      if (isEdit) await api('/branches/' + branch.id, { method: 'PUT', body });
      else await api('/repositories/' + repoId + '/branches', { method: 'POST', body });
      closeModal();
      state.branches = await api('/projects/' + state.projectId + '/branches');
      toast(isEdit ? 'Ветка обновлена' : 'Ветка создана');
      await render();
    } catch (err) { toast(err.message, true); }
  });
}
async function deleteBranch(id) {
  if (!confirm('Удалить ветку?')) return;
  try {
    await api('/branches/' + id, { method: 'DELETE' });
    state.branches = await api('/projects/' + state.projectId + '/branches');
    toast('Ветка удалена');
    await render();
  } catch (err) { toast(err.message, true); }
}

/* ============================ Главная проекта ============================ */
async function renderProjectMain(content) {
  const p = state.projects.find(p => p.id === state.projectId);
  setTopbar(p ? p.name : 'Проект');
  content.innerHTML =
    pageHead(esc(p ? p.name : 'Проект'),
      '<button class="btn btn-sm btn-outline-secondary" data-act="edit-project" data-id="' + state.projectId + '">✏️ Изменить</button>') +
    '<div class="card-soft"><p class="mb-0">' + esc(p ? p.description || '' : '') + '</p></div>';
}
function projectForm(project) {
  const isEdit = !!project;
  const selRepoIds = isEdit ? (state.repos || []).filter(r => (r.project_ids || []).indexOf(project.id) >= 0).map(r => r.id) : [];
  const repoOpts = (state.repos || []).map(r =>
    '<option value="' + r.id + '"' + (selRepoIds.indexOf(r.id) >= 0 ? ' selected' : '') + '>' + esc(r.name) + '</option>').join('');
  openModal(isEdit ? 'Изменить проект' : 'Новый проект',
    '<div class="mb-2"><label class="form-label">Название</label>' +
    '<input class="form-control" id="pf-name" value="' + esc(isEdit ? project.name : '') + '"></div>' +
    '<div class="mb-2"><label class="form-label">Описание</label>' +
    '<textarea class="form-control" id="pf-desc" rows="3">' + esc(isEdit ? project.description : '') + '</textarea></div>' +
    '<div class="mb-2"><label class="form-label">Jira-проект (ключ)</label><input class="form-control" id="pf-jirakey" value="' + esc(isEdit ? project.jira_project_key || '' : '') + '" placeholder="например IGR"></div>' +
    '<div class="mb-2"><label class="form-label">Репозитории</label>' +
    '<select class="form-select" id="pf-repos" multiple size="4">' + repoOpts + '</select>' +
    '<div class="form-text">Выберите существующие репозитории (Ctrl — несколько).</div></div>',
    '<button class="btn btn-secondary" data-bs-dismiss="modal">Отмена</button>' +
    '<button class="btn btn-primary" id="pf-save">Сохранить</button>');
  el('pf-save').addEventListener('click', async () => {
    const name = val('pf-name').trim();
    if (!name) { toast('Укажите название', true); return; }
    const repositoryIds = Array.from(document.querySelectorAll('#pf-repos option:checked')).map(o => parseInt(o.value, 10));
    const body = { name, description: val('pf-desc'), jira_project_key: val('pf-jirakey').trim(), repository_ids: repositoryIds };
    try {
      if (isEdit) await api('/projects/' + project.id, { method: 'PUT', body });
      else await api('/projects', { method: 'POST', body });
      closeModal();
      state.projects = await api('/projects');
      state.repos = await api('/repositories');
      toast(isEdit ? 'Проект обновлён' : 'Проект создан');
      await render();
    } catch (err) { toast(err.message, true); }
  });
}
async function deleteProject(id) {
  if (!confirm('Удалить проект?')) return;
  try {
    await api('/projects/' + id, { method: 'DELETE' });
    state.projects = await api('/projects');
    if (state.projectId === id) await backToProjects();
    toast('Проект удалён');
    await render();
  } catch (err) { toast(err.message, true); }
}

/* ============================ Декомпозиции ============================ */
async function renderDecomps(content) {
  setTopbar(projectName(state.projectId) + ' — Декомпозиции');
  if (state.decomposition) { await renderDecompositionView(content); return; }
  const decomps = await api('/projects/' + state.projectId + '/decompositions');
  const list = decomps.length
    ? decomps.map(d =>
        '<div class="list-item clickable" data-act="open-decomp" data-id="' + d.id + '">' +
        '<div class="item-title">' + esc(d.title) + '</div>' +
        '<div class="item-sub">' + esc(d.description || '') + '</div>' +
        '<div class="item-actions">' +
        '<button class="btn btn-sm btn-outline-secondary" data-act="edit-decomp" data-id="' + d.id + '">✏️</button> ' +
        '<button class="btn btn-sm btn-outline-danger" data-act="del-decomp" data-id="' + d.id + '">🗑️</button>' +
        '</div></div>').join('')
    : '<div class="muted">Декомпозиций нет.</div>';
  content.innerHTML = pageHead('Декомпозиции',
    '<button class="btn btn-sm btn-primary" data-act="new-decomp">＋ Декомпозиция</button>') +
    '<div class="card-soft">' + list + '</div>';
}
function decompForm(decomp) {
  const isEdit = !!decomp;
  openModal(isEdit ? 'Изменить декомпозицию' : 'Новая декомпозиция',
    '<div class="mb-2"><label class="form-label">Название</label>' +
    '<input class="form-control" id="df-title" value="' + esc(isEdit ? decomp.title : '') + '"></div>' +
    '<div class="mb-2"><label class="form-label">Описание</label>' +
    '<textarea class="form-control" id="df-desc" rows="3">' + esc(isEdit ? decomp.description : '') + '</textarea></div>',
    '<button class="btn btn-secondary" data-bs-dismiss="modal">Отмена</button>' +
    '<button class="btn btn-primary" id="df-save">Сохранить</button>');
  el('df-save').addEventListener('click', async () => {
    const title = val('df-title').trim();
    if (!title) { toast('Укажите название', true); return; }
    const body = { title, description: val('df-desc') };
    try {
      if (isEdit) await api('/projects/' + state.projectId + '/decompositions/' + decomp.id, { method: 'PUT', body });
      else await api('/projects/' + state.projectId + '/decompositions', { method: 'POST', body });
      closeModal();
      toast(isEdit ? 'Декомпозиция обновлена' : 'Декомпозиция создана');
      await render();
    } catch (err) { toast(err.message, true); }
  });
}
async function deleteDecomposition(id) {
  if (!confirm('Удалить декомпозицию?')) return;
  try {
    await api('/projects/' + state.projectId + '/decompositions/' + id, { method: 'DELETE' });
    if (state.decomposition && state.decomposition.id === id) state.decomposition = null;
    toast('Декомпозиция удалена');
    await render();
  } catch (err) { toast(err.message, true); }
}
async function openDecomposition(did) {
  state.decomposition = await api('/projects/' + state.projectId + '/decompositions/' + did);
  state.tasks = await api('/projects/' + state.projectId + '/decompositions/' + did + '/tasks');
  await render();
}
async function closeDecomposition() {
  state.decomposition = null;
  state.tasks = [];
  await render();
}
function taskItemHtml(t) {
  const meta = [
    typeBadge(t.task_type),
    t.estimate_total != null ? ('оценка: ' + t.estimate_total + ' ч') : '',
    t.start_date ? ('начало: ' + fmtDate(t.start_date)) : '',
    (t.label_ids && t.label_ids.length) ? ('метки: ' + esc(labelNames(t.label_ids))) : '',
    (t.repository_ids && t.repository_ids.length) ? ('репозитории: ' + esc(repoNames(t.repository_ids))) : '',
    t.branch_id ? ('ветка: ' + esc(branchName(t.branch_id))) : ''
  ].filter(Boolean).join(' · ');
  return '<div class="list-item clickable" data-act="open-task" data-id="' + t.id + '">' +
    '<div class="item-title">' + esc(t.title) + '</div>' +
    '<div class="item-sub">' + meta + '</div>' +
    '<div class="item-actions">' +
    '<button class="btn btn-sm btn-outline-secondary me-2" data-act="export-task" data-id="' + t.id + '">⬇️ Файл</button>' +
    '<button class="btn btn-sm btn-outline-secondary" data-act="edit-task" data-id="' + t.id + '">✏️</button> ' +
    '<button class="btn btn-sm btn-outline-danger" data-act="del-task" data-id="' + t.id + '">🗑️</button>' +
    '</div></div>';
}
async function renderDecompositionView(content) {
  const d = state.decomposition;
  setTopbar('Декомпозиция: ' + d.title);
  const tasksHtml = state.tasks.length
    ? state.tasks.map(taskItemHtml).join('')
    : '<div class="muted">Задач нет.</div>';
  const headBtns =
    '<button class="btn btn-sm btn-outline-secondary me-2" data-act="close-decomp">← Все декомпозиции</button>' +
    '<button class="btn btn-sm btn-primary me-2" data-act="new-task">＋ Задача</button>' +
    '<button class="btn btn-sm btn-outline-secondary me-2" data-act="edit-decomp" data-id="' + d.id + '">✏️</button> ' +
    '<button class="btn btn-sm btn-outline-danger me-2" data-act="del-decomp" data-id="' + d.id + '">🗑️</button>' +
    '<button class="btn btn-sm btn-outline-success me-2" data-act="export-csv" data-id="' + d.id + '">⬇️ CSV</button>' +
    '<button class="btn btn-sm btn-warning" data-act="export-jira" data-id="' + d.id + '">📤 В Jira</button>';
  content.innerHTML =
    pageHead(esc(d.title), headBtns) +
    '<div class="card-soft mb-3"><p class="mb-0">' + esc(d.description || '') + '</p></div>' +
    '<div class="card-soft">' + tasksHtml + '</div>';
}
async function exportJira(did) {
  if (!confirm('Отправить декомпозицию в Jira?')) return;
  try {
    const res = await api('/projects/' + state.projectId + '/decompositions/' + did + '/export', { method: 'POST' });
    const keys = (res && res.keys) ? res.keys.join(', ') : '—';
    toast('Отправлено в Jira: ' + keys);
  } catch (err) { toast(err.message, true); }
}

/* ============================ Просмотр задачи ============================ */
function taskDescriptionHtml(t) {
  const refs = (t.refs || []).map(r => {
    const text = r.name || r.label || r.url;
    return '<li>' + (r.url ? '<a href="' + esc(r.url) + '" target="_blank">' + esc(text) + '</a>' : esc(text)) + '</li>';
  }).join('');
  const scopeItems = String(t.scope || '').split('\n').filter(s => s.trim());
  const dodItems = String(t.dod || '').split('\n').filter(s => s.trim());
  const taskLink = id => '<a href="#/task/' + id + '" target="_blank" class="task-link">' + esc(taskTitle(id)) + '</a>';
  const depends = (t.links || []).filter(l => l.link_type === 'depends')
    .map(l => taskLink(l.linked_task_id)).join(', ');
  const contained = (t.links || []).filter(l => l.link_type === 'contained')
    .map(l => taskLink(l.linked_task_id)).join(', ');
  let html = '<div class="task-doc">';
  html += '<p class="task-desc"><b>+*Информация/требования (ОБЯЗАТЕЛЬНО К ОЗНАКОМЛЕНИЮ):*+</b></p><ul>';
  if (t.repository_ids && t.repository_ids.length) {
    html += '<li><b>Репозитории</b>: ' + t.repository_ids.map(id =>
      '<button type="button" class="link-btn" data-act="open-repo" data-id="' + id + '">' + esc(repoName(id)) + '</button>').join(', ') + '</li>';
  }
  if (t.work_area) html += '<li>Место исправления: ' + esc(t.work_area) + '</li>';
  html += refs;
  html += '</ul>';
  html += '<p class="task-desc"><b>+*Описание:*+</b></p><p>' + esc(t.description || '') + '</p>';
  html += '<p class="task-desc"><b>{+}*Действия в рамках текущей задачи*{+}:</b></p><ul>' +
    scopeItems.map(s => '<li>' + esc(s) + '</li>').join('') + '</ul>';
  html += '<p class="task-desc"><b>{+}*DOD*{+}:</b></p><ul>' +
    dodItems.map(s => '<li>' + esc(s) + '</li>').join('') + '</ul>';
  html += '<p class="mb-1"><b>Оценка:</b> work ' + (t.estimate_work || 0) + ' ч + review ' +
    (t.estimate_review || 0) + ' ч = <b>' + (t.estimate_total != null ? t.estimate_total : (t.estimate_work || 0) + (t.estimate_review || 0)) + ' ч</b></p>';
  html += '<p class="mb-1"><b>Даты:</b> начало ' + fmtDate(t.start_date) + (t.end_date ? ' · окончание ' + fmtDate(t.end_date) : '') + '</p>';
  if (depends) html += '<p class="mb-1"><b>Depends on:</b> ' + esc(depends) + '</p>';
  if (contained) html += '<p class="mb-1"><b>Contained in:</b> ' + esc(contained) + '</p>';
  if (t.label_ids && t.label_ids.length) {
    html += '<p class="mb-1"><b>Метки:</b> ' + t.label_ids.map(id =>
      '<button type="button" class="link-btn" data-act="view-label" data-id="' + id + '">' + esc(labelNames([id])) + '</button>').join(', ') + '</p>';
  }
  if (t.branch_id) html += '<p class="mb-0"><b>Ветка:</b> <button type="button" class="link-btn" data-act="view-branch" data-id="' + t.branch_id + '">' + esc(branchName(t.branch_id)) + '</button></p>';
  html += '</div>';
  return html;
}
async function showTask(tid) {
  let t = state.tasks.find(t => t.id === tid);
  if (!t) {
    try { t = await api('/tasks/' + tid); } catch (err) { toast(err.message, true); return; }
  }
  openModal(t.title,
    taskDescriptionHtml(t),
    '<button class="btn btn-secondary" data-bs-dismiss="modal">Закрыть</button>' +
    '<button class="btn btn-outline-secondary" id="tf-export">⬇️ Файл</button>' +
    '<button class="btn btn-outline-secondary" id="tf-edit">✏️ Изменить</button>' +
    '<button class="btn btn-outline-danger" id="tf-del">🗑️ Удалить</button>');
  el('tf-export').addEventListener('click', async () => {
    try { await downloadFile('/tasks/' + t.id + '/export'); toast('Файл задачи скачан'); }
    catch (err) { toast(err.message, true); }
  });
  el('tf-edit').addEventListener('click', () => { closeModal(); taskForm(t); });
  el('tf-del').addEventListener('click', async () => {
    if (!confirm('Удалить задачу?')) return;
    try {
      await api('/tasks/' + t.id, { method: 'DELETE' });
      closeModal();
      state.tasks = await api('/projects/' + state.projectId + '/decompositions/' + state.decomposition.id + '/tasks');
      toast('Задача удалена');
      await render();
    } catch (err) { toast(err.message, true); }
  });
}

/* ============================ Confluence-превью ============================ */
// wikiToHtml конвертирует wiki-разметку описания (как в Confluence/Jira) в HTML:
// +*Заголовок*+ и {+}*Заголовок*{+} -> жирные заголовки секций, * пункт -> список,
// [текст|url] -> ссылка, {+}...{+} -> жирный текст.
function wikiToHtml(wiki) {
  if (!wiki) return '<div class="muted">Пустое описание.</div>';
  const lines = String(wiki).split('\n');
  let html = '';
  let inList = false;
  const closeList = () => { if (inList) { html += '</ul>'; inList = false; } };
  const inline = t => esc(t)
    .replace(/\{\+\}([^{}]*)\{\+\}/g, '<strong>$1</strong>')
    .replace(/\[([^|\]]+)\|([^\]]+)\]/g, (_, text, url) => '<a href="' + esc(url.trim()) + '" target="_blank">' + esc(text) + '</a>')
    .replace(/\[([^\]]+)\]/g, '$1');
  for (const raw of lines) {
    const line = raw.trim();
    if (line === '') { closeList(); continue; }
    if (line.startsWith('* ')) {
      if (!inList) { html += '<ul class="confluence-list">'; inList = true; }
      html += '<li>' + inline(line.slice(2).replace(/;\s*$/, '')) + '</li>';
      continue;
    }
    closeList();
    let m = line.match(/^\+\*(.+)\*\+$/);
    if (m) { html += '<h4 class="confluence-heading">' + inline(m[1]) + '</h4>'; continue; }
    m = line.match(/^\{\+\}\*(.+)\*\{\+\}:?$/);
    if (m) { html += '<h4 class="confluence-heading">' + inline(m[1]) + '</h4>'; continue; }
    html += '<p class="confluence-para">' + inline(line) + '</p>';
  }
  closeList();
  return html;
}

/* ============================ Задача в новой вкладке ============================ */
async function renderTaskPage(tid) {
  const content = el('content');
  let t = null;
  try { t = await api('/tasks/' + tid); } catch (err) { toast(err.message, true); }
  if (!t) {
    setTopbar('Задача');
    content.innerHTML = '<div class="card-soft muted">Задача не найдена.</div>';
    return;
  }
  if (t.project_id && t.project_id !== state.projectId) {
    state.projectId = t.project_id;
    await loadProjectData();
  }
  setTopbar('Задача: ' + t.title);
  content.innerHTML =
    pageHead(esc(t.title),
      '<button class="btn btn-sm btn-primary me-2" id="task-edit">✏️ Редактировать</button>' +
      '<button class="btn btn-sm btn-outline-danger me-2" id="task-del">🗑️ Удалить</button>' +
      '<button class="btn btn-sm btn-outline-secondary" id="task-back">← К проекту</button>') +
    '<div class="card-soft">' + taskDescriptionHtml(t) + '</div>' +
    '<div class="card-soft confluence-preview"><div class="confluence-preview-head">Confluence — предпросмотр описания</div>' +
    '<div id="confluence-body" class="muted">Загрузка…</div></div>';
  try {
    const d = await api('/tasks/' + tid + '/description');
    el('confluence-body').innerHTML = wikiToHtml(d.description || '');
  } catch (err) {
    el('confluence-body').textContent = 'Не удалось загрузить описание: ' + err.message;
  }
  el('task-back').addEventListener('click', () => {
    location.hash = '';
    state.decomposition = null;
    state.tab = 'decomps';
    renderSidebar();
    render().catch(err => toast(err.message, true));
  });
  el('task-edit').addEventListener('click', () => taskForm(t));
  el('task-del').addEventListener('click', async () => {
    if (!confirm('Удалить задачу?')) return;
    try {
      await api('/tasks/' + tid, { method: 'DELETE' });
      toast('Задача удалена');
      location.hash = '';
      state.decomposition = null;
      state.tab = 'decomps';
      renderSidebar();
      await render();
    } catch (err) { toast(err.message, true); }
  });
}

/* ============================ Чек-листы (БД) ============================ */
async function loadChecklistItems(pid, seedIfEmpty) {
  if (seedIfEmpty === undefined) seedIfEmpty = true;
  const items = await api('/projects/' + pid + '/checklist-items');
  state.checklists = { scope: [], dod: [], info: [] };
  (items || []).forEach(it => {
    const arr = it.section === 'dod' ? state.checklists.dod
      : (it.section === 'info' ? state.checklists.info : state.checklists.scope);
    arr.push(it);
  });
  state.checklists.scope.sort((a, b) => a.position - b.position);
  state.checklists.dod.sort((a, b) => a.position - b.position);
  state.checklists.info.sort((a, b) => a.position - b.position);
  if (seedIfEmpty && state.checklists.scope.length === 0 && state.checklists.dod.length === 0 && state.checklists.info.length === 0) {
    await seedChecklistDefaults(pid);
  }
}
async function seedChecklistDefaults(pid) {
  for (const text of DEFAULT_INFO_ITEMS) {
    await api('/projects/' + pid + '/checklist-items', { method: 'POST', body: { section: 'info', text } });
  }
  for (const text of DEFAULT_SCOPE_ITEMS) {
    await api('/projects/' + pid + '/checklist-items', { method: 'POST', body: { section: 'scope', text } });
  }
  for (const text of DEFAULT_DOD_ITEMS) {
    await api('/projects/' + pid + '/checklist-items', { method: 'POST', body: { section: 'dod', text } });
  }
  await loadChecklistItems(pid, false);
}
function findChecklistItem(id) {
  return state.checklists.scope.find(i => i.id === id) || state.checklists.dod.find(i => i.id === id)
    || state.checklists.info.find(i => i.id === id);
}
async function renderSettings(content) {
  setTopbar(projectName(state.projectId) + ' — Настройки');
  content.innerHTML = pageHead('⚙️ Чек-листы',
    '<button class="btn btn-sm btn-outline-danger" data-act="cl-reset">Сбросить к дефолтным</button>') +
    '<div class="row g-3">' +
    '<div class="col-md-4"><div class="card-soft"><h6>Информация/требования</h6>' + checklistSettingsHtml('info', state.checklists.info) + '</div></div>' +
    '<div class="col-md-4"><div class="card-soft"><h6>Действия в рамках текущей задачи</h6>' + checklistSettingsHtml('scope', state.checklists.scope) + '</div></div>' +
    '<div class="col-md-4"><div class="card-soft"><h6>DOD</h6>' + checklistSettingsHtml('dod', state.checklists.dod) + '</div></div>' +
    '</div>';
}
function checklistSettingsHtml(section, items) {
  const list = items.length
    ? items.map(it =>
        '<div class="list-item"><div class="item-title">' + esc(it.text) + '</div>' +
        '<div class="item-actions">' +
        '<button class="btn btn-sm btn-outline-secondary" data-act="cl-edit" data-id="' + it.id + '">✏️</button> ' +
        '<button class="btn btn-sm btn-outline-danger" data-act="cl-del" data-id="' + it.id + '">🗑️</button>' +
        '</div></div>').join('')
    : '<div class="muted">Пунктов нет.</div>';
  return list +
    '<div class="input-group mt-2"><input class="form-control form-control-sm" id="cl-new-' + section + '" placeholder="Новый пункт">' +
    '<button class="btn btn-sm btn-primary" data-act="cl-add" data-section="' + section + '">＋</button></div>';
}
function clEditForm(item) {
  openModal('Изменить пункт',
    '<div class="mb-2"><label class="form-label">Текст</label><input class="form-control" id="cl-text" value="' + esc(item.text) + '"></div>' +
    '<div class="mb-2"><label class="form-label">Позиция</label><input type="number" class="form-control" id="cl-pos" value="' + item.position + '"></div>',
    '<button class="btn btn-secondary" data-bs-dismiss="modal">Отмена</button>' +
    '<button class="btn btn-primary" id="cl-save">Сохранить</button>');
  el('cl-save').addEventListener('click', async () => {
    const text = val('cl-text').trim();
    if (!text) { toast('Пустой текст', true); return; }
    try {
      await api('/checklist-items/' + item.id, { method: 'PUT',
        body: { section: item.section, text, position: parseInt(val('cl-pos'), 10) || 0 } });
      closeModal();
      await loadChecklistItems(state.projectId, false);
      toast('Пункт обновлён');
      await render();
    } catch (err) { toast(err.message, true); }
  });
}

/* ============================ Форма задачи ============================ */
function refRow(r) {
  r = r || {};
  return '<div class="row g-2 mb-2 ref-row">' +
    '<div class="col-4"><input class="form-control form-control-sm ref-name" placeholder="Название" value="' + esc(r.name || '') + '"></div>' +
    '<div class="col-3"><select class="form-select form-select-sm ref-label">' +
    REF_LABELS.map(l => '<option value="' + l + '"' + (r.label === l ? ' selected' : '') + '>' + l + '</option>').join('') +
    '</select></div>' +
    '<div class="col-4"><input class="form-control form-control-sm ref-url" placeholder="URL" value="' + esc(r.url || '') + '"></div>' +
    '<div class="col-1"><button type="button" class="btn btn-sm btn-outline-danger ref-del">✕</button></div>' +
    '</div>';
}
function linkRow(l) {
  l = l || {};
  const others = state.tasks.filter(t => !editingTaskId || t.id !== editingTaskId);
  const sel = l.linked_task_id ? others.find(t => t.id === l.linked_task_id) : null;
  return '<div class="row g-2 mb-2 link-row" data-task-id="' + (sel ? sel.id : '') + '">' +
    '<div class="col-6 task-suggest">' +
    '<input type="text" class="form-control form-control-sm link-task-input" autocomplete="off"' +
    ' placeholder="Задача — введите часть названия"' +
    ' value="' + esc(sel ? sel.title : '') + '">' +
    '<div class="task-suggest-list d-none"></div>' +
    '</div>' +
    '<div class="col-5"><select class="form-select form-select-sm link-type">' +
    LINK_TYPES.map(t => '<option value="' + t.value + '"' + (l.link_type === t.value ? ' selected' : '') + '>' + t.label + '</option>').join('') +
    '</select></div>' +
    '<div class="col-1"><button type="button" class="btn btn-sm btn-outline-danger link-del">✕</button></div>' +
    '</div>';
}
function renderTaskSuggestions(row) {
  const wrap = row.querySelector('.task-suggest');
  const input = wrap.querySelector('.link-task-input');
  const list = wrap.querySelector('.task-suggest-list');
  const q = input.value.trim().toLowerCase();
  const others = state.tasks.filter(t => !editingTaskId || t.id !== editingTaskId);
  const matches = others.filter(t => !q || t.title.toLowerCase().indexOf(q) >= 0).slice(0, 10);
  if (!matches.length) {
    list.innerHTML = '<div class="task-suggest-empty">' + (q ? 'Совпадений нет' : 'Нет задач') + '</div>';
  } else {
    list.innerHTML = matches.map(t =>
      '<button type="button" class="task-suggest-item" data-task-id="' + t.id + '">' +
      '<span class="task-suggest-title">' + esc(t.title) + '</span>' +
      (t.task_type ? '<span class="task-suggest-type">' + esc(t.task_type) + '</span>' : '') +
      '</button>').join('');
  }
  list.classList.remove('d-none');
}
function pickTaskSuggestion(row, id) {
  const t = state.tasks.find(x => x.id === id);
  if (!t) return;
  row.dataset.taskId = String(t.id);
  row.querySelector('.link-task-input').value = t.title;
  row.querySelector('.task-suggest-list').classList.add('d-none');
}
function hideTaskSuggestions(row) {
  row.querySelector('.task-suggest-list').classList.add('d-none');
}
function extraRowHtml(cls, value) {
  return '<div class="input-group input-group-sm extra-row mb-1">' +
    '<input type="text" class="form-control ' + cls + '" value="' + esc(value || '') + '">' +
    '<button type="button" class="btn btn-outline-danger extra-del">✕</button></div>';
}
function extraRowsHtml(lines, cls) {
  return lines.map(s => extraRowHtml(cls, s)).join('');
}

function taskForm(task) {
  const isEdit = !!task;
  editingTaskId = isEdit ? task.id : null;
  const scopeSel = isEdit ? String(task.scope || '').split('\n').filter(s => s.trim()) : [];
  const dodSel = isEdit ? String(task.dod || '').split('\n').filter(s => s.trim()) : [];
  const scopeTexts = state.checklists.scope.map(i => i.text);
  const dodTexts = state.checklists.dod.map(i => i.text);
  // Свободные строки берутся из ответа API (бэкенд заполняет их из описания),
  // иначе при редактировании ручные строки DOD/Действий теряются.
  const extraScope = isEdit ? (task.extra_scope || []) : [];
  const extraDod = isEdit ? (task.extra_dod || []) : [];
  const infoSel = isEdit ? (task.info || []) : [];
  const extraInfo = isEdit ? (task.extra_info || []) : [];
  const extLinkVal = isEdit ? (task.external_link_type || '') : '';
  const repoSel = isEdit ? (task.repository_ids || []) : [];
  const labelSel = isEdit ? (task.label_ids || []) : [];

  const scopeChecks = state.checklists.scope.map(it =>
    '<div class="form-check"><input class="form-check-input cl-scope" type="checkbox" data-text="' + esc(it.text) + '"' +
    (scopeSel.indexOf(it.text) >= 0 ? ' checked' : '') + '><label class="form-check-label">' + esc(it.text) + '</label></div>').join('');
  const dodChecks = state.checklists.dod.map(it =>
    '<div class="form-check"><input class="form-check-input cl-dod" type="checkbox" data-text="' + esc(it.text) + '"' +
    (dodSel.indexOf(it.text) >= 0 ? ' checked' : '') + '><label class="form-check-label">' + esc(it.text) + '</label></div>').join('');
  const infoChecks = state.checklists.info.map(it =>
    '<div class="form-check"><input class="form-check-input cl-info" type="checkbox" data-text="' + esc(it.text) + '"' +
    (infoSel.indexOf(it.text) >= 0 ? ' checked' : '') + '><label class="form-check-label">' + esc(it.text) + '</label></div>').join('');
  const extLinkOpts = EXTERNAL_LINK_TYPES.map(t =>
    '<option value="' + t.value + '"' + (extLinkVal === t.value ? ' selected' : '') + '>' + t.label + '</option>').join('');
  const repoOpts = '<option value="">— нет —</option>' + state.repos.map(r => {
    const inProject = state.projectId !== null && (r.project_ids || []).indexOf(state.projectId) >= 0;
    return '<option value="' + r.id + '"' + (repoSel[0] === r.id ? ' selected' : '') +
      (inProject ? '' : ' disabled') + '>' + esc(r.name) + (inProject ? '' : ' (вне проекта)') + '</option>';
  }).join('');
  const labelOpts = '<option value="">— нет —</option>' + state.labels.map(l =>
    '<option value="' + l.id + '"' + (labelSel[0] === l.id ? ' selected' : '') + '>' + esc(l.name) + '</option>').join('');
  const branchOpts = '<option value="">— нет —</option>' + state.branches.map(b =>
    '<option value="' + b.id + '"' + (isEdit && task.branch_id === b.id ? ' selected' : '') + '>' + esc(b.name) + '</option>').join('');
  const refsHtml = (isEdit && task.refs && task.refs.length) ? task.refs.map(refRow).join('') : refRow(null);
  const linksHtml = (isEdit && task.links && task.links.length) ? task.links.map(linkRow).join('') : '';

  openModal(isEdit ? 'Изменить задачу' : 'Новая задача',
    '<div class="mb-2"><label class="form-label">Название</label><input class="form-control" id="tf-title" value="' + esc(isEdit ? task.title : '') + '"></div>' +
    '<div class="row g-2 mb-2">' +
    '<div class="col"><label class="form-label">Тип</label><select class="form-select" id="tf-type">' +
    TASK_TYPES.map(t => '<option value="' + t + '"' + (isEdit && task.task_type === t ? ' selected' : '') + '>' + t + '</option>').join('') + '</select></div>' +
    '<div class="col"><label class="form-label">Репозиторий</label><select class="form-select" id="tf-repo">' + repoOpts + '</select></div>' +
    '</div>' +
    '<div class="row g-2 mb-2">' +
    '<div class="col"><label class="form-label">Ветка</label><select class="form-select" id="tf-branch">' + branchOpts + '</select></div>' +
    '<div class="col"><label class="form-label">Место исправления</label><input class="form-control" id="tf-workarea" value="' + esc(isEdit ? task.work_area : '') + '"></div>' +
    '<div class="col"><label class="form-label">Номер внешней задачи Jira</label><input class="form-control" id="tf-extkey" value="' + esc(isEdit ? task.external_jira_key || '' : '') + '" placeholder="например IGR-294"></div>' +
    '<div class="col"><label class="form-label">Тип связи с внешней задачей</label><select class="form-select" id="tf-extlink">' + extLinkOpts + '</select></div>' +
    '</div>' +
    '<div class="mb-2"><label class="form-label">Описание</label><textarea class="form-control" id="tf-desc" rows="3">' + esc(isEdit ? task.description : '') + '</textarea></div>' +
    '<div class="row g-2 mb-2">' +
    '<div class="col"><label class="form-label">Estimate work (дн)</label><input type="number" class="form-control" id="tf-ew" value="' + (isEdit ? task.estimate_work || 0 : 0) + '"></div>' +
    '<div class="col"><label class="form-label">Estimate review (дн)</label><input type="number" class="form-control" id="tf-er" value="' + (isEdit ? task.estimate_review || 0 : 0) + '"></div>' +
    '<div class="col"><label class="form-label">Дата начала</label><input type="date" class="form-control" id="tf-start" value="' + isoDate(isEdit ? task.start_date : '') + '"></div>' +
    '<div class="col"><label class="form-label">Дата окончания</label><input type="date" class="form-control" id="tf-end" value="' + isoDate(isEdit ? task.end_date : '') + '"></div>' +
    '</div>' +
    '<div class="mb-2"><label class="form-label">Метка</label><select class="form-select" id="tf-label">' + labelOpts + '</select></div>' +
    '<div class="mb-2"><label class="form-label">Информация/требования (ОБЯЗАТЕЛЬНО К ОЗНАКОМЛЕНИЮ)</label>' + (infoChecks || '<span class="muted small">пусто</span>') +
    '<div id="tf-info-extra" class="mt-1">' + extraRowsHtml(extraInfo, 'info-extra-input') + '</div>' +
    '<button type="button" class="btn btn-sm btn-outline-primary mt-1" id="tf-info-add">＋ строка</button></div>' +
    '<div class="mb-2"><label class="form-label">Действия в рамках текущей задачи</label>' + (scopeChecks || '<span class="muted small">пусто</span>') +
    '<div id="tf-scope-extra" class="mt-1">' + extraRowsHtml(extraScope, 'scope-extra-input') + '</div>' +
    '<button type="button" class="btn btn-sm btn-outline-primary mt-1" id="tf-scope-add">＋ строка</button></div>' +
    '<div class="mb-2"><label class="form-label">DOD</label>' + (dodChecks || '<span class="muted small">пусто</span>') +
    '<div id="tf-dod-extra" class="mt-1">' + extraRowsHtml(extraDod, 'dod-extra-input') + '</div>' +
    '<button type="button" class="btn btn-sm btn-outline-primary mt-1" id="tf-dod-add">＋ строка</button></div>' +
    '<hr><h6>Связанные компоненты задачи</h6><div id="tf-refs">' + refsHtml + '</div>' +
    '<button type="button" class="btn btn-sm btn-outline-primary mb-3" id="tf-ref-add">＋ Связанный компонент</button>' +
    '<hr><h6>Связи задач</h6><div id="tf-links">' + linksHtml + '</div>' +
    '<button type="button" class="btn btn-sm btn-outline-primary" id="tf-link-add">＋ Связь</button>',
    '<button class="btn btn-secondary" data-bs-dismiss="modal">Отмена</button>' +
    '<button class="btn btn-primary" id="tf-save">Сохранить</button>');

  el('tf-ref-add').addEventListener('click', () => {
    el('tf-refs').insertAdjacentHTML('beforeend', refRow(null));
  });
  el('tf-link-add').addEventListener('click', () => {
    el('tf-links').insertAdjacentHTML('beforeend', linkRow(null));
  });
  el('tf-info-add').addEventListener('click', () => {
    el('tf-info-extra').insertAdjacentHTML('beforeend', extraRowHtml('info-extra-input', ''));
  });
  el('tf-scope-add').addEventListener('click', () => {
    el('tf-scope-extra').insertAdjacentHTML('beforeend', extraRowHtml('scope-extra-input', ''));
  });
  el('tf-dod-add').addEventListener('click', () => {
    el('tf-dod-extra').insertAdjacentHTML('beforeend', extraRowHtml('dod-extra-input', ''));
  });
  el('modal-body').addEventListener('click', ev => {
    if (ev.target.closest('.ref-del')) { ev.target.closest('.ref-row').remove(); return; }
    if (ev.target.closest('.extra-del')) { ev.target.closest('.extra-row').remove(); return; }
    if (ev.target.closest('.link-del')) { ev.target.closest('.link-row').remove(); return; }
    const item = ev.target.closest('.task-suggest-item');
    if (item) { pickTaskSuggestion(item.closest('.link-row'), parseInt(item.dataset.taskId, 10)); return; }
    if (!ev.target.closest('.task-suggest')) {
      document.querySelectorAll('#modal .link-row').forEach(r => hideTaskSuggestions(r));
    }
  });
  el('modal-body').addEventListener('input', ev => {
    const input = ev.target.closest('.link-task-input');
    if (!input) return;
    const row = input.closest('.link-row');
    row.dataset.taskId = '';
    renderTaskSuggestions(row);
  });
  el('tf-save').addEventListener('click', saveTask);
}
async function saveTask() {
  const title = val('tf-title').trim();
  if (!title) { toast('Укажите название', true); return; }
  const scopeSelected = Array.from(document.querySelectorAll('#modal .cl-scope:checked')).map(c => c.dataset.text);
  const dodSelected = Array.from(document.querySelectorAll('#modal .cl-dod:checked')).map(c => c.dataset.text);
  const scopeExtra = Array.from(document.querySelectorAll('#modal .scope-extra-input')).map(i => i.value.trim()).filter(Boolean);
  const dodExtra = Array.from(document.querySelectorAll('#modal .dod-extra-input')).map(i => i.value.trim()).filter(Boolean);
  const infoSelected = Array.from(document.querySelectorAll('#modal .cl-info:checked')).map(c => c.dataset.text);
  const infoExtra = Array.from(document.querySelectorAll('#modal .info-extra-input')).map(i => i.value.trim()).filter(Boolean);
  const repoRaw = val('tf-repo');
  const labelRaw = val('tf-label');
  const repositoryIds = repoRaw ? [parseInt(repoRaw, 10)] : [];
  const labelIds = labelRaw ? [parseInt(labelRaw, 10)] : [];
  const branchRaw = val('tf-branch');
  const refs = Array.from(document.querySelectorAll('#modal .ref-row')).map(row => ({
    name: row.querySelector('.ref-name').value.trim(),
    label: row.querySelector('.ref-label').value,
    url: row.querySelector('.ref-url').value.trim()
  })).filter(r => r.url);
  const links = Array.from(document.querySelectorAll('#modal .link-row')).map(row => ({
    linked_task_id: parseInt(row.dataset.taskId || '0', 10) || 0,
    link_type: row.querySelector('.link-type').value
  })).filter(l => l.linked_task_id);
  const startRaw = val('tf-start');
  const endRaw = val('tf-end');
  const body = {
    title,
    task_type: val('tf-type'),
    project_id: state.projectId,
    branch_id: branchRaw ? parseInt(branchRaw, 10) : null,
    repository_ids: repositoryIds,
    label_ids: labelIds,
    description: val('tf-desc'),
    scope: scopeSelected.join('\n'),
    dod: dodSelected.join('\n'),
    extra_scope: scopeExtra,
    extra_dod: dodExtra,
    info: infoSelected,
    extra_info: infoExtra,
    work_area: val('tf-workarea'),
    estimate_work: parseInt(val('tf-ew'), 10) || 0,
    estimate_review: parseInt(val('tf-er'), 10) || 0,
    start_date: startRaw ? startRaw + 'T00:00:00Z' : null,
    end_date: endRaw ? endRaw + 'T00:00:00Z' : null,
    checklist: scopeSelected.concat(dodSelected),
    external_jira_key: val('tf-extkey').trim(),
    external_link_type: val('tf-extlink'),
    refs,
    links
  };
  try {
    if (editingTaskId) await api('/tasks/' + editingTaskId, { method: 'PUT', body });
    else await api('/projects/' + state.projectId + '/decompositions/' + state.decomposition.id + '/tasks', { method: 'POST', body });
    closeModal();
    toast(editingTaskId ? 'Задача обновлена' : 'Задача создана');
    if (editingTaskId && state.decomposition == null) {
      await renderTaskPage(editingTaskId);
      return;
    }
    state.tasks = await api('/projects/' + state.projectId + '/decompositions/' + state.decomposition.id + '/tasks');
    await render();
  } catch (err) { toast(err.message, true); }
}

/* ============================ Заметки ============================ */
async function renderNotes(content) {
  setTopbar(projectName(state.projectId) + ' — Заметки');
  const notes = await api('/projects/' + state.projectId + '/notes');
  const list = notes.length
    ? notes.map(n => listItemHtml(
        esc(n.title),
        esc(n.content || ''),
        '<button class="btn btn-sm btn-outline-secondary me-2" data-act="edit-note" data-id="' + n.id + '">✏️</button> ' +
        '<button class="btn btn-sm btn-outline-danger" data-act="del-note" data-id="' + n.id + '">🗑️</button>',
        'edit-note', n.id
      )).join('')
    : '<div class="muted">Заметок нет.</div>';
  content.innerHTML = pageHead('Заметки',
    '<button class="btn btn-sm btn-primary me-2" data-act="new-note">＋ Заметка</button>' +
    '<button class="btn btn-sm btn-outline-success" data-act="export-notes">⬇️ Экспорт в MD</button>') +
    '<div class="card-soft">' + list + '</div>';
}
function noteForm(note, repoId) {
  const isEdit = !!note;
  const isRepo = !!repoId;
  openModal(isRepo ? 'Новая заметка репозитория' : (isEdit ? 'Изменить заметку' : 'Новая заметка'),
    '<div class="mb-2"><label class="form-label">Заголовок</label>' +
    '<input class="form-control" id="nt-title" value="' + esc(isEdit ? note.title : '') + '"></div>' +
    '<div class="mb-2"><label class="form-label">Содержание</label>' +
    '<textarea class="form-control" id="nt-content" rows="6">' + esc(isEdit ? note.content : '') + '</textarea></div>',
    '<button class="btn btn-secondary" data-bs-dismiss="modal">Отмена</button>' +
    '<button class="btn btn-primary" id="nt-save">Сохранить</button>');
  el('nt-save').addEventListener('click', async () => {
    const title = val('nt-title').trim();
    if (!title) { toast('Укажите заголовок', true); return; }
    const body = { title, content: val('nt-content') };
    try {
      if (isRepo) await api('/repositories/' + repoId + '/notes', { method: 'POST', body });
      else if (isEdit) await api('/projects/' + state.projectId + '/notes/' + note.id, { method: 'PUT', body });
      else await api('/projects/' + state.projectId + '/notes', { method: 'POST', body });
      closeModal();
      toast('Заметка сохранена');
      await render();
    } catch (err) { toast(err.message, true); }
  });
}
async function deleteNote(id) {
  if (!confirm('Удалить заметку?')) return;
  try {
    await api('/projects/' + state.projectId + '/notes/' + id, { method: 'DELETE' });
    toast('Заметка удалена');
    await render();
  } catch (err) { toast(err.message, true); }
}
async function exportProjectNotes() {
  try { await downloadFile('/projects/' + state.projectId + '/notes-export'); toast('Экспорт заметок (MD) скачан'); }
  catch (err) { toast(err.message, true); }
}
async function exportRepoNotes(repoId) {
  try { await downloadFile('/repositories/' + repoId + '/notes-export'); toast('Экспорт заметок репозитория (MD) скачан'); }
  catch (err) { toast(err.message, true); }
}

/* ============================ Метки ============================ */
async function renderLabels(content) {
  setTopbar(projectName(state.projectId) + ' — Метки');
  const list = state.labels.length
    ? state.labels.map(l => listItemHtml(
        esc(l.name),
        esc(l.description || ''),
        '<button class="btn btn-sm btn-outline-secondary me-2" data-act="edit-label" data-id="' + l.id + '">✏️</button> ' +
        '<button class="btn btn-sm btn-outline-danger" data-act="del-label" data-id="' + l.id + '">🗑️</button>',
        'edit-label', l.id
      )).join('')
    : '<div class="muted">Меток нет.</div>';
  content.innerHTML = pageHead('Метки',
    '<button class="btn btn-sm btn-primary" data-act="new-label">＋ Метка</button>') +
    '<div class="card-soft">' + list + '</div>';
}
function labelForm(label) {
  const isEdit = !!label;
  openModal(isEdit ? 'Изменить метку' : 'Новая метка',
    '<div class="mb-2"><label class="form-label">Название</label>' +
    '<input class="form-control" id="lb-name" value="' + esc(isEdit ? label.name : '') + '"></div>' +
    '<div class="mb-2"><label class="form-label">Описание</label>' +
    '<textarea class="form-control" id="lb-desc" rows="2">' + esc(isEdit ? label.description : '') + '</textarea></div>',
    '<button class="btn btn-secondary" data-bs-dismiss="modal">Отмена</button>' +
    '<button class="btn btn-primary" id="lb-save">Сохранить</button>');
  el('lb-save').addEventListener('click', async () => {
    const name = val('lb-name').trim();
    if (!name) { toast('Укажите название', true); return; }
    const body = { name, description: val('lb-desc') };
    try {
      if (isEdit) await api('/projects/' + state.projectId + '/labels/' + label.id, { method: 'PUT', body });
      else await api('/projects/' + state.projectId + '/labels', { method: 'POST', body });
      state.labels = await api('/projects/' + state.projectId + '/labels');
      closeModal();
      toast(isEdit ? 'Метка обновлена' : 'Метка создана');
      await render();
    } catch (err) { toast(err.message, true); }
  });
}
async function deleteLabel(id) {
  if (!confirm('Удалить метку?')) return;
  try {
    await api('/projects/' + state.projectId + '/labels/' + id, { method: 'DELETE' });
    state.labels = await api('/projects/' + state.projectId + '/labels');
    toast('Метка удалена');
    await render();
  } catch (err) { toast(err.message, true); }
}

/* ============================ Релизы ============================ */
async function renderReleases(content) {
  setTopbar(projectName(state.projectId) + ' — Релизы');
  const releases = await api('/projects/' + state.projectId + '/releases');
  const list = releases.length
    ? releases.map(r => listItemHtml(
        esc(r.version),
        esc(r.description || '') + (r.released_at ? ' · ' + fmtDate(r.released_at) : ''),
        '<button class="btn btn-sm btn-outline-secondary me-2" data-act="edit-release" data-id="' + r.id + '">✏️</button> ' +
        '<button class="btn btn-sm btn-outline-danger" data-act="del-release" data-id="' + r.id + '">🗑️</button>',
        'edit-release', r.id
      )).join('')
    : '<div class="muted">Релизов нет.</div>';
  content.innerHTML = pageHead('Релизы',
    '<button class="btn btn-sm btn-primary" data-act="new-release">＋ Релиз</button>') +
    '<div class="card-soft">' + list + '</div>';
}
function releaseForm(release) {
  const isEdit = !!release;
  openModal(isEdit ? 'Изменить релиз' : 'Новый релиз',
    '<div class="mb-2"><label class="form-label">Версия</label>' +
    '<input class="form-control" id="rl-version" value="' + esc(isEdit ? release.version : '') + '"></div>' +
    '<div class="mb-2"><label class="form-label">Описание</label>' +
    '<textarea class="form-control" id="rl-desc" rows="3">' + esc(isEdit ? release.description : '') + '</textarea></div>' +
    '<div class="mb-2"><label class="form-label">Дата релиза</label>' +
    '<input type="date" class="form-control" id="rl-date" value="' + isoDate(isEdit ? release.released_at : '') + '"></div>',
    '<button class="btn btn-secondary" data-bs-dismiss="modal">Отмена</button>' +
    '<button class="btn btn-primary" id="rl-save">Сохранить</button>');
  el('rl-save').addEventListener('click', async () => {
    const version = val('rl-version').trim();
    if (!version) { toast('Укажите версию', true); return; }
    const dateRaw = val('rl-date');
    const body = {
      version,
      description: val('rl-desc'),
      released_at: dateRaw ? dateRaw + 'T00:00:00Z' : null
    };
    try {
      if (isEdit) await api('/projects/' + state.projectId + '/releases/' + release.id, { method: 'PUT', body });
      else await api('/projects/' + state.projectId + '/releases', { method: 'POST', body });
      closeModal();
      toast(isEdit ? 'Релиз обновлён' : 'Релиз создан');
      await render();
    } catch (err) { toast(err.message, true); }
  });
}
async function deleteRelease(id) {
  if (!confirm('Удалить релиз?')) return;
  try {
    await api('/projects/' + state.projectId + '/releases/' + id, { method: 'DELETE' });
    toast('Релиз удалён');
    await render();
  } catch (err) { toast(err.message, true); }
}

/* ============================ Файлы ============================ */
async function renderFiles(content) {
  setTopbar(projectName(state.projectId) + ' — Файлы');
  const files = await api('/projects/' + state.projectId + '/files');
  const list = files.length
    ? files.map(f => listItemHtml(
        esc(f.name),
        (f.decomposition_id ? 'декомпозиция #' + f.decomposition_id + ' · ' : '') + (f.size != null ? Math.round(f.size / 1024) + ' КБ' : ''),
        '<button class="btn btn-sm btn-primary me-2" data-act="download-file" data-id="' + f.id + '">⬇️ Скачать</button>' +
        '<button class="btn btn-sm btn-outline-danger" data-act="del-file" data-id="' + f.id + '">🗑️</button>',
        'download-file', f.id
      )).join('')
    : '<div class="muted">Файлов нет.</div>';
  content.innerHTML = pageHead('Файлы',
    '<button class="btn btn-sm btn-primary" data-act="new-file">＋ Файл</button>') +
    '<div class="card-soft">' + list + '</div>';
}
async function fileForm() {
  const decomps = await api('/projects/' + state.projectId + '/decompositions');
  const decompOpts = '<option value="">— без привязки —</option>' +
    decomps.map(d => '<option value="' + d.id + '">' + esc(d.title) + '</option>').join('');
  openModal('Новый файл',
    '<div class="mb-2"><label class="form-label">Файл</label>' +
    '<input type="file" class="form-control" id="ff-file"></div>' +
    '<div class="mb-2"><label class="form-label">Декомпозиция</label>' +
    '<select class="form-select" id="ff-decomp">' + decompOpts + '</select></div>',
    '<button class="btn btn-secondary" data-bs-dismiss="modal">Отмена</button>' +
    '<button class="btn btn-primary" id="ff-save">Загрузить</button>');
  el('ff-save').addEventListener('click', async () => {
    const input = el('ff-file');
    if (!input || !input.files || !input.files.length) { toast('Выберите файл', true); return; }
    const fd = new FormData();
    fd.append('file', input.files[0]);
    const decompId = val('ff-decomp');
    if (decompId) fd.append('decomposition_id', decompId);
    try {
      await api('/projects/' + state.projectId + '/files', { method: 'POST', body: fd });
      closeModal();
      toast('Файл загружен');
      await render();
    } catch (err) { toast(err.message, true); }
  });
}
async function downloadFileById(id) {
  try { await downloadFile('/projects/' + state.projectId + '/files/' + id + '/download'); }
  catch (err) { toast(err.message, true); }
}
async function deleteFile(id) {
  if (!confirm('Удалить файл?')) return;
  try {
    await api('/projects/' + state.projectId + '/files/' + id, { method: 'DELETE' });
    toast('Файл удалён');
    await render();
  } catch (err) { toast(err.message, true); }
}

/* ============================ Действия (делегирование) ============================ */
async function handleAction(act, id, elm) {
  switch (act) {
    /* --- Проекты --- */
    case 'open-project': await selectProject(id); break;
    case 'new-project': projectForm(null); break;
    case 'edit-project': {
      const p = state.projects.find(p => p.id === id);
      if (!p) { toast('Проект не найден', true); return; }
      projectForm(p); break;
    }
    case 'del-project': await deleteProject(id); break;

    /* --- Репозитории --- */
    case 'open-repo': await openRepo(id); break;
    case 'repo-back': await repoBack(); break;
    case 'new-repo': repoForm(null, state.projectId); break;
    case 'edit-repo': {
      let r = state.repos.find(r => r.id === id);
      if (!r && state.projectRepos) r = state.projectRepos.find(r => r.id === id);
      if (!r) { toast('Репозиторий не найден', true); return; }
      repoForm(r, null); break;
    }
    case 'del-repo': await deleteRepo(id); break;

    /* --- Ветки --- */
    case 'new-branch': branchForm(null, id); break;
    case 'edit-branch': {
      const b = state.branches.find(b => b.id === id);
      if (!b) { toast('Ветка не найдена', true); return; }
      branchForm(b, null); break;
    }
    case 'del-branch': await deleteBranch(id); break;

    /* --- Декомпозиции --- */
    case 'new-decomp': decompForm(null); break;
    case 'edit-decomp': {
      const d = await api('/projects/' + state.projectId + '/decompositions/' + id);
      decompForm(d); break;
    }
    case 'del-decomp': await deleteDecomposition(id); break;
    case 'open-decomp': await openDecomposition(id); break;
    case 'close-decomp': await closeDecomposition(); break;

    /* --- Экспорт --- */
    case 'export-csv': await downloadFile('/projects/' + state.projectId + '/decompositions/' + id + '/export.csv'); toast('CSV скачан'); break;
    case 'export-jira': await exportJira(id); break;
    case 'export-task': await downloadFile('/tasks/' + id + '/export'); toast('Файл задачи скачан'); break;
    case 'export-notes': await exportProjectNotes(); break;
    case 'export-repo-notes': await exportRepoNotes(id); break;

    /* --- Задачи --- */
    case 'new-task': taskForm(null); break;
    case 'open-task': window.open(location.href.split('#')[0] + '#/task/' + id, '_blank'); break;
    case 'edit-task': {
      const t = state.tasks.find(t => t.id === id);
      if (!t) { toast('Задача не найдена', true); return; }
      taskForm(t); break;
    }
    case 'del-task': {
      if (!confirm('Удалить задачу?')) return;
      await api('/tasks/' + id, { method: 'DELETE' });
      state.tasks = await api('/projects/' + state.projectId + '/decompositions/' + state.decomposition.id + '/tasks');
      toast('Задача удалена');
      await render(); break;
    }

    /* --- Заметки --- */
    case 'new-note': noteForm(null, null); break;
    case 'edit-note': {
      const notes = await api('/projects/' + state.projectId + '/notes');
      const n = notes.find(n => n.id === id);
      if (!n) { toast('Заметка не найдена', true); return; }
      noteForm(n, null); break;
    }
    case 'del-note': await deleteNote(id); break;
    case 'new-repo-note': noteForm(null, id); break;
    case 'edit-repo-note': {
      const notes = await api('/repositories/' + id + '/notes');
      const n = notes.find(x => x.id === id);
      if (!n) { toast('Заметка не найдена', true); return; }
      noteForm(n, id); break;
    }

    /* --- Метки --- */
    case 'new-label': labelForm(null); break;
    case 'edit-label': {
      const l = state.labels.find(l => l.id === id);
      if (!l) { toast('Метка не найдена', true); return; }
      labelForm(l); break;
    }
    case 'del-label': await deleteLabel(id); break;
    case 'view-label': {
      const l = state.labels.find(x => x.id === id);
      if (!l) { toast('Метка не найдена', true); return; }
      labelForm(l); break;
    }
    case 'view-branch': {
      const b = state.branches.find(x => x.id === id);
      if (!b) { toast('Ветка не найдена', true); return; }
      branchForm(b, null); break;
    }

    /* --- Релизы --- */
    case 'new-release': releaseForm(null); break;
    case 'edit-release': {
      const releases = await api('/projects/' + state.projectId + '/releases');
      const r = releases.find(r => r.id === id);
      if (!r) { toast('Релиз не найден', true); return; }
      releaseForm(r); break;
    }
    case 'del-release': await deleteRelease(id); break;

    /* --- Файлы --- */
    case 'new-file': await fileForm(); break;
    case 'download-file': await downloadFileById(id); break;
    case 'del-file': await deleteFile(id); break;

    /* --- Чек-листы (настройки) --- */
    case 'cl-add': {
      const section = elm && elm.dataset ? elm.dataset.section : null;
      if (!section) return;
      const text = val('cl-new-' + section).trim();
      if (!text) { toast('Пустой текст', true); return; }
      await api('/projects/' + state.projectId + '/checklist-items', { method: 'POST', body: { section, text } });
      await loadChecklistItems(state.projectId, false);
      toast('Пункт добавлен');
      await render(); break;
    }
    case 'cl-edit': {
      const item = findChecklistItem(id);
      if (!item) { toast('Пункт не найден', true); return; }
      clEditForm(item); break;
    }
    case 'cl-del': {
      if (!confirm('Удалить пункт?')) return;
      await api('/checklist-items/' + id, { method: 'DELETE' });
      await loadChecklistItems(state.projectId, false);
      toast('Пункт удалён');
      await render(); break;
    }
    case 'cl-reset': {
      if (!confirm('Сбросить чек-листы к дефолтным пунктам? Текущие пункты будут удалены.')) return;
      for (const item of state.checklists.scope.concat(state.checklists.dod)) {
        await api('/checklist-items/' + item.id, { method: 'DELETE' });
      }
      await seedChecklistDefaults(state.projectId);
      toast('Чек-листы сброшены');
      await render(); break;
    }
    default: break;
  }
}

/* ============================ Делегирование кликов ============================ */
function bindContent() {
  el('content').addEventListener('click', async ev => {
    const link = ev.target.closest('a');
    if (link && /^https?:/.test(link.getAttribute('href') || '')) return;
    const target = ev.target.closest('[data-act]');
    if (!target) return;
    ev.preventDefault();
    const act = target.dataset.act;
    const id = target.dataset.id ? parseInt(target.dataset.id, 10) : null;
    try { await handleAction(act, id, target); }
    catch (err) { toast(err.message, true); }
  });
}

/* ============================ Инициализация ============================ */
function init() {
  el('auth-form').addEventListener('submit', submitAuth);
  el('tab-login').addEventListener('click', () => setAuthMode('login'));
  el('tab-register').addEventListener('click', () => setAuthMode('register'));
  el('btn-logout').addEventListener('click', logout);
  bindSidebar();
  el('sidebar-brand').addEventListener('click', () => {
    state.mainTab = 'projects';
    backToProjects().catch(err => toast(err.message, true));
  });
  bindContent();
  boot();
}

if (document.readyState === 'loading') document.addEventListener('DOMContentLoaded', init);
else init();
