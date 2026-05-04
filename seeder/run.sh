#!/bin/bash

# Script para ejecutar el seeder
# Asegúrate de tener el backend ejecutándose antes de correr este script

echo "🌱 Medical History Seeder"
echo "========================"
echo ""

# Verificar que el backend esté ejecutándose
echo "🔍 Verificando que el backend esté ejecutándose..."
if ! curl -k -s https://localhost:8443/graphql > /dev/null 2>&1; then
    echo "❌ Error: El backend no está ejecutándose en https://localhost:8443"
    echo ""
    echo "Por favor, ejecuta primero:"
    echo "  docker compose up -d"
    echo ""
    exit 1
fi
echo "✅ Backend detectado"
echo ""

# Solicitar credenciales de admin si no están configuradas
if [ -z "$SEED_ADMIN_EMAIL" ]; then
    read -p "📧 Email del admin: " SEED_ADMIN_EMAIL
    export SEED_ADMIN_EMAIL
fi

if [ -z "$SEED_ADMIN_PASSWORD" ]; then
    read -sp "🔑 Password del admin: " SEED_ADMIN_PASSWORD
    echo ""
    export SEED_ADMIN_PASSWORD
fi

echo ""
echo "🔨 Compilando seeder..."
if ! go build -o seeder .; then
    echo "❌ Error al compilar el seeder"
    exit 1
fi
echo "✅ Compilación exitosa"
echo ""

echo "🚀 Ejecutando seeder..."
echo ""

# Ejecutar el seeder
./seeder

# Capturar el código de salida
EXIT_CODE=$?

# Limpiar el binario
rm -f seeder

# Verificar resultado
if [ $EXIT_CODE -eq 0 ]; then
    echo ""
    echo "✨ ¡Seeding completado exitosamente!"
    echo ""
    echo "📝 Credenciales del médico creado:"
    echo "   Email: medico.seed@hospital.com"
    echo "   Password: Medic123!Seed"
    echo ""
else
    echo ""
    echo "❌ Error durante el seeding"
    echo "Revisa los logs para más detalles"
    echo ""
    exit 1
fi
