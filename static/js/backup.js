// Backup page - export/import
function renderBackup() {
  routeRefreshers.backup = null;
  const html = `
    <h2 class="card-title mb-md" style="margin:0;padding:0;border:0;">数据备份</h2>

    <div class="card mb-md">
      <div class="card-header"><span class="card-title">导出备份</span></div>
      <p class="text-sm text-secondary mb-md">导出所有服务器、命令记录和设置为 JSON 文件。</p>
      <button class="btn btn-primary" onclick="exportBackup()">导出备份</button>
    </div>

    <div class="card">
      <div class="card-header"><span class="card-title">导入备份</span></div>
      <p class="text-sm text-secondary mb-md">从之前导出的 JSON 文件恢复数据。<strong style="color:var(--danger)">导入将覆盖现有数据。</strong></p>
      <div class="form-group">
        <input class="form-input" type="file" id="backup-file" accept=".json">
      </div>
      <button class="btn btn-primary" onclick="importBackup()">导入备份</button>
      <div id="import-status" class="mt-sm text-sm"></div>
    </div>
  `;
  setContent(html);
}

async function exportBackup() {
  try {
    const resp = await api('/api/backup/export');
    const blob = await resp.blob();
    const url = URL.createObjectURL(blob);
    const a = document.createElement('a');
    a.href = url;
    a.download = 'probe-backup-' + new Date().toISOString().slice(0, 10) + '.json';
    a.click();
    URL.revokeObjectURL(url);
    showToast('备份已下载', 'success');
  } catch (e) {
    showToast('导出失败', 'error');
  }
}

async function importBackup() {
  const fileInput = document.getElementById('backup-file');
  const file = fileInput.files[0];
  if (!file) {
    showToast('请选择备份文件', 'error');
    return;
  }

  if (!confirm('导入将覆盖所有现有数据，确定继续吗？')) return;

  const statusEl = document.getElementById('import-status');
  statusEl.textContent = '导入中...';
  statusEl.style.color = '';

  try {
    const reader = new FileReader();
    const text = await new Promise((resolve) => {
      reader.onload = (e) => resolve(e.target.result);
      reader.readAsText(file);
    });

    const resp = await api('/api/backup/import', {
      method: 'POST',
      body: text,
    });
    const data = await resp.json();
    if (resp.ok) {
      statusEl.textContent = '导入成功! 服务器: ' + data.servers + ', 命令: ' + data.commands + ', 设置: ' + data.settings;
      statusEl.style.color = 'var(--success)';
      showToast('备份导入成功', 'success');
    } else {
      statusEl.textContent = '导入失败: ' + (data.error || '未知错误');
      statusEl.style.color = 'var(--danger)';
    }
  } catch (e) {
    statusEl.textContent = '导入失败';
    statusEl.style.color = 'var(--danger)';
    showToast('导入失败', 'error');
  }
}
