#!/bin/bash

# Script para compilar el backend de Medical History
# Este script crea un binario optimizado para producción

set -e  # Salir si hay algún error

echo "🔨 Compilando Medical History Backend..."

# Limpiar binarios anteriores
if [ -f "medical_history_backend" ]; then
    echo "🧹 Limpiando binario anterior..."
    rm medical_history_backend
fi

# Compilar con optimizaciones
echo "📦 Compilando binario optimizado..."
go build -ldflags="-s -w" -o medical_history_backend main.go

# Verificar que el binario se creó correctamente
if [ -f "medical_history_backend" ]; then
    echo "✅ Compilación exitosa!"
    echo "📍 Binario creado: $(pwd)/medical_history_backend"
    echo "📊 Tamaño: $(du -h medical_history_backend | cut -f1)"
    
    # Hacer el binario ejecutable
    chmod +x medical_history_backend
    echo "✅ Permisos de ejecución configurados"
else
    echo "❌ Error: No se pudo crear el binario"
    exit 1
fi

echo ""
echo "🚀 Para ejecutar el servidor:"
echo "   ./medical_history_backend"
echo ""
echo "🔧 Para instalar como servicio systemd:"
echo "   sudo ./install-service.sh"
