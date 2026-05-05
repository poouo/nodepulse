// Commands page - global command list with filters
async function renderCommands() {
  setContent('<div class="spinner" style="margin:2rem auto;"></div>');
  await loadCommandsList();
  routeRefreshers.commands = loadCommandsList;
}

async function loadCommandsList() {
  try {
    const data = await apiGet('/api/commands?limit=50');
    const html = `
      <div class="flex-between mb-md">
        <h2 class="card-title" style="margin:0;padding:0;border:0;">命令历史 (共 ${data.total} 条)</h2>
        <div class="flex gap-sm">
          <select class="form-select" id="cmd-filter-status" onchange="filterCommands()" style="width:140px;">
            <option value="">全部状态</option>
            <option value="pending">pending</option>
            <option value="running">running</option>
            <option value="completed">completed</option>
            <option value="failed">failed</option>
            <option value="timeout">timeout</option>
          </select>
        </div>
      </div>
      <div class="card">
        ${data.commands && data.commands.length > 0 ? `
          <div class="table-wrap">
            <table>
              <thead><tr><th>ID</th><th>服务器</th><th>命令</th><th>状态</th><th>退出码</th><th>时间</th><th>操作</th></tr></thead>
              <tbody id="commands-tbody">
                ${data.commands.map(c => `
                  <tr>
                    <td>#${c.id}</td>
                    <td>#${c.server_id}</td>
                    <td class="mono" style="max-width:250px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${escapeHtml(c.command_text)}</td>
                    <td><span class="badge badge-${c.status}">${c.status}</span></td>
                    <td>${c.exit_code !== null && c.exit_code !== undefined ? c.exit_code : '-'}</td>
                    <td class="text-sm">${formatTime(c.created_at)}</td>
                    <td>
                      <button class="btn btn-outline btn-sm" onclick="showCommandDetail(${c.id})">详情</button>
                      <button class="btn btn-outline btn-sm" style="color:var(--danger)" onclick="deleteCommand(${c.id})">删除</button>
                    </td>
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
    console.error('Load commands failed:', e);
  }
}

async function filterCommands() {
  const status = document.getElementById('cmd-filter-status').value;
  const url = status ? '/api/commands?limit=50&status=' + status : '/api/commands?limit=50';
  try {
    const data = await apiGet(url);
    const tbody = document.getElementById('commands-tbody');
    if (!tbody) return;
    if (data.commands && data.commands.length > 0) {
      tbody.innerHTML = data.commands.map(c => `
        <tr>
          <td>#${c.id}</td>
          <td>#${c.server_id}</td>
          <td class="mono" style="max-width:250px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap;">${escapeHtml(c.command_text)}</td>
          <td><span class="badge badge-${c.status}">${c.status}</span></td>
          <td>${c.exit_code !== null && c.exit_code !== undefined ? c.exit_code : '-'}</td>
          <td class="text-sm">${formatTime(c.created_at)}</td>
          <td>
            <button class="btn btn-outline btn-sm" onclick="showCommandDetail(${c.id})">详情</button>
            <button class="btn btn-outline btn-sm" style="color:var(--danger)" onclick="deleteCommand(${c.id})">删除</button>
          </td>
        </tr>
      `).join('');
    } else {
      tbody.innerHTML = '<tr><td colspan="7" class="empty-state">无匹配结果</td></tr>';
    }
  } catch (e) {
    console.error('Filter commands failed:', e);
  }
}

async function deleteCommand(id) {
  if (!confirm('确定删除命令 #' + id + ' 吗？')) return;
  try {
    await apiDelete('/api/commands/' + id);
    showToast('已删除', 'success');
    filterCommands();
  } catch (e) {
    showToast('删除失败', 'error');
  }
}
