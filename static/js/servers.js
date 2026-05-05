// Servers page - card grid, CRUD, install guide
async function renderServers() {
  const hash = window.location.hash.replace('#', '');
  const parts = hash.split('/');
  if (parts.length > 1 && parts[1]) {
    renderServerDetail(parts[1]);
    return;
  }
  setContent('<div class="spinner" style="margin:2rem auto;"></div>');
  await loadServersList();
  routeRefreshers.servers = loadServersList;
}

async function loadServersList() {
  try {
    const data = await apiGet('/api/servers');
    const html = `
      <div class="flex-between mb-md">
        <h2 class="card-title" style="margin:0;padding:0;border:0;">服务器列表 (${data.total})</h2>
        <button class="btn btn-primary" onclick="showAddServerModal()">+ 添加服务器</button>
      </div>
      ${data.servers && data.servers.length > 0 ? `
        <div class="card-grid">
          ${data.servers.map(s => `
            <div class="card server-card">
              <div class="server-header">
                <div>
                  <div class="server-name">${escapeHtml(s.name)}</div>
                  <div class="server-host">${escapeHtml(s.hostname)}</div>
                </div>
                <span class="badge badge-${s.status === 'online' ? 'online' : 'offline'}">${s.status === 'online' ? '在线' : '离线'}</span>
              </div>
              <div class="server-meta">
                <span class="badge badge-${s.platform === 'linux' ? 'linux' : 'windows'}">${escapeHtml(s.platform)}</span>
                ${s.agent_version ? `<span>v${escapeHtml(s.agent_version)}</span>` : ''}
                ${s.last_heartbeat ? `<span>${formatTime(s.last_heartbeat)}</span>` : '<span class="text-secondary">从未连接</span>'}
              </div>
              <div class="server-actions">
                <a class="btn btn-outline btn-sm" href="#servers/${s.id}">详情</a>
                <button class="btn btn-outline btn-sm" onclick="showInstallModal(${s.id}, '${escapeHtml(s.platform)}')">安装指南</button>
                <button class="btn btn-outline btn-sm" onclick="editServerName(${s.id}, '${escapeHtml(s.name)}')">编辑</button>
                <button class="btn btn-outline btn-sm" style="color:var(--danger)" onclick="deleteServer(${s.id})">删除</button>
              </div>
            </div>
          `).join('')}
        </div>
      ` : '<div class="empty-state"><div class="icon">&#9672;</div><p>暂无服务器，点击上方按钮添加</p></div>'}
    `;
    setContent(html);
  } catch (e) {
    console.error('Load servers failed:', e);
  }
}

// Server detail view
async function renderServerDetail(id) {
  setContent('<div class="spinner" style="margin:2rem auto;"></div>');
  routeRefreshers['servers/' + id] = () => loadServerDetail(id);
  await loadServerDetail(id);
}

