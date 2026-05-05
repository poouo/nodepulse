#!/bin/bash
set -e
echo "=== Probe Agent Uninstaller ==="
systemctl stop probe-agent 2>/dev/null || true
systemctl disable probe-agent 2>/dev/null || true
rm -f /etc/systemd/system/probe-agent.service
systemctl daemon-reload 2>/dev/null || true
rm -rf /opt/probe-agent
rm -rf /etc/probe-agent
echo "=== Agent uninstalled successfully ==="
