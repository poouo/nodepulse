// Auth - login, JWT storage
const TOKEN_KEY = 'probe_token';
const USER_KEY = 'probe_user';

function getToken() {
  return localStorage.getItem(TOKEN_KEY);
}

function setToken(token) {
  localStorage.setItem(TOKEN_KEY, token);
}

function clearToken() {
  localStorage.removeItem(TOKEN_KEY);
  localStorage.removeItem(USER_KEY);
}

function setUser(user) {
  localStorage.setItem(USER_KEY, JSON.stringify(user));
}

function getUser() {
  try {
    return JSON.parse(localStorage.getItem(USER_KEY));
  } catch (e) {
    return null;
  }
}

// SHA-256 hash (client-side, password never sent in plaintext)
async function sha256(message) {
  const msgBuffer = new TextEncoder().encode(message);
  const hashBuffer = await crypto.subtle.digest('SHA-256', msgBuffer);
  const hashArray = Array.from(new Uint8Array(hashBuffer));
  return hashArray.map(b => b.toString(16).padStart(2, '0')).join('');
}

// Login form handler (only on login page)
document.addEventListener('DOMContentLoaded', () => {
  const loginForm = document.getElementById('login-form');
  if (loginForm) {
    loginForm.addEventListener('submit', async (e) => {
      e.preventDefault();
      const errorEl = document.getElementById('login-error');
      errorEl.classList.remove('show');
      const username = document.getElementById('username').value;
      const password = document.getElementById('password').value;

      try {
        const hashedPassword = await sha256(password);
        const resp = await fetch('/api/auth/login', {
          method: 'POST',
          headers: { 'Content-Type': 'application/json' },
          body: JSON.stringify({ username, password: hashedPassword }),
        });
        const data = await resp.json();
        if (resp.ok) {
          setToken(data.token);
          setUser(data.user);
          window.location.href = '/';
        } else {
          errorEl.textContent = data.error || '登录失败';
          errorEl.classList.add('show');
        }
      } catch (err) {
        errorEl.textContent = '网络错误，请稍后重试';
        errorEl.classList.add('show');
      }
    });
  }

  // Show username in topbar
  const userEl = document.getElementById('topbar-user');
  if (userEl) {
    const user = getUser();
    if (user) userEl.textContent = user.username;
  }
});