async function loadServerDetail(id) {
  try {
    const sdata = await apiGet('/api/servers/' + id);
    const s = sdata.server;
    const cdata = await apiGet('/api/commands?server_id=' + id + '&limit=20');

    const html = `
      <div class="flex-between mb-md">
        <div>
          <a href="#servers" style="color:var(--primary);text-decoration:none;font-size:0.875rem;">&larr; 返回</a>
          <h2 style="margin-top:0.5rem;">${escapeHtml(s.name)}</h2>
        </div>
        <span class="badge badge-${s.status === 'online' ? 'online' : 'offline'}" style="font-size:0.8125rem;">${s.status === 'online' ? '在线' : '离线'}</span>
      </div>

      <div class="card mb-md">
        <div class="card-header"><span class="card-title">服务器信息</span></div>
        <div style="display:grid;grid-template-columns:1fr 1fr;gap:0.5rem;font-size:0.875rem;">
          <div><span class="text-secondary">主机名:</span> ${escapeHtml(s.hostname)}</div>
          <div><span class="text-secondary">平台:</span> ${escapeHtml(s.platform)}</div>
          <div><span class="text-secondary">IP:</span> ${escapeHtml(s.ip_address || '-')}</div>
          <div><span class="text-secondary">Agent版本:</span> ${escapeHtml(s.agent_version || '-')}</div>
          <div><span class="text-secondary">最后心跳:</span> ${formatTime(s.last_heartbeat)}</div>
          <div><span class="text-secondary">创建时间:</span> ${formatTime(s.created_at)}</div>
        </div>
      </div>

      <div class="card mb-md">
        <div class="card-header"><span class="card-title">执行命令</span></div>
        <form id="cmd-form" onsubmit="submitCommand(event, ${s.id})">
          <div class="form-group">
            <textarea class="form-textarea" id="cmd-text" placeholder="输入要执行的命令..." rows="3"></textarea>
          </div>
          <div class="flex gap-sm">
            <input class="form-input" type="number" id="cmd-timeout" value="30" placeholder="超时(秒)" style="width:100px;">
            <button type="submit" class="btn btn-primary">执行</button>
          </div>
        </form>
        <div id="cmd-result" class="output-block mt-sm" style="display:none;"></div>
      </div>

      <div class="card">
        <div class="card-header"><span class="card-title">命令历史</span></div>
        ${cdata.commands && cdata.commands.length > 0 ? `
          <div class="table-wrap">
            <table>
              <thead><tr><th>ID</th><th>命令</th><th>状态</th><th>退出码</th><th>时间</th></tr></thead>
              <tbody>
                ${cdata.commands.map(c => `
                  <tr style="cursor:pointer" onclick="showCommandDetail(${c.id})">
                    <td>#${c.id}</td>
                    <td class="mono" style="max-width:300px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${escapeHtml(c.command_text)}</td>
                    <td><span class="badge badge-${c.status}">${c.status}</span></td>
                    <td>${c.exit_code !== null && c.exit_code !== undefined ? c.exit_code : '-'}</td>
                    <td class="text-sm">${formatTime(c.created_at)}</td>
                  </tr>
                `).join('')}
              </tbody>
            </table>
          </div>
        ` : '<div class="empty-state"><p>暂无命令</p></div>'}
      </div>
    `;
    setContent(html);
  } catch (e) {
    console.error('Load server detail failed:', e);
  }
}

async function submitCommand(e, serverId) {
  e.preventDefault();
  const cmdText = document.getElementById('cmd-text').value.trim();
  const timeout = parseInt(document.getElementById('cmd-timeout').value) || 30;
  if (!cmdText) return;

  const btn = e.target.querySelector('button');
  btn.disabled = true;
  btn.textContent = '执行中...';

  try {
    const data = await apiPost('/api/commands', { server_id: serverId, command_text: cmdText, timeout });
    showToast('命令已派发 #' + data.command.id, 'success');

    // Poll for result
    const resultEl = document.getElementById('cmd-result');
    resultEl.style.display = 'block';
    resultEl.textContent = '等待执行...';

    const cmdId = data.command.id;
    const checkResult = setInterval(async () => {
      try {
        const r = await apiGet('/api/commands/' + cmdId);
        const c = r.command;
        if (c.status === 'completed' || c.status === 'failed') {
          clearInterval(checkResult);
          resultEl.textContent = c.stdout || c.stderr || '(无输出)';
          if (c.stderr) resultEl.textContent += '\n\n[STDERR]\n' + c.stderr;
          showToast('命令执行完成 (退出码: ' + (c.exit_code || 0) + ')', c.status === 'completed' ? 'success' : 'error');
          btn.disabled = false;
          btn.textContent = '执行';
        } else if (c.status === 'running') {
          resultEl.textContent = c.stdout || '执行中...';
        }
      } catch (err) { clearInterval(checkResult); }
    }, 1000);
  } catch (e) {
    showToast('派发失败', 'error');
    btn.disabled = false;
    btn.textContent = '执行';
  }
}

