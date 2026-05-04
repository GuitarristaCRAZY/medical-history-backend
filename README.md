# Medical History — Backend

> 🌐 **Idiomas:** Español (este archivo) · [English](README.en.md)

Backend para la gestión de historiales médicos en una institución de salud: registra a los usuarios atendidos (pacientes, personal médico y administrativo), sus evaluaciones médicas, exámenes físicos, periodos de reposo y vacaciones, y el inventario de insumos médicos asociados a cada centro de trabajo.

## ¿De qué va el proyecto?

- **Usuarios y roles** ([models/user.go](models/user.go), [models/enums/roleenum.go](models/enums/roleenum.go)): toda persona en el sistema es un `User` con un rol (`admin`, `medic`, `organizer`). Cada usuario lleva sus banderas de actividad, bloqueo y conteo de fallos de login para frenar ataques de fuerza bruta.
- **Historial médico** ([models/medicalrecord.go](models/medicalrecord.go), [models/medicalevaluation.go](models/medicalevaluation.go), [models/physicalexamination.go](models/physicalexamination.go)): cada usuario atendido tiene un `MedicalRecord` con antecedentes personales y familiares, sobre el cual se anexan `MedicalEvaluation` y `PhysicalExamination` levantadas en consulta.
- **Reposos y vacaciones** ([models/restperiod.go](models/restperiod.go), [models/vacationperiod.go](models/vacationperiod.go)): periodos de reposo médico (con su clasificación, ver [models/enums/medicalrestkindenum.go](models/enums/medicalrestkindenum.go)) y periodos vacacionales asignados al usuario.
- **Centros de trabajo y cargos** ([models/workcenter.go](models/workcenter.go), [models/jobtitle.go](models/jobtitle.go)): cada usuario está adscrito a un `WorkCenter` y desempeña un `JobTitle`, datos clave para reportería.
- **Inventario médico** ([models/item.go](models/item.go), [models/itemcategory.go](models/itemcategory.go), [models/stock.go](models/stock.go), [models/stockmovement.go](models/stockmovement.go), [models/movementconcept.go](models/movementconcept.go), [models/movementdetail.go](models/movementdetail.go)): catálogo de insumos clasificados por categoría, con stock por centro de trabajo y movimientos (entradas, salidas, ajustes) registrados en lotes con su detalle línea a línea.
- **Permisos granulares** ([models/typeaccess.go](models/typeaccess.go), [models/user.go](models/user.go)): además del rol, cada usuario puede recibir permisos finos por módulo y operación. El catálogo de permisos vive en `TypeAccess` y se sincroniza al arrancar el servidor.
- **Subidas de archivos** ([models/upload.go](models/upload.go)): adjuntos asociados a las entidades del dominio.
- **Reportes** ([resolvers/objectTypes/reportgenerator](resolvers/objectTypes/reportgenerator)): generación de documentos (expuesta también vía REST, no solo GraphQL).
- **Bitácora del sistema** ([models/systeminfo.go](models/systeminfo.go), [models/changelog.go](models/changelog.go)): metadatos de versión y registro de cambios.

## 🧭 Por dónde empezar — lee el schema GraphQL

> Si es la primera vez que abres este proyecto, empieza siempre por aquí.

El schema GraphQL es el punto centralizado del dominio: ahí viven los tipos, las operaciones de lectura y escritura, los inputs y los contratos que el resto del código se limita a implementar. Los archivos de [models/](models/) son los structs que serializan esos tipos contra MongoDB, y [resolvers/objectTypes/](resolvers/objectTypes/) son las funciones que ejecutan cada operación. Por eso, leer el schema antes que el código es la forma más rápida de entender cómo funciona el sistema.

Orden de lectura recomendado:

1. [schema/schema.gql](schema/schema.gql) — raíz: declara `Query` y `Mutation`.
2. [schema/types.gql](schema/types.gql) — tipos transversales (`SystemInfo`, `ChangeLog`) y los root resolvers `systemInfo` y `addChangeLog`.
3. [schema/scalars.gql](schema/scalars.gql) y [schema/directives.gql](schema/directives.gql) — escalares custom (`Email`, `CellPhone`, `DateTime`, `Latitude`, etc.) y directivas reutilizables (`@paginate`, `@sort`, `@search`).
4. [schema/objectTypes/](schema/objectTypes/) — un subdirectorio por entidad del dominio.

Cada subdirectorio en [schema/objectTypes/](schema/objectTypes/) sigue la misma forma:

- `type.gql` — definición del tipo.
- `input.gql` — inputs para mutaciones.
- `enum.gql` — enums asociados (cuando aplica).
- `queries.gql` — operaciones de lectura.
- `mutations.gql` — operaciones de escritura.

Recorrido sugerido del flujo de negocio principal (consulta médica e inventario):

[user](schema/objectTypes/user) → [medicalRecord](schema/objectTypes/medicalRecord) → [medicalEvaluation](schema/objectTypes/medicalEvaluation) → [physicalExamination](schema/objectTypes/physicalExamination) → [restPeriod](schema/objectTypes/restPeriod) → [item](schema/objectTypes/item) → [stockMovement](schema/objectTypes/stockMovement) → [workCenter](schema/objectTypes/workCenter) → [typeAccess](schema/objectTypes/typeAccess).

