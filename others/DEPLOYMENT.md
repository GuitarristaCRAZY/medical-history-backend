# Medical History Backend - Guía de Despliegue como Servicio

## 📋 Prerrequisitos

- Go instalado (para compilar)
- MongoDB corriendo
- Permisos sudo (para instalar el servicio systemd)
- Archivos de configuración en `./etc/`:
  - `config.json`
  - `db.json`
  - `http.json`

## 🚀 Instalación Rápida

### 1. Compilar el binario

```bash
./build.sh
```

Este script:
- Compila el proyecto con optimizaciones
- Crea el binario `medical_history_backend`
- Configura permisos de ejecución

### 2. Instalar como servicio systemd

```bash
sudo ./install-service.sh
```

Este script:
- Copia el archivo de servicio a `/etc/systemd/system/`
- Recarga systemd
- Habilita el servicio para inicio automático

### 3. Iniciar el servicio

```bash
sudo systemctl start medical-history-backend
```

## 🔧 Gestión del Servicio

### Comandos básicos

```bash
# Ver estado
sudo systemctl status medical-history-backend

# Iniciar
sudo systemctl start medical-history-backend

# Detener
sudo systemctl stop medical-history-backend

# Reiniciar
sudo systemctl restart medical-history-backend

# Ver logs en tiempo real
sudo journalctl -u medical-history-backend -f

# Ver últimos 100 logs
sudo journalctl -u medical-history-backend -n 100

# Ver logs desde hoy
sudo journalctl -u medical-history-backend --since today
```

### Desinstalar el servicio

```bash
sudo ./uninstall-service.sh
```

## 📝 Configuración del Servicio

El archivo `medical-history-backend.service` contiene:

- **WorkingDirectory**: `/home/ernie/projects/personal/medical_history/medical_history_go_backend`
- **User/Group**: `ernie`
- **Restart**: Reinicio automático en caso de fallo
- **Logs**: Se escriben en journald (systemd)

## 🔍 Verificación

### Comprobar que el servicio está corriendo

```bash
sudo systemctl status medical-history-backend
```

Deberías ver:
- **Active: active (running)**
- El PID del proceso
- Los últimos logs

### Verificar conectividad

```bash
# Si tu servidor escucha en el puerto 8080
curl http://localhost:8080/health
```

## 🐛 Troubleshooting

### El servicio no inicia

1. Verificar logs:
   ```bash
   sudo journalctl -u medical-history-backend -n 50
   ```

2. Verificar que MongoDB esté corriendo:
   ```bash
   sudo systemctl status mongodb
   ```

3. Verificar archivos de configuración:
   ```bash
   ls -la etc/*.json
   ```

### Permisos

El servicio corre como usuario `ernie`. Asegúrate de que:
- El binario tenga permisos de ejecución
- Los archivos de configuración sean legibles
- Los directorios de logs tengan permisos de escritura

### Cambiar configuración

Si modificas el archivo `.service`:

```bash
sudo systemctl daemon-reload
sudo systemctl restart medical-history-backend
```

## 📦 Recompilar y Actualizar

```bash
# 1. Compilar nueva versión
./build.sh

# 2. Detener servicio
sudo systemctl stop medical-history-backend

# 3. Reiniciar servicio (cargará el nuevo binario)
sudo systemctl start medical-history-backend

# 4. Verificar
sudo systemctl status medical-history-backend
```

## 🔐 Seguridad

- El servicio corre con usuario no-root (`ernie`)
- Considera usar variables de entorno para credenciales
- Revisa que los archivos de configuración tengan permisos restrictivos:
  ```bash
  chmod 600 etc/*.json
  ```

## 📊 Monitoreo

Ver uso de recursos del servicio:

```bash
systemctl show medical-history-backend --property=MainPID
top -p <PID>
```

## ℹ️ Notas Adicionales

- El servicio se reiniciará automáticamente si falla
- Los logs se mantienen en journald (rotación automática)
- El servicio inicia automáticamente al reiniciar el sistema
- Si MongoDB no está disponible, el servicio esperará 10 segundos antes de reintentar
