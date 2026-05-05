// App shell - router, navigation, visibility-based polling
const POLL_INTERVAL = 2000;
let pollTimer = null;
let isTabVisible = true;
let currentRoute = '';

// Visibility API - auto refresh
document.addEventListener('visibilitychange', () => {
  isTabVisible = !document.hidden;
  if (isTabVisible) {
    startPolling();
    refreshCurrentRoute();
  } else {
    stopPolling();
  }
});

function startPolling() {
  if (pollTimer) return;
  pollTimer = setInterval(() => {
    if (isTabVisible) {
      const refreshFn = routeRefreshers[currentRoute];
      if (refreshFn) refreshFn();
    }
  }, POLL_INTERVAL);
}

function stopPolling() {
  if (pollTimer) {
    clearInterval(pollTimer);
    pollTimer = null;
  }
}

// Route refresh handlers (set by each page module)
const routeRefreshers = {
  dashboard: null,
  servers: null,
  commands: null,
  settings: null,
  backup: null,
};

// Router
const routes = {
  dashboard: { title: '仪表盘', render: renderDashboard },
  servers: { title: '服务器', render: renderServers },
  commands: { title: '命令', render: renderCommands },
  settings: { title: '设置', render: renderSettings },
  backup: { title: '备份', render: renderBackup },
};

function navigate(hash) {
  const route = hash.replace('#', '') || 'dashboard';
  if (route === 'login') {
    window.location.href = '/login';
    return;
  }
  currentRoute = route;

  // Handle sub-routes like servers/1
  const baseRoute = route.split('/')[0];

  const r = routes[baseRoute];
  if (!r) { navigate('dashboard'); return; }

  document.getElementById('page-title').textContent = r.title;

  // Update sidebar active
  document.querySelectorAll('.sidebar-nav a').forEach(a => {
    a.classList.remove('active');
    if (a.dataset.route === baseRoute) a.classList.add('active');
  });

  // Render page
  r.render();
  window.scrollTo(0, 0);
}

function refreshCurrentRoute() {
  const fn = routeRefreshers[currentRoute] || routeRefreshers[currentRoute.split('/')[0]];
  if (fn) fn();
}

window.addEventListener('hashchange', () => navigate(window.location.hash));
window.addEventListener('load', () => {
  // Check if logged in
  if (!getToken()) {
    window.location.href = '/login';
    return;
  }
  startPolling();
  navigate(window.location.hash || '#dashboard');
});

// Click handlers for sidebar
document.addEventListener('click', (e) => {
  const link = e.target.closest('.sidebar-nav a');
  if (link) {
    e.preventDefault();
    window.location.hash = link.dataset.route;
  }
});

// Modal helpers
function showModal(title, contentHtml) {
  const overlay = document.getElementById('modal-overlay');
  const content = document.getElementById('modal-content');
  content.innerHTML = `
    <div class="modal-header">
      <h3 class="modal-title">${title}</h3>
      <button class="modal-close" onclick="closeModal()">&times;</button>
    </div>
    ${contentHtml}
  `;
  overlay.classList.add('show');
}

function closeModal() {
  document.getElementById('modal-overlay').classList.remove('show');
}

document.getElementById('modal-overlay').addEventListener('click', (e) => {
  if (e.target === e.currentTarget) closeModal();
});

// Toast
function showToast(message, type) {
  type = type || '';
  const container = document.getElementById('toast-container');
  const toast = document.createElement('div');
  toast.className = 'toast ' + type;
  toast.textContent = message;
  container.appendChild(toast);
  setTimeout(() => { toast.remove(); }, 3500);
}

// API helpers
async function api(url, options) {
  options = options || {};
  const headers = options.headers || {};
  if (!headers['Authorization'] && !headers['X-API-Key']) {
    const token = getToken();
    if (token) headers['Authorization'] = 'Bearer ' + token;
  }
  if (!(options.body instanceof FormData)) {
    headers['Content-Type'] = 'application/json';
  }
  options.headers = headers;
  const resp = await fetch(url, options);
  if (resp.status === 401) {
    clearToken();
    window.location.href = '/login';
    throw new Error('Unauthorized');
  }
  return resp;
}

async function apiGet(url) {
  const resp = await api(url);
  return resp.json();
}

async function apiPost(url, body) {
  const resp = await api(url, { method: 'POST', body: JSON.stringify(body) });
  return resp.json();
}

async function apiPut(url, body) {
  const resp = await api(url, { method: 'PUT', body: JSON.stringify(body) });
  return resp.json();
}

async function apiDelete(url) {
  const resp = await api(url, { method: 'DELETE' });
  return resp.json();
}

function logout() {
  clearToken();
  window.location.href = '/login';
}

function setContent(html) {
  document.getElementById('main-content').innerHTML = html;
}

function escapeHtml(str) {
  if (!str) return '';
  const div = document.createElement('div');
  div.textContent = str;
  return div.innerHTML;
}

function formatTime(ts) {
  if (!ts) return '-';
  const d = new Date(ts.replace(' ', 'T') + 'Z');
  if (isNaN(d.getTime())) return ts;
  return d.toLocaleString();
}