Una vez claro el schema, [models/](models/) y [resolvers/objectTypes/](resolvers/objectTypes/) son su implementación directa.

## Stack técnico

- **Go** 1.24.1 (ver [go.mod](go.mod)).
- **GraphQL**: [github.com/pjmd89/gogql](https://github.com/pjmd89/gogql) — server, parser y motor de directivas.
- **Persistencia**: MongoDB vía [github.com/pjmd89/mongomodel](https://github.com/pjmd89/mongomodel) (driver oficial `go.mongodb.org/mongo-driver`).
- **Servidor HTTP/HTTPS**: `pjmd89/gogql/lib/http` con soporte multi-host, certificados TLS y endpoints por modo.
- **Hashing de contraseñas**: Argon2 (`systemutils.NewArgon2()` de `pjmd89/goutils`).
- **Endpoints expuestos** (ver [etc/http.json](etc/http.json)):
  - `/` — GraphQL (queries, mutations).
  - `/files/` — servir archivos estáticos.
  - `/ws` — WebSocket.
  - `/generate` — REST para generación de documentos/reportes.
- **Geocodificación opcional**: [codingsince1985/geo-golang](https://github.com/codingsince1985/geo-golang).

## Estructura del repositorio

```
.
├── main.go                # Entry point: registra ObjectTypes, scalars, directivas y los hooks HTTP/Auth
├── go.mod / go.sum        # Módulo y dependencias
├── schema/                # Schema GraphQL (fuente de la verdad del dominio)
│   ├── schema.gql
│   ├── types.gql
│   ├── scalars.gql
│   ├── directives.gql
│   ├── directives/
│   └── objectTypes/       # Un subdirectorio por entidad
├── models/                # Structs que mapean los tipos GraphQL a MongoDB
│   └── enums/             # Enums del dominio
├── resolvers/             # Implementación de los resolvers
│   ├── objectTypes/       # Resolvers por entidad (queries, mutations, definitions)
│   ├── scalars/           # Implementación de cada scalar custom
│   └── directives/        # Implementación de @paginate, @sort, @search
├── lib/                   # Helpers transversales
│   ├── auth.go            # Matriz de autorización por rol (lib.Auth)
│   ├── config.go          # Carga de etc/config.json en SysConf
│   ├── edge.go            # Helper para tipos Edge<T> (paginación)
│   ├── generateauth/      # Build tag generateauth (regenera la matriz)
│   ├── gql_errors/        # Códigos de error GraphQL del proyecto
│   └── utils/             # Sesiones, OpenStreetMap, helpers de resolvers
├── etc/                   # Configuración y certificados TLS
├── seeder/                # Datos de inicialización para entornos limpios
├── testing/               # Utilidades de pruebas manuales
├── others/                # Recursos auxiliares
├── docker-compose.yml     # Stack para levantar Mongo + backend
├── dockerfile             # Imagen del backend
└── guia_de_instalacion.md # Guía paso a paso para despliegue completo
```

Los archivos con cabecera *“Generado por gqlgenerate”* (como [main.go](main.go)) se sobrescriben cuando se regeneran tipos. Para ediciones manuales, hazlas en los resolvers, models, lib y etc — nunca en archivos marcados como generados.

## Configuración

Todos los archivos viven en [etc/](etc/) y se copian desde sus `*.example.json` (ver [.gitignore](.gitignore#L20-L23)):

- [etc/config.json](etc/config.json) — apunta a los demás archivos de configuración, define las rutas de logs (`systemlog`, `accesslog`) y el bloque `adminConfig` con los datos del usuario administrador que se crea automáticamente al arrancar.
- [etc/http.json](etc/http.json) — puertos (`httpPort` 8080, `httpsPort` 8443), nombre de la cookie de sesión (`MEDICAL_HISTORY`), `sessionPath` (`/var/tmp/medical_history`), `sessionMaxLifetime` y la lista de servidores virtuales con sus paths (`gql`, `file`, `websocket`, `rest`).
- [etc/db.json](etc/db.json) — conexión a MongoDB (`host`, `port`, `user`, `pass`, `db`). Existe también [etc/db.docker.json](etc/db.docker.json) con el host apuntando al contenedor `mongodb` para el stack de Compose.
- [etc/http/certs/localhost/](etc/http/certs/localhost) — `cert.pem` y `key.pem` para HTTPS de desarrollo. La ruta exacta está cableada en [etc/http.json](etc/http.json).

## Cómo ejecutarlo

Requisitos:

- Go 1.24+.
- MongoDB accesible (por defecto en `127.0.0.1:27017`, base `medical_history_db` — ver [etc/db.json](etc/db.json)).
- Certificados TLS de desarrollo en [etc/http/certs/localhost/](etc/http/certs/localhost) si dejas `enableHttps: true`.
- [Delve](https://github.com/go-delve/delve) (`dlv`) si vas a depurar.

Primer arranque:

```bash
go mod download
```

### Ejecución recomendada: depuración con Delve

La forma preferida durante desarrollo es lanzar el backend desde el debugger usando la configuración ya definida en [.vscode/launch.json](.vscode/launch.json). La configuración a usar es **`Medical History - Backend`** y activa los build tags:

- **`debugmode`** — habilita logs verbosos del sistema (la bandera `debugmode.Enabled` se imprime al arrancar, ver [main.go:95](main.go#L95)).
- **`generateauth`** — regenera automáticamente la matriz de autorización a partir del schema al iniciar (ver [lib/generateauth/generateon.go](lib/generateauth/generateon.go) y la llamada en [main.go:113-115](main.go#L113-L115)). Sin este tag, el binario usa la matriz ya compilada en [lib/auth.go](lib/auth.go).

Dos formas equivalentes de arrancar:

- **Desde VS Code**: abre el panel **Run and Debug**, selecciona **`Medical History - Backend`** y pulsa F5.
- **Desde terminal** (replicando los `buildFlags` del launch.json):

  ```bash
  dlv debug --build-flags="-tags 'debugmode generateauth'" .
  ```

### Ejecución sin debugger

Como alternativa secundaria:

```bash
go run .
```

Esta forma no incluye los build tags de desarrollo: no escribe logs verbosos ni regenera la matriz de autorización.

Por defecto el servidor escucha HTTP en **`8080`** y HTTPS en **`8443`**. El endpoint GraphQL queda en **`/`** (por ejemplo, `https://localhost:8443/`) y el endpoint REST de reportes en **`/generate`**.

## Autenticación y autorización

1. **Login** ([resolvers/objectTypes/user/mutations.go](resolvers/objectTypes/user/mutations.go)): el cliente envía credenciales; si el usuario no está bloqueado y la contraseña valida contra el hash Argon2 almacenado, se emite la sesión.
2. **Cookie de sesión**: el servidor entrega la cookie **`MEDICAL_HISTORY`** definida en [etc/http.json](etc/http.json#L4). Las sesiones se almacenan en disco bajo `sessionPath` (`/var/tmp/medical_history`).
3. **Hook `OnAuthorizate`** ([main.go:136-151](main.go#L136-L151)): se ejecuta antes de cada resolver. Recupera la sesión, obtiene el `userID` y delega la validación.
4. **Verificación por rol** ([lib/auth.go](lib/auth.go)): `OnAuthorizate` consulta la matriz `lib.Auth` (`Mutation`/`Query` → tipo destino → resolver → roles permitidos). Si la combinación no aparece, la operación se considera pública para el sistema y pasa sin más checks.
5. **Permisos granulares por módulo** ([resolvers/objectTypes/user/queries.go:56-76](resolvers/objectTypes/user/queries.go#L56-L76)): para usuarios no admin, `UserIsAuthorized` cruza el catálogo `TypeAccess` con el array `permissions` del usuario en la base de datos. Solo si el usuario tiene explícitamente la combinación `(name=DstType, operations=Resolver)` se autoriza la operación.
6. **Hashing y bloqueo**: las contraseñas se hashean con Argon2 (`systemutils.NewArgon2()`); cada login fallido incrementa `loginFailures` en el documento del usuario y, una vez superado el umbral, `isBlocked` queda en `true` hasta que un admin lo libere.

Al primer arranque, [main.go:106-111](main.go#L106-L111) crea el usuario admin con los datos de `adminConfig` en [etc/config.json](etc/config.json) si no existe, y [main.go:98-103](main.go#L98-L103) sincroniza el catálogo `TypeAccess` desde el código.

## Convenciones del schema

- **Paginación estilo Relay** con tipos `Edge<T>` ([lib/edge.go](lib/edge.go), [models/edgeuser.go](models/edgeuser.go) y resto de `edge*.go`): cada listado retorna `edges` y `pageInfo` (ver [models/pageinfo.go](models/pageinfo.go)).
- **Directivas reutilizables** registradas en [main.go:210-212](main.go#L210-L212): `@paginate`, `@sort`, `@search` ([schema/directives.gql](schema/directives.gql)).
- **Scalars custom** ([schema/scalars.gql](schema/scalars.gql), [resolvers/scalars/](resolvers/scalars/)): `URL`, `Latitude`, `Longitude`, `Date`, `Birthday`, `DateTime`, `Age`, `Name`, `Description`, `Email`, `GeoAddress`, `CellPhone`. El scalar **`ID`** serializa `primitive.ObjectID` de Mongo a string.
- **Permisos sincronizados desde código**: el catálogo de `TypeAccess` se reconcilia en cada arranque ([main.go:98-103](main.go#L98-L103)), de modo que los permisos disponibles siempre reflejan el estado actual del binario.

## Logs

- Sistema: [etc/error.log](etc/error.log) — ruta declarada en [etc/config.json](etc/config.json) bajo `systemlog`.
- Acceso: [etc/access.log](etc/access.log) — declarada en `accesslog`.
- El nivel de detalle aumenta cuando se compila con el build tag `debugmode` (`github.com/pjmd89/goutils/systemutils/debugmode`), que es el que activa la configuración **`Medical History - Backend`** del [launch.json](.vscode/launch.json).
