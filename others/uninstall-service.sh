#!/bin/bash

# Script para desinstalar el servicio systemd de Medical History Backend

set -e

echo "🗑️  Desinstalando servicio Medical History Backend..."

# Detener el servicio si está corriendo
if systemctl is-active --quiet medical-history-backend; then
    echo "⏸️  Deteniendo servicio..."
    sudo systemctl stop medical-history-backend
fi

# Deshabilitar el servicio
if systemctl is-enabled --quiet medical-history-backend 2>/dev/null; then
    echo "🔓 Deshabilitando servicio..."
    sudo systemctl disable medical-history-backend
fi

# Eliminar el archivo de servicio
if [ -f "/etc/systemd/system/medical-history-backend.service" ]; then
    echo "📋 Eliminando archivo de servicio..."
    sudo rm /etc/systemd/system/medical-history-backend.service
fi

# Recargar systemd
echo "🔄 Recargando systemd..."
sudo systemctl daemon-reload

echo ""
echo "✅ Servicio desinstalado exitosamente"
echo ""
echo "ℹ️  El binario 'medical_history_backend' no se eliminó."
echo "   Para eliminarlo manualmente: rm medical_history_backend"
