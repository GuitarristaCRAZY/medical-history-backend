# 🚀 Framework de Testing GraphQL - Inicio Rápido

## ✅ Lo que hemos creado

Un framework completo y reutilizable para ejecutar tests automatizados de operaciones GraphQL con:

### 📦 Archivos principales

```
testing/
├── core/                             # Componentes modulares del framework
│   ├── types.go                     # Definiciones de tipos
│   ├── client.go                    # Cliente HTTP GraphQL
│   ├── auth.go                      # Autenticación
│   ├── runner.go                    # Ejecutor de tests
│   └── reporter.go                  # Generador de reportes
├── tester.go                        # API pública del framework
├── tests/                           # ⭐ Test suites organizadas por módulo
│   ├── main.go                      # Punto de entrada
│   ├── config.go                    # Configuración general
│   └── medicalevaluations/          # Tests del módulo Medical Evaluations
│       ├── helpers.go               # Utilidades
│       ├── test_cases_base.go       # Tests base
│       ├── test_cases_overlap.go    # Tests de solapamiento
│       ├── test_cases_vacation.go   # Tests de vacaciones
│       └── test_cases_success.go    # Tests exitosos
├── README.md                        # Documentación completa
├── testing_config.example.json      # Ejemplo de configuración
└── .gitignore                       # Ignora credenciales y resultados
```

## 🎯 Inicio Rápido

### Paso 1: Crear tu archivo de configuración

```bash
cd testing
cp testing_config.example.json testing_config.json
```

### Paso 2: Editar credenciales

Edita `testing/testing_config.json`:

```json
{
  "endpoint": "http://localhost:8080/",
  "timeout": 30,
  "verbose": true,
  "login": {
    "email": "TU_EMAIL_AQUÍ",
    "password": "TU_PASSWORD_AQUÍ"
  },
  "testData": {
    "patientId": "ID_PACIENTE_VÁLIDO",
    "doctorId": "ID_DOCTOR_VÁLIDO"
  }
}
```

### Paso 3: Asegurarte de que el servidor esté corriendo

```bash
# En una terminal separada
go run main.go
```

### Paso 4: Ejecutar los tests

```bash
```bash
# Ejecutar directamente
go run testing/tests/main.go

# O compilar primero
go build -o test_runner testing/tests/
./test_runner
```
```

## 📊 Output Esperado

```
================================================================================
🚀 Starting GraphQL Test Suite
================================================================================

🔐 Authenticating...
✅ Authentication successful

🧪 Running: BASE 1: RestPeriod del 1 al 10 de Enero 2024
--------------------------------------------------------------------------------
✅ PASSED: Operation successful
⏱️  Duration: 245ms

🧪 Running: ERROR 1: Período envuelto por período existente (ENVELOPED)
--------------------------------------------------------------------------------
✅ PASSED: Got expected error code '101'
⏱️  Duration: 123ms

...

================================================================================
📊 TEST SUMMARY
================================================================================

Total Tests:     9
✅ Passed:       9 (100.0%)
❌ Failed:       0 (0.0%)
⏱️  Total Time:   2.145s
⏱️  Average Time: 238ms
================================================================================

💾 Results saved to: testing/test_report_2025-11-17_14-30-45.json
```

## 🔧 Crear tus propios tests

### Opción 1: Modificar el ejemplo existente

Edita los archivos en `testing/tests/medicalevaluations/` y agrega tus propios test cases, o crea un nuevo directorio para otro módulo.

### Opción 2: Crear un nuevo archivo

```go
package main

import (
    "medical_history_go_backend/testing"
    "log"
)

func main() {
    // 1. Configurar
    config := testing.TestConfig{
        Endpoint:    "http://localhost:8080/",
        LoginQuery:  "tu query de login",
        LoginVars:   map[string]interface{}{ /* tus vars */ },
        LogoutQuery: "tu query de logout",
        Verbose:     true,
    }

    // 2. Crear tester
    tester := testing.NewGQLTester(config)

    // 3. Definir tests
    testCases := []testing.TestCase{
        {
            Name:        "Mi primer test",
            Operation:   "mutation MyMutation { ... }",
            Variables:   map[string]interface{}{ /* vars */ },
            ExpectError: false,
        },
        // más tests...
    }

    // 4. Ejecutar
    if err := tester.RunTestSuite(testCases); err != nil {
        log.Fatalf("Failed: %v", err)
    }
}
```

## 📖 Características Principales

### ✅ Autenticación Automática
- Login antes de los tests
- Logout después de los tests
- Mantiene la sesión con cookies

### ✅ Validaciones Flexibles
```go
// Validar éxito
ExpectError: false

// Validar error con código específico
ExpectError:  true,
ExpectedCode: "101",

// Validación personalizada
ValidateFunc: func(resp *testing.GraphQLResponse) error {
    // Tu lógica aquí
    return nil
}
```

### ✅ Reportes Detallados
- Resumen con estadísticas
- Duración de cada test
- Exportación a JSON
- Modo verbose para debugging

### ✅ Completamente Reutilizable
- Funciona con cualquier query/mutation
- No depende de tipos específicos
- Configurable por archivo JSON
- Fácil de extender

## 🎯 Casos de Uso

### Tests de Validaciones
```go
{
    Name:         "Validar solapamiento de períodos",
    Operation:    myMutation,
    Variables:    myVars,
    ExpectError:  true,
    ExpectedCode: "101",
}
```

### Tests de Integración
```go
{
    Name:        "Flujo completo de creación",
    Operation:   myMutation,
    Variables:   myVars,
    ExpectError: false,
}
```

### Tests con Validación Custom
```go
{
    Name:      "Validar estructura de respuesta",
    Operation: myQuery,
    Variables: myVars,
    ValidateFunc: func(resp *testing.GraphQLResponse) error {
        // Tu validación aquí
        return nil
    },
}
```

## 🛠️ Troubleshooting

### ❌ "authentication failed"
- Verifica credenciales en `config.json`
- Asegúrate que el servidor esté corriendo
- Revisa el endpoint

### ❌ "connection refused"
- El servidor no está corriendo
- Puerto incorrecto en `config.json`

### ❌ Tests fallan inesperadamente
- Activa `"verbose": true` en config
- Revisa que los IDs sean válidos
- Verifica que la BD tenga los datos necesarios

### ⚠️ "could not load config.json"
- Copia `config.example.json` a `config.json`
- Edita las credenciales
- Verifica que esté en el directorio `testing/`

## 📚 Documentación Completa

Ver `testing/README.md` para:
- Documentación detallada de API
- Ejemplos avanzados
- Tipos de datos
- Métodos disponibles
- Extensiones futuras

## 🎉 Siguiente Paso

**¡Ya puedes empezar!**

1. Copia `config.example.json` → `config.json`
2. Edita tus credenciales
3. Ejecuta: `go run testing/tests/main.go`
4. Ve los resultados

**Para crear tus propios tests:**
- Copia el ejemplo
- Modifica las operaciones GraphQL
- Define tus casos de prueba
- Ejecuta

¡Eso es todo! 🚀
