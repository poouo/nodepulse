// Dashboard page
async function renderDashboard() {
  setContent('<div class="spinner" style="margin:2rem auto;"></div>');
  await loadDashboard();
  routeRefreshers.dashboard = loadDashboard;
}

async function loadDashboard() {
  try {
    const data = await apiGet('/api/dashboard');
    const existingStats = document.querySelector('.stat-grid');
    const html = `
      <div class="stat-grid">
        <div class="stat-card">
          <span class="stat-label">总服务器</span>
          <span class="stat-value blue">${data.total_servers}</span>
        </div>
        <div class="stat-card">
          <span class="stat-label">在线</span>
          <span class="stat-value green">${data.online_servers}</span>
        </div>
        <div class="stat-card">
          <span class="stat-label">离线</span>
          <span class="stat-value red">${data.offline_servers}</span>
        </div>
        <div class="stat-card">
          <span class="stat-label">总命令</span>
          <span class="stat-value blue">${data.total_commands}</span>
        </div>
        <div class="stat-card">
          <span class="stat-label">待处理</span>
          <span class="stat-value yellow">${data.pending_commands}</span>
        </div>
        <div class="stat-card">
          <span class="stat-label">失败</span>
          <span class="stat-value red">${data.failed_commands}</span>
        </div>
      </div>

      <div class="section">
        <div class="section-title">最近服务器</div>
        ${data.recent_servers && data.recent_servers.length > 0 ? `
          <div class="card-grid">
            ${data.recent_servers.map(s => `
              <div class="card server-card">
                <div class="server-header">
                  <div>
                    <div class="server-name">${escapeHtml(s.name)}</div>
                    <div class="server-host">${escapeHtml(s.hostname)}</div>
                  </div>
                  <span class="badge badge-${s.status === 'online' ? 'online' : 'offline'}">${s.status === 'online' ? '在线' : '离线'}</span>
                </div>
                <div class="server-meta">
                  <span>${escapeHtml(s.platform)}</span>
                  ${s.last_heartbeat ? `<span>最后心跳: ${formatTime(s.last_heartbeat)}</span>` : ''}
                </div>
              </div>
            `).join('')}
          </div>
        ` : '<div class="empty-state"><p>暂无服务器</p></div>'}
      </div>

      <div class="section">
        <div class="section-title">最近命令</div>
        ${data.recent_commands && data.recent_commands.length > 0 ? `
          <div class="table-wrap">
            <table>
              <thead><tr><th>ID</th><th>服务器</th><th>命令</th><th>状态</th><th>时间</th></tr></thead>
              <tbody>
                ${data.recent_commands.map(c => `
                  <tr>
                    <td>#${c.id}</td>
                    <td>${escapeHtml(c.server_name || 'Unknown')}</td>
                    <td class="mono" style="max-width:200px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${escapeHtml(c.command_text)}</td>
                    <td><span class="badge badge-${c.status}">${c.status}</span></td>
                    <td class="text-sm">${formatTime(c.created_at)}</td>
                  </tr>
                `).join('')}
              </tbody>
            </table>
          </div>
        ` : '<div class="empty-state"><p>暂无命令</p></div>'}
      </div>
    `;

    if (existingStats) {
      document.getElementById('main-content').innerHTML = html;
    } else {
      setContent(html);
    }
  } catch (e) {
    console.error('Dashboard load failed:', e);
  }
}