// Add server modal
function showAddServerModal() {
  showModal('添加服务器', `
    <form onsubmit="addServer(event)">
      <div class="form-group">
        <label class="form-label">名称</label>
        <input class="form-input" id="srv-name" placeholder="例如: Web Server 01" required>
      </div>
      <div class="form-group">
        <label class="form-label">主机名</label>
        <input class="form-input" id="srv-hostname" placeholder="例如: web01.example.com" required>
      </div>
      <div class="form-group">
        <label class="form-label">平台</label>
        <select class="form-select" id="srv-platform">
          <option value="linux">Linux</option>
          <option value="windows">Windows</option>
        </select>
      </div>
      <button type="submit" class="btn btn-primary" style="width:100%;">创建</button>
    </form>
  `);
}

async function addServer(e) {
  e.preventDefault();
  const name = document.getElementById('srv-name').value.trim();
  const hostname = document.getElementById('srv-hostname').value.trim();
  const platform = document.getElementById('srv-platform').value;
  try {
    const data = await apiPost('/api/servers', { name, hostname, platform });
    showToast('服务器创建成功', 'success');
    closeModal();

    // Show install guide
    showInstallModal(data.server.id, platform);
    loadServersList();
  } catch (err) {
    showToast('创建失败', 'error');
  }
}

function editServerName(id, currentName) {
  const newName = prompt('编辑服务器名称:', currentName);
  if (newName && newName !== currentName) {
    apiPut('/api/servers/' + id, { name: newName }).then(() => {
      showToast('已更新', 'success');
      loadServersList();
    }).catch(() => showToast('更新失败', 'error'));
  }
}

async function deleteServer(id) {
  if (!confirm('确定要删除此服务器及其所有命令记录吗？')) return;
  try {
    await apiDelete('/api/servers/' + id);
    showToast('已删除', 'success');
    loadServersList();
  } catch (e) {
    showToast('删除失败', 'error');
  }
}

