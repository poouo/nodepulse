#!/bin/bash
set -e
echo "=== NodePulse Agent Installer ==="
AGENT_DIR="/opt/probe-agent"
CONFIG_DIR="/etc/probe-agent"
PANEL_URL="{{PANEL_URL}}"
SERVER_ID="{{SERVER_ID}}"

mkdir -p $AGENT_DIR $CONFIG_DIR

echo "Downloading agent binary..."
curl -sf "$PANEL_URL/api/agent/binary/linux-amd64" -o $AGENT_DIR/probe-agent
chmod +x $AGENT_DIR/probe-agent

echo "Fetching API key..."
API_KEY=$(curl -sf "$PANEL_URL/api/servers/$SERVER_ID" | grep -o '"api_key":"[^"]*"' | cut -d'"' -f4 || echo "")
if [ -z "$API_KEY" ]; then
    echo "Warning: Could not auto-fetch API key. Please configure manually."
fi

cat > $CONFIG_DIR/config.json << EOFCFG
{
  "panel_url": "$PANEL_URL",
  "api_key": "$API_KEY",
  "poll_interval": 2,
  "heartbeat_interval": 30
}
EOFCFG

cat > /etc/systemd/system/probe-agent.service << EOFSVC
[Unit]
Description=NodePulse Agent
After=network.target

[Service]
Type=simple
ExecStart=$AGENT_DIR/probe-agent -config $CONFIG_DIR/config.json
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
EOFSVC

systemctl daemon-reload
systemctl enable probe-agent
systemctl start probe-agent

echo "=== Agent installed and started! ==="
echo "Status: systemctl status probe-agent"
echo "Logs: journalctl -u probe-agent -f"
