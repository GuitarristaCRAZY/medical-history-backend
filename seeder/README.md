# Medical History Seeder

Script CLI para poblar la base de datos con datos de prueba masivos.

## Descripción

Este seeder crea automáticamente:
- **Datos Base**: WorkCenters, JobTitles, ItemCategories, Items, MovementConcepts, Users
- **Datos Médicos**: 100+ MedicalEvaluations, 100+ StockMovements

## Requisitos Previos

1. El backend debe estar ejecutándose (Docker Compose)
2. Debe existir un usuario administrador en la base de datos
3. Variables de entorno configuradas

## Configuración

### Variables de Entorno Requeridas

```bash
export SEED_ADMIN_EMAIL="admin@example.com"
export SEED_ADMIN_PASSWORD="tu_password_admin"
```

### Variables de Entorno Opcionales

```bash
export SEED_API_URL="https://localhost:8443/graphql"  # Default si no se especifica
```

## Uso

### 1. Levantar el backend

```bash
docker compose up -d
```

### 2. Configurar variables de entorno

```bash
export SEED_ADMIN_EMAIL="admin@example.com"
export SEED_ADMIN_PASSWORD="admin_password"
```

### 3. Ejecutar el seeder

```bash
go run cmd/seeder/main.go
```

## Flujo de Ejecución

El seeder ejecuta las siguientes fases automáticamente:

1. **Login como Admin** - Autenticación con credenciales de admin
2. **seedAdminData** - Crea datos base y usuarios (incluyendo médicos)
3. **Logout Admin** - Cierra sesión de admin
4. **Login como Médico** - Autenticación con médico creado
5. **seedMedicData** - Crea 100+ evaluaciones y 100+ movimientos
6. **Logout Médico** - Cierra sesión de médico

## Datos Generados

### Fase Admin (seedAdminData)

- **WorkCenters**: 8 centros de trabajo
- **JobTitles**: ~40 cargos laborales
- **ItemCategories**: 10 categorías de ítems
- **Items**: ~80-120 ítems con stock inicial (50-500 unidades)
- **MovementConcepts**: 10 conceptos de movimiento
- **Users**: 140-180 usuarios
  - Médicos: 15-20 (role: medic)
  - Pacientes: 120-150 (role: user)
  - Médicos externos: 5-8 (role: medic, isExternalMedic: true)

### Fase Médico (seedMedicData)

- **MedicalEvaluations**: 100-120 evaluaciones
  - Distribuidas en los últimos 6 meses
  - Tipos: regular (70%), preVacation (10%), postVacation (10%), preEmployment (5%), other (5%)
  - 30% incluyen período de reposo
  - Validación: 1 evaluación por paciente por día

- **StockMovements**: 100-150 movimientos
  - Entradas (40%): Compras, donaciones, ajustes
  - Salidas (60%): Entregas a pacientes, uso interno
  - Validación de stock disponible antes de salidas
  - 1-5 ítems por movimiento

## Credenciales del Médico Creado

El seeder crea un médico con credenciales conocidas:

- **Email**: `medico.seed@hospital.com`
- **Password**: `Medic123!Seed`

Puedes usar estas credenciales para hacer login en la aplicación después del seeding.

## Ejemplo de Salida

```
🌱 Medical History Seeder
========================

📡 API URL: https://localhost:8443/graphql
👤 Admin Email: admin@example.com

🔐 Fase 1: Autenticación como Admin
-----------------------------------
✅ Login admin exitoso

�� Fase 2: Seeding de Datos Base (Admin)
----------------------------------------
Creando WorkCenters, JobTitles, Categories, Items, Concepts, Users...
✅ seedAdminData completado exitosamente
   📊 Resumen:
      • WorkCenters: 8
      • JobTitles: 42
      • ItemCategories: 10
      • Items: 95
      • MovementConcepts: 10
      • Users: 156

🔓 Fase 3: Logout Admin
----------------------
✅ Logout admin exitoso

🔐 Fase 4: Autenticación como Médico
------------------------------------
👨‍⚕️  Médico: medico.seed@hospital.com
✅ Login médico exitoso

📦 Fase 5: Seeding de Datos Médicos
-----------------------------------
Creando 100+ MedicalEvaluations y 100+ StockMovements...
⏳ Esto puede tomar algunos minutos...

✅ seedMedicData completado exitosamente
   📊 Resumen:
      • MedicalEvaluations: 112
      • StockMovements: 127

🔓 Fase 6: Logout Médico
-----------------------
✅ Logout médico exitoso

🎉 ¡Seeding Completado Exitosamente!
====================================

📊 Resumen Total:
   Datos Base:
      • WorkCenters: 8
      • JobTitles: 42
      • ItemCategories: 10
      • Items: 95
      • MovementConcepts: 10
      • Users: 156

   Datos Médicos:
      • MedicalEvaluations: 112 ⭐
      • StockMovements: 127 ⭐

✨ La base de datos ha sido poblada con datos de prueba
```

## Solución de Problemas

### Error: "SEED_ADMIN_EMAIL y SEED_ADMIN_PASSWORD son requeridos"

Asegúrate de exportar las variables de entorno antes de ejecutar el seeder.

### Error: "Error en login admin"

Verifica que:
- El backend esté ejecutándose
- Las credenciales de admin sean correctas
- El usuario admin exista en la base de datos

### Error: "No se encontraron credenciales del médico"

Esto indica que `seedAdminData` no creó usuarios correctamente. Revisa los logs del backend.

### Error de conexión SSL

El seeder está configurado para aceptar certificados autofirmados. Si aún tienes problemas, verifica que el backend esté escuchando en HTTPS.

## Notas Importantes

- El seeder **NO limpia** datos existentes, agrega incrementalmente
- Los datos son **aleatorios** pero realistas
- Las fechas están distribuidas en los **últimos 6 meses**
- El stock de ítems se mantiene siempre **positivo**
- Las evaluaciones respetan la regla de **1 por paciente por día**
- Los períodos de reposo **no se solapan**

## Desarrollo

### Estructura del Código

```
seeddata/
├── types.go                    # Tipos y variable global de credenciales
├── helpers.go                  # Generadores de datos aleatorios
├── work_centers.go             # Crear centros de trabajo
├── job_titles.go               # Crear cargos
├── item_categories.go          # Crear categorías
├── items.go                    # Crear ítems
├── movement_concepts.go        # Crear conceptos
├── users.go                    # Crear usuarios (guarda credenciales)
├── medical_evaluations.go      # Crear evaluaciones
└── stock_movements.go          # Crear movimientos

cmd/seeder/
└── main.go                     # CLI principal
```

### Modificar Cantidades

Para cambiar las cantidades de datos generados, edita las constantes en los archivos correspondientes:

- `users.go`: `numDoctors`, `numPatients`, `numExternalDoctors`
- `medical_evaluations.go`: `targetEvaluations`
- `stock_movements.go`: `targetMovements`
