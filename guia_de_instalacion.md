# 📦 Guía de Instalación Completa - Medical History

## 📋 Tabla de Contenidos

- [Introducción](#introducción)
- [Requisitos del Sistema](#requisitos-del-sistema)
- [Parte 1: Instalación del Backend](#parte-1-instalación-del-backend)
  - [Instalación de Docker](#instalación-de-docker)
  - [Descarga del Backend](#descarga-del-backend)
  - [Configuración del Backend](#configuración-del-backend)
  - [Despliegue del Backend](#despliegue-del-backend)
  - [Verificación del Backend](#verificación-del-backend)
- [Parte 2: Instalación del Frontend](#parte-2-instalación-del-frontend)
  - [Instalación del Cliente Desktop](#instalación-del-cliente-desktop)
  - [Ejecutar la Aplicación](#ejecutar-la-aplicación)
- [Acceso a la API (Opcional)](#acceso-a-la-api-opcional)
- [Detener la Aplicación](#detener-la-aplicación)
- [Solución de Problemas](#solución-de-problemas)
- [Nota sobre Windows](#nota-sobre-windows)

---

## 🎯 Introducción

Esta guía te ayudará a instalar y ejecutar el **sistema completo de Medical History**, que consta de:

- **Backend API** (Go + GraphQL + MongoDB)
- **Cliente Desktop** (Flutter)

Todo el backend se ejecuta usando **Docker**, mientras que el frontend se instala como aplicación nativa de escritorio.

---

## 💻 Requisitos del Sistema

### Sistema Operativo

✅ **Ubuntu 20.04 o superior** (o derivados como Linux Mint, Pop!_OS, Elementary OS)  
❌ **Otras distribuciones Linux** - No probado  
❌ **Windows** - No soportado actualmente  
❌ **macOS** - No probado

### Hardware Mínimo

- **CPU**: 2 cores
- **RAM**: 4 GB disponibles (2 GB para backend, 2 GB para frontend)
- **Disco**: 10 GB de espacio libre
- **Red**: Conexión a Internet

### Permisos

- Acceso a `sudo` (necesario para instalar Docker y el frontend)

---

## �� Parte 1: Instalación del Backend

### Instalación de Docker

Si ya tienes Docker instalado, puedes [saltar a la siguiente sección](#descarga-del-backend).

#### Paso 1: Verificar si Docker está instalado

```bash
docker --version
```

Si ves una versión (ej: `Docker version 24.0.0`), Docker ya está instalado. Continúa al [Paso 3](#paso-3-verificar-docker-compose).

#### Paso 2: Instalar Docker en Ubuntu

```bash
# Actualizar el índice de paquetes
sudo apt update

# Instalar dependencias
sudo apt install -y ca-certificates curl gnupg lsb-release

# Agregar la clave GPG oficial de Docker
sudo mkdir -p /etc/apt/keyrings
curl -fsSL https://download.docker.com/linux/ubuntu/gpg | sudo gpg --dearmor -o /etc/apt/keyrings/docker.gpg

# Configurar el repositorio
echo \
  "deb [arch=$(dpkg --print-architecture) signed-by=/etc/apt/keyrings/docker.gpg] https://download.docker.com/linux/ubuntu \
  $(lsb_release -cs) stable" | sudo tee /etc/apt/sources.list.d/docker.list > /dev/null

# Instalar Docker Engine
sudo apt update
sudo apt install -y docker-ce docker-ce-cli containerd.io docker-buildx-plugin docker-compose-plugin

# Iniciar Docker
sudo systemctl start docker
sudo systemctl enable docker
```

#### Paso 3: Verificar Docker Compose

```bash
docker compose version
```

Deberías ver: `Docker Compose version v2.x.x`

#### Paso 4: Configurar permisos (Opcional pero recomendado)

```bash
# Agregar tu usuario al grupo docker
sudo usermod -aG docker $USER

# Aplicar cambios (cierra sesión y vuelve a entrar, o ejecuta:)
newgrp docker

# Verificar
docker ps
```

---

### Descarga del Backend

#### Opción 1: Clonar desde Git

```bash
# Navegar a tu directorio de proyectos
cd ~

# Clonar el repositorio
git clone https://gitlab.com/medical_history/medical_history_go_backend.git

# Entrar al directorio
cd medical_history_go_backend
```

#### Opción 2: Descargar ZIP

1. Descarga el archivo ZIP del repositorio
2. Extrae el contenido
3. Abre una terminal en el directorio extraído

---

### Configuración del Backend

#### Paso 1: Crear archivo de variables de entorno

```bash
# Copiar el archivo de ejemplo
cp .env.example .env
```

#### Paso 2: Editar credenciales

```bash
nano .env
```

**Cambia la contraseña de MongoDB**:

```bash
MONGO_ROOT_USER=admin
MONGO_ROOT_PASSWORD=TU_CONTRASEÑA_SEGURA_AQUI    # ⚠️ CAMBIAR ESTO
MONGO_DATABASE=medical_history_db
MONGO_PORT=27017

HTTP_PORT=8080
HTTPS_PORT=8443
GO_ENV=production
```

Presiona `Ctrl + O` para guardar, `Ctrl + X` para salir.

#### Paso 3: Crear archivos de configuración

```bash
# Copiar archivos de ejemplo
cp etc/config.example.json etc/config.json
cp etc/db.example.json etc/db.json
cp etc/http.example.json etc/http.json

# Usar configuración específica de Docker
cp etc/db.docker.json etc/db.json
```

---

### Despliegue del Backend

#### Iniciar los servicios

```bash
docker compose up -d
```

Este comando:
- Descarga las imágenes necesarias (primera vez: 5-10 minutos)
- Construye la imagen del backend
- Inicia MongoDB y el backend

#### Ver el progreso

```bash
# Ver logs en tiempo real
docker compose logs -f

# Presiona Ctrl + C para salir
```

Espera hasta ver:
```
medical-history-backend  | connected to MongoDB
medical-history-backend  | Starting server...
```

---

### Verificación del Backend

#### Verificar contenedores

```bash
docker compose ps
```

Deberías ver ambos servicios como `Up (healthy)`:

```
NAME                      STATUS              PORTS
medical-history-backend   Up (healthy)        0.0.0.0:8443->8443/tcp
medical-history-mongodb   Up (healthy)        0.0.0.0:27017->27017/tcp
```

#### Probar el endpoint HTTPS

```bash
curl -k https://localhost:8443/
```

**Nota**: El flag `-k` es necesario si usas certificados autofirmados.

---

## 🖥️ Parte 2: Instalación del Frontend

### Instalación del Cliente Desktop

#### Paso 1: Ubicar el paquete del frontend

El paquete del frontend debería estar en:
```
historial-medico-gob-1.0.0-linux-x64.tar.gz
```

Si no lo tienes, solicítalo al administrador del sistema.

#### Paso 2: Extraer el paquete

```bash
# Extraer el archivo
tar -xzf historial-medico-gob-1.0.0-linux-x64.tar.gz

# Entrar al directorio
cd historial-medico-gob-1.0.0-linux-x64
```

#### Paso 3: Ejecutar el instalador

```bash
sudo ./install.sh
```

El instalador:
- ✅ Verifica e instala dependencias (libsecret, libjsoncpp, GTK)
- ✅ Copia la aplicación a `/opt/medical_history_frontend/`
- ✅ Crea acceso directo en `/usr/local/bin/`
- ✅ Instala el icono y entrada del menú

#### Paso 4: Configurar conexión al backend

La aplicación debe configurarse para conectarse al backend en:
```
https://localhost:8443
```

Esta configuración se realiza en el archivo de configuración del frontend (`.env/dev.json` o similar).

---

### Ejecutar la Aplicación

#### Desde el menú de aplicaciones

1. Abre el menú de aplicaciones
2. Busca **"Historial Medico Gob."**
3. Click para ejecutar

#### Desde la terminal

```bash
medical_history_frontend
```

#### Primera ejecución

Al iniciar por primera vez:
1. La aplicación se conectará al backend en `https://localhost:8443`
2. Deberás iniciar sesión con las credenciales del administrador
3. El sistema estará listo para usar

---

## 🔌 Acceso a la API (Opcional)

Si necesitas acceder directamente a la API GraphQL para desarrollo o pruebas, te recomendamos usar **Altair GraphQL Client**.

### Instalar Altair GraphQL

#### Opción 1: Snap

```bash
sudo snap install altair
```

#### Opción 2: AppImage

1. Descarga desde: https://altairgraphql.dev/
2. Dale permisos de ejecución
3. Ejecuta el AppImage

### Configurar Altair

1. Abre Altair GraphQL
2. Configura la URL: `https://localhost:8443/graphql`
3. Si usas certificados autofirmados, desactiva la verificación SSL en las opciones

---

## 🛑 Detener la Aplicación

### Detener el frontend

Simplemente cierra la ventana de la aplicación.

### Detener el backend

```bash
# Detener servicios (mantiene los datos)
cd ~/medical_history_go_backend
docker compose down

# Detener y eliminar datos (⚠️ CUIDADO)
docker compose down -v
```

### Reiniciar el backend

```bash
docker compose restart
```

---

## 🔧 Solución de Problemas

### Backend: "Cannot connect to the Docker daemon"

```bash
# Verificar que Docker esté corriendo
sudo systemctl status docker

# Iniciar Docker
sudo systemctl start docker
```

### Backend: "port is already allocated"

```bash
# Ver qué proceso usa el puerto
sudo lsof -i :8443

# Cambiar el puerto en .env si es necesario
nano .env
# Cambiar HTTPS_PORT=8443 a otro puerto
docker compose up -d
```

### Backend: "error connecting to MongoDB"

```bash
# Verificar estado de MongoDB
docker compose ps mongodb

# Ver logs
docker compose logs mongodb

# Verificar configuración
cat etc/db.json
# Debe tener "host": "mongodb"

# Reiniciar
docker compose restart
```

### Frontend: No aparece en el menú

```bash
# Actualizar base de datos de aplicaciones
sudo update-desktop-database

# Actualizar caché de iconos
sudo gtk-update-icon-cache /usr/share/icons/hicolor/
```

### Frontend: Error de dependencias

```bash
# Instalar dependencias manualmente
sudo apt install -y libsecret-1-0 libsecret-1-dev libjsoncpp25 libgtk-3-0
```

### Frontend: No se conecta al backend

1. Verifica que el backend esté corriendo: `docker compose ps`
2. Verifica que el puerto 8443 esté accesible: `curl -k https://localhost:8443/`
3. Revisa la configuración del frontend (archivo `.env/dev.json`)

### Limpiar todo y empezar de nuevo

```bash
# Backend
cd ~/medical_history_go_backend
docker compose down -v
docker system prune -a

# Frontend
sudo /opt/medical_history_frontend/uninstall.sh
```

---

## ⚠️ Nota sobre Windows

**Esta aplicación NO está soportada en Windows.**

### Alternativas para usuarios de Windows:

1. **WSL2 (Windows Subsystem for Linux)**:
   - Instalar WSL2 con Ubuntu 22.04
   - Seguir esta guía dentro de WSL2
   - Funciona casi igual que Linux nativo

2. **Máquina Virtual**:
   - Usar VirtualBox o VMware
   - Instalar Ubuntu 22.04
   - Seguir esta guía normalmente

3. **Dual Boot**:
   - Instalar Ubuntu junto a Windows
   - Seguir esta guía en Ubuntu

---

## 🎉 ¡Instalación Completada!

Si seguiste todos los pasos, ahora tienes:

✅ Backend corriendo en Docker (puerto 8443)  
✅ MongoDB para almacenamiento de datos  
✅ Frontend Desktop instalado y funcional  
✅ Sistema completo de Medical History operativo

### Próximos pasos:

- Crear usuarios en el sistema
- Configurar certificados SSL válidos (opcional)
- Configurar backups automáticos de MongoDB
- Revisar la documentación de la API

---

## 📚 Recursos Adicionales

- [README.Docker.md](README.Docker.md) - Documentación técnica del backend
- [Docker Documentation](https://docs.docker.com/)
- [Altair GraphQL](https://altairgraphql.dev/)

---

## 📞 Soporte

Si encuentras problemas:

1. Revisa la sección de [Solución de Problemas](#solución-de-problemas)
2. Verifica los logs: `docker compose logs`
3. Consulta [README.Docker.md](README.Docker.md) para troubleshooting avanzado
4. Abre un issue en el repositorio

---

**Última actualización**: Febrero 2026  
**Versión**: 1.0.0  
**Plataforma**: Ubuntu/derivados
