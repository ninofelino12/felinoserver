#!/usr/bin/env bash
set -euo pipefail
mkdir -p ~/.config/systemd/user
cp systemd/chromebook-portal.service ~/.config/systemd/user/
systemctl --user daemon-reload
systemctl --user enable chromebook-portal.service
echo "Installed. Start with: systemctl --user start chromebook-portal.service"