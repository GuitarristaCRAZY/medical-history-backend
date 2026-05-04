#!/bin/bash

# Script para instalar el servicio systemd de Medical History Backend

set -e

echo "🔧 Instalando Medical History Backend como servicio systemd..."

# Verificar que el binario existe
if [ ! -f "medical_history_backend" ]; then
    echo "❌ Error: El binario 'medical_history_backend' no existe."
    echo "   Ejecuta primero: ./build.sh"
    exit 1
fi

# Verificar que el archivo de servicio existe
if [ ! -f "medical-history-backend.service" ]; then
    echo "❌ Error: El archivo de servicio no existe."
    exit 1
fi

# Copiar el archivo de servicio a systemd
echo "📋 Copiando archivo de servicio..."
sudo cp medical-history-backend.service /etc/systemd/system/

# Recargar systemd
echo "🔄 Recargando systemd..."
sudo systemctl daemon-reload

# Habilitar el servicio para que inicie con el sistema
echo "✅ Habilitando servicio..."
sudo systemctl enable medical-history-backend.service

echo ""
echo "✅ ¡Servicio instalado exitosamente!"
echo ""
echo "📝 Comandos útiles:"
echo "   Iniciar servicio:    sudo systemctl start medical-history-backend"
echo "   Detener servicio:    sudo systemctl stop medical-history-backend"
echo "   Reiniciar servicio:  sudo systemctl restart medical-history-backend"
echo "   Estado del servicio: sudo systemctl status medical-history-backend"
echo "   Ver logs:            sudo journalctl -u medical-history-backend -f"
echo "   Ver logs recientes:  sudo journalctl -u medical-history-backend -n 100"
echo ""
echo "🚀 Para iniciar el servicio ahora, ejecuta:"
echo "   sudo systemctl start medical-history-backend"
