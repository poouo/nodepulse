// Settings page
async function renderSettings() {
  setContent('<div class="spinner" style="margin:2rem auto;"></div>');
  await loadSettings();
  routeRefreshers.settings = null; // no auto-refresh needed
}

async function loadSettings() {
  try {
    const data = await apiGet('/api/settings');
    const s = data.settings || {};
    const html = `
      <h2 class="card-title mb-md" style="margin:0;padding:0;border:0;">系统设置</h2>

      <div class="card mb-md">
        <div class="card-header"><span class="card-title">修改密码</span></div>
        <form onsubmit="changePassword(event)">
          <div class="form-group">
            <label class="form-label">当前密码</label>
            <input class="form-input" type="password" id="cur-pwd" required>
          </div>
          <div class="form-group">
            <label class="form-label">新密码</label>
            <input class="form-input" type="password" id="new-pwd" required minlength="4">
          </div>
          <button type="submit" class="btn btn-primary">修改密码</button>
        </form>
      </div>

      <div class="card mb-md">
        <div class="card-header"><span class="card-title">系统配置</span></div>
        <form onsubmit="saveSettings(event)">
          <div class="form-group">
            <label class="form-label">面板标题</label>
            <input class="form-input" id="set-title" value="${escapeHtml(s.app_title || 'Probe Agent Manager')}">
          </div>
          <div class="form-group">
            <label class="form-label">JWT 过期时间 (小时)</label>
            <input class="form-input" type="number" id="set-jwt-expiry" value="${s.jwt_expiry_hours || '24'}">
          </div>
          <div class="form-group">
            <label class="form-label">Agent 轮询间隔 (秒)</label>
            <input class="form-input" type="number" id="set-poll-interval" value="${s.agent_poll_interval || '2'}">
          </div>
          <div class="form-group">
            <label class="form-label">Agent 心跳间隔 (秒)</label>
            <input class="form-input" type="number" id="set-heartbeat" value="${s.agent_heartbeat_interval || '30'}">
          </div>
          <div class="form-group">
            <label class="form-label">离线阈值 (秒)</label>
            <input class="form-input" type="number" id="set-offline" value="${s.agent_offline_threshold || '90'}">
          </div>
          <div class="form-group">
            <label class="form-label">默认命令超时 (秒)</label>
            <input class="form-input" type="number" id="set-timeout" value="${s.agent_default_timeout || '30'}">
          </div>
          <button type="submit" class="btn btn-primary">保存设置</button>
        </form>
      </div>
    `;
    setContent(html);
  } catch (e) {
    console.error('Load settings failed:', e);
  }
}

async function changePassword(e) {
  e.preventDefault();
  const cur = document.getElementById('cur-pwd').value;
  const newPwd = document.getElementById('new-pwd').value;
  if (newPwd.length < 4) {
    showToast('密码至少4位', 'error');
    return;
  }
  try {
    const hashedCur = await sha256(cur);
    const hashedNew = await sha256(newPwd);
    const resp = await api('/api/auth/change-password', {
      method: 'POST',
      body: JSON.stringify({ current_password: hashedCur, new_password: hashedNew }),
    });
    const data = await resp.json();
    if (resp.ok) {
      showToast('密码修改成功', 'success');
      document.getElementById('cur-pwd').value = '';
      document.getElementById('new-pwd').value = '';
    } else {
      showToast(data.error || '修改失败', 'error');
    }
  } catch (e) {
    showToast('修改失败', 'error');
  }
}

async function saveSettings(e) {
  e.preventDefault();
  const settings = {
    app_title: document.getElementById('set-title').value,
    jwt_expiry_hours: document.getElementById('set-jwt-expiry').value,
    agent_poll_interval: document.getElementById('set-poll-interval').value,
    agent_heartbeat_interval: document.getElementById('set-heartbeat').value,
    agent_offline_threshold: document.getElementById('set-offline').value,
    agent_default_timeout: document.getElementById('set-timeout').value,
  };
  try {
    await apiPut('/api/settings', settings);
    showToast('设置已保存', 'success');
  } catch (e) {
    showToast('保存失败', 'error');
  }
}