// Install guide modal
function showInstallModal(serverId, platform) {
  const panelUrl = window.location.origin;
  const isLinux = platform === 'linux' || !platform || platform === '';
  const ghRaw = 'https://raw.githubusercontent.com/poouo/nodepulse/main/agent/scripts';

  const panelInstall = isLinux
    ? `curl -sSfL ${panelUrl}/api/agent/install.sh?server_id=${serverId}&panel_url=${encodeURIComponent(panelUrl)} | sudo bash`
    : `powershell -Command "Invoke-WebRequest ${panelUrl}/api/agent/install.ps1?server_id=${serverId}&panel_url=${encodeURIComponent(panelUrl)} -OutFile install.ps1; .\\install.ps1"`;

  const ghInstall = isLinux
    ? `curl -sSfL ${ghRaw}/install.sh | sudo bash -s -- --server-id ${serverId} --panel-url ${encodeURIComponent(panelUrl)}`
    : `powershell -Command "Invoke-WebRequest ${ghRaw}/install.ps1 -OutFile install.ps1; .\\install.ps1 -ServerId ${serverId} -PanelUrl ${panelUrl}"`;

  const panelUninstall = isLinux
    ? `curl -sSfL ${panelUrl}/api/agent/uninstall.sh | sudo bash`
    : `powershell -Command "Invoke-WebRequest ${panelUrl}/api/agent/uninstall.ps1 -OutFile uninstall.ps1; .\\uninstall.ps1"`;

  const ghUninstall = isLinux
    ? `curl -sSfL ${ghRaw}/uninstall.sh | sudo bash`
    : `powershell -Command "Invoke-WebRequest ${ghRaw}/uninstall.ps1 -OutFile uninstall.ps1; .\\uninstall.ps1"`;

  showModal('安装指南', `
    <p class="text-sm text-secondary mb-md">在目标服务器上执行以下命令来安装 NodePulse Agent</p>

    <div class="form-group">
      <label class="form-label" style="color:var(--primary);font-weight:700;">方式一：从面板拉取 (推荐)</label>
      <p class="text-sm text-secondary" style="margin-bottom:0.25rem;">自动获取 API Key，无需手动配置</p>
      <div class="code-block" style="margin-bottom:0.3rem;">
        <code style="word-break:break-all;flex:1;">${panelInstall}</code>
        <button class="copy-btn" onclick="navigator.clipboard.writeText(this.parentElement.querySelector('code').textContent);showToast('已复制','success')">复制</button>
      </div>
    </div>

    <div class="form-group">
      <label class="form-label" style="color:var(--text-secondary);font-weight:700;">方式二：从 GitHub 拉取</label>
      <p class="text-sm text-secondary" style="margin-bottom:0.25rem;">需要手动在配置文件中填入 API Key</p>
      <div class="code-block" style="margin-bottom:0.3rem;">
        <code style="word-break:break-all;flex:1;">${ghInstall}</code>
        <button class="copy-btn" onclick="navigator.clipboard.writeText(this.parentElement.querySelector('code').textContent);showToast('已复制','success')">复制</button>
      </div>
    </div>

    <div class="form-group" style="border-top:1px solid var(--border);padding-top:0.75rem;">
      <label class="form-label">卸载命令</label>
      <details style="font-size:0.8125rem;">
        <summary style="cursor:pointer;color:var(--text-secondary);">展开查看卸载命令</summary>
        <div style="margin-top:0.5rem;">
          <p class="text-sm text-secondary">面板拉取:</p>
          <div class="code-block" style="margin-bottom:0.3rem;">
            <code style="word-break:break-all;flex:1;">${panelUninstall}</code>
            <button class="copy-btn" onclick="navigator.clipboard.writeText(this.parentElement.querySelector('code').textContent);showToast('已复制','success')">复制</button>
          </div>
          <p class="text-sm text-secondary">GitHub:</p>
          <div class="code-block">
            <code style="word-break:break-all;flex:1;">${ghUninstall}</code>
            <button class="copy-btn" onclick="navigator.clipboard.writeText(this.parentElement.querySelector('code').textContent);showToast('已复制','success')">复制</button>
          </div>
        </div>
      </details>
    </div>

    <p class="text-sm text-secondary mt-sm">安装脚本会自动下载 Agent 二进制文件并注册为系统服务。API Key 可在服务器列表中点击 "Rotate Key" 获取。</p>
  `);
}

// Command detail popup
async function showCommandDetail(cmdId) {
  try {
    const data = await apiGet('/api/commands/' + cmdId);
    const c = data.command;
    showModal('命令详情 #' + c.id, `
      <div class="form-group">
        <label class="form-label">命令</label>
        <div class="code-block"><code>${escapeHtml(c.command_text)}</code></div>
      </div>
      <div style="display:grid;grid-template-columns:1fr 1fr;gap:0.5rem;font-size:0.8125rem;margin-bottom:1rem;">
        <div><span class="text-secondary">状态:</span> <span class="badge badge-${c.status}">${c.status}</span></div>
        <div><span class="text-secondary">退出码:</span> ${c.exit_code !== null && c.exit_code !== undefined ? c.exit_code : '-'}</div>
        <div><span class="text-secondary">超时:</span> ${c.timeout}s</div>
        <div><span class="text-secondary">时间:</span> ${formatTime(c.created_at)}</div>
      </div>
      ${c.stdout ? `<div class="form-group"><label class="form-label">输出</label><div class="output-block">${escapeHtml(c.stdout)}</div></div>` : ''}
      ${c.stderr ? `<div class="form-group"><label class="form-label">错误输出</label><div class="output-block" style="color:var(--danger);">${escapeHtml(c.stderr)}</div></div>` : ''}
    `);
  } catch (e) {
    showToast('加载失败', 'error');
  }
}
