# Medical History — Backend

> 🌐 **Languages:** [Español](README.md) · English (this file)

Backend for managing medical histories at a healthcare institution: it tracks the people the institution attends to (patients, medical and administrative staff), their medical evaluations, physical examinations, rest and vacation periods, and the medical-supplies inventory tied to each work center.

## What the project is about

- **Users and roles** ([models/user.go](models/user.go), [models/enums/roleenum.go](models/enums/roleenum.go)): every person in the system is a `User` carrying a role (`admin`, `medic`, `organizer`). Each user keeps active/blocked flags and a failed-login counter to slow brute-force attempts.
- **Medical record** ([models/medicalrecord.go](models/medicalrecord.go), [models/medicalevaluation.go](models/medicalevaluation.go), [models/physicalexamination.go](models/physicalexamination.go)): every patient has a `MedicalRecord` holding personal and family history; `MedicalEvaluation` and `PhysicalExamination` entries are appended to it during consultation.
- **Rest and vacation periods** ([models/restperiod.go](models/restperiod.go), [models/vacationperiod.go](models/vacationperiod.go)): medical rest periods (with their classification, see [models/enums/medicalrestkindenum.go](models/enums/medicalrestkindenum.go)) and vacation periods assigned to a user.
- **Work centers and job titles** ([models/workcenter.go](models/workcenter.go), [models/jobtitle.go](models/jobtitle.go)): each user is attached to a `WorkCenter` and holds a `JobTitle` — both critical for reporting.
- **Medical inventory** ([models/item.go](models/item.go), [models/itemcategory.go](models/itemcategory.go), [models/stock.go](models/stock.go), [models/stockmovement.go](models/stockmovement.go), [models/movementconcept.go](models/movementconcept.go), [models/movementdetail.go](models/movementdetail.go)): catalog of supplies grouped by category, stock per work center, and movements (inflows, outflows, adjustments) recorded as headers with line-by-line detail.
- **Granular permissions** ([models/typeaccess.go](models/typeaccess.go), [models/user.go](models/user.go)): on top of the role, each user can hold fine-grained permissions per module/operation. The catalog lives in `TypeAccess` and is reconciled on server startup.
- **File uploads** ([models/upload.go](models/upload.go)): attachments related to domain entities.
- **Reports** ([resolvers/objectTypes/reportgenerator](resolvers/objectTypes/reportgenerator)): document generation, exposed both via GraphQL and a dedicated REST endpoint.
- **System log** ([models/systeminfo.go](models/systeminfo.go), [models/changelog.go](models/changelog.go)): version metadata and changelog entries.

## 🧭 Where to start — read the GraphQL schema

> If this is your first time with the project, always start here.

The GraphQL schema is the single source of truth for the domain: types, queries, mutations, inputs and contracts all live there; everything else is just an implementation of what the schema declares. The files under [models/](models/) are the structs that serialize those types against MongoDB, and [resolvers/objectTypes/](resolvers/objectTypes/) holds the functions that resolve every operation. Reading the schema before diving into the code is the fastest way to understand the system.

Recommended reading order:

1. [schema/schema.gql](schema/schema.gql) — root: declares `Query` and `Mutation`.
2. [schema/types.gql](schema/types.gql) — cross-cutting types (`SystemInfo`, `ChangeLog`) and the root resolvers `systemInfo` and `addChangeLog`.
3. [schema/scalars.gql](schema/scalars.gql) and [schema/directives.gql](schema/directives.gql) — custom scalars (`Email`, `CellPhone`, `DateTime`, `Latitude`, …) and reusable directives (`@paginate`, `@sort`, `@search`).
4. [schema/objectTypes/](schema/objectTypes/) — one subdirectory per domain entity.

Each subdirectory in [schema/objectTypes/](schema/objectTypes/) follows the same shape:

- `type.gql` — type definition.
- `input.gql` — inputs for mutations.
- `enum.gql` — associated enums (when applicable).
- `queries.gql` — read operations.
- `mutations.gql` — write operations.

Suggested walk-through of the main business flow (medical consultation and inventory):

[user](schema/objectTypes/user) → [medicalRecord](schema/objectTypes/medicalRecord) → [medicalEvaluation](schema/objectTypes/medicalEvaluation) → [physicalExamination](schema/objectTypes/physicalExamination) → [restPeriod](schema/objectTypes/restPeriod) → [item](schema/objectTypes/item) → [stockMovement](schema/objectTypes/stockMovement) → [workCenter](schema/objectTypes/workCenter) → [typeAccess](schema/objectTypes/typeAccess).

Once the schema clicks, [models/](models/) and [resolvers/objectTypes/](resolvers/objectTypes/) are its direct implementation.

## Tech stack

- **Go** 1.24.1 (see [go.mod](go.mod)).
- **GraphQL**: [github.com/pjmd89/gogql](https://github.com/pjmd89/gogql) — server, parser and directive engine.
- **Persistence**: MongoDB through [github.com/pjmd89/mongomodel](https://github.com/pjmd89/mongomodel) (official driver `go.mongodb.org/mongo-driver`).
- **HTTP/HTTPS server**: `pjmd89/gogql/lib/http` with multi-host support, TLS certificates and per-mode endpoints.
- **Password hashing**: Argon2 (`systemutils.NewArgon2()` from `pjmd89/goutils`).
- **Exposed endpoints** (see [etc/http.json](etc/http.json)):
  - `/` — GraphQL (queries, mutations).
  - `/files/` — static files.
  - `/ws` — WebSocket.
  - `/generate` — REST endpoint for document/report generation.
- **Optional geocoding**: [codingsince1985/geo-golang](https://github.com/codingsince1985/geo-golang).

## Repository layout

```
.
├── main.go                # Entry point: registers ObjectTypes, scalars, directives and HTTP/Auth hooks
├── go.mod / go.sum        # Module and dependencies
├── schema/                # GraphQL schema (the domain's source of truth)
│   ├── schema.gql
│   ├── types.gql
│   ├── scalars.gql
│   ├── directives.gql
│   ├── directives/
│   └── objectTypes/       # One subdirectory per entity
├── models/                # Structs mapping the GraphQL types to MongoDB
│   └── enums/             # Domain enums
├── resolvers/             # Resolver implementations
│   ├── objectTypes/       # Per-entity resolvers (queries, mutations, definitions)
│   ├── scalars/           # Implementation of each custom scalar
│   └── directives/        # Implementation of @paginate, @sort, @search
├── lib/                   # Cross-cutting helpers
│   ├── auth.go            # Role-based authorization matrix (lib.Auth)
│   ├── config.go          # Loads etc/config.json into SysConf
│   ├── edge.go            # Helper for Edge<T> (pagination)
│   ├── generateauth/      # generateauth build tag (regenerates the matrix)
│   ├── gql_errors/        # Project-specific GraphQL error codes
│   └── utils/             # Sessions, OpenStreetMap, resolver helpers
├── etc/                   # Configuration and TLS certificates
├── seeder/                # Bootstrap data for clean environments
├── testing/               # Manual test utilities
├── others/                # Auxiliary resources
├── docker-compose.yml     # Compose stack for Mongo + backend
├── dockerfile             # Backend image
└── guia_de_instalacion.md # Step-by-step deployment guide
```

Files carrying the *“Generado por gqlgenerate”* header (such as [main.go](main.go)) get overwritten when types are regenerated. Manual edits should always live in resolvers, models, lib and etc — never in files marked as generated.

## Configuration

All files live in [etc/](etc/) and are copied from their `*.example.json` counterparts (see [.gitignore](.gitignore#L20-L23)):

- [etc/config.json](etc/config.json) — points to the rest of the config files, sets log paths (`systemlog`, `accesslog`) and holds the `adminConfig` block used to auto-create the administrator account on startup.
- [etc/http.json](etc/http.json) — ports (`httpPort` 8080, `httpsPort` 8443), session cookie name (`MEDICAL_HISTORY`), `sessionPath` (`/var/tmp/medical_history`), `sessionMaxLifetime` and the list of virtual servers with their paths (`gql`, `file`, `websocket`, `rest`).
- [etc/db.json](etc/db.json) — MongoDB connection (`host`, `port`, `user`, `pass`, `db`). [etc/db.docker.json](etc/db.docker.json) is also provided, with the host pointing at the `mongodb` container for the Compose stack.
- [etc/http/certs/localhost/](etc/http/certs/localhost) — `cert.pem` and `key.pem` for development HTTPS. The exact path is wired into [etc/http.json](etc/http.json).

## Running it

Requirements:

- Go 1.24+.
- A reachable MongoDB instance (defaults to `127.0.0.1:27017`, database `medical_history_db` — see [etc/db.json](etc/db.json)).
- Development TLS certificates in [etc/http/certs/localhost/](etc/http/certs/localhost) if you keep `enableHttps: true`.
- [Delve](https://github.com/go-delve/delve) (`dlv`) if you plan to debug.

First-time setup:

```bash
go mod download
```

### Recommended: run with the Delve debugger

The preferred way during development is to launch the backend from the debugger using the configuration already defined in [.vscode/launch.json](.vscode/launch.json). The configuration to pick is **`Medical History - Backend`**, which enables the build tags:

- **`debugmode`** — turns on verbose system logging (the `debugmode.Enabled` flag is printed at startup, see [main.go:95](main.go#L95)).
- **`generateauth`** — regenerates the authorization matrix from the schema on startup (see [lib/generateauth/generateon.go](lib/generateauth/generateon.go) and the call at [main.go:113-115](main.go#L113-L115)). Without this tag, the binary just uses the matrix already compiled into [lib/auth.go](lib/auth.go).

Two equivalent ways to start:

- **From VS Code**: open the **Run and Debug** panel, pick **`Medical History - Backend`** and press F5.
- **From the terminal** (mirroring the launch.json `buildFlags`):

  ```bash
  dlv debug --build-flags="-tags 'debugmode generateauth'" .
  ```

### Running without the debugger

As a secondary alternative:

```bash
go run .
```

This form skips the development build tags: no verbose logs and no authorization-matrix regeneration.

By default the server listens on HTTP **`8080`** and HTTPS **`8443`**. The GraphQL endpoint is served at **`/`** (e.g. `https://localhost:8443/`) and the REST report endpoint at **`/generate`**.

## Authentication and authorization

1. **Login** ([resolvers/objectTypes/user/mutations.go](resolvers/objectTypes/user/mutations.go)): the client sends credentials; if the user is not blocked and the password matches the stored Argon2 hash, a session is issued.
2. **Session cookie**: the server returns the **`MEDICAL_HISTORY`** cookie defined in [etc/http.json](etc/http.json#L4). Sessions are persisted on disk under `sessionPath` (`/var/tmp/medical_history`).
3. **`OnAuthorizate` hook** ([main.go:136-151](main.go#L136-L151)): runs before every resolver. It recovers the session, extracts the `userID` and delegates the check.
4. **Role check** ([lib/auth.go](lib/auth.go)): `OnAuthorizate` looks up the `lib.Auth` matrix (`Mutation`/`Query` → destination type → resolver → allowed roles). If the combination is not present, the operation is considered system-public and passes through without further checks.
5. **Granular module permissions** ([resolvers/objectTypes/user/queries.go:56-76](resolvers/objectTypes/user/queries.go#L56-L76)): for non-admin users, `UserIsAuthorized` joins the `TypeAccess` catalog with the user's `permissions` array in the database. Only if the user explicitly holds the `(name=DstType, operations=Resolver)` pair is the call authorized.
6. **Hashing and lockout**: passwords are hashed with Argon2 (`systemutils.NewArgon2()`); every failed login bumps `loginFailures` on the user document and, once the threshold is exceeded, `isBlocked` flips to `true` until an admin clears it.

On first startup, [main.go:106-111](main.go#L106-L111) seeds the administrator user from `adminConfig` in [etc/config.json](etc/config.json) if it doesn't exist yet, and [main.go:98-103](main.go#L98-L103) reconciles the `TypeAccess` catalog from code.

## Schema conventions

- **Relay-style pagination** via `Edge<T>` types ([lib/edge.go](lib/edge.go), [models/edgeuser.go](models/edgeuser.go) and the rest of `edge*.go`): every listing returns `edges` and `pageInfo` (see [models/pageinfo.go](models/pageinfo.go)).
- **Reusable directives** registered in [main.go:210-212](main.go#L210-L212): `@paginate`, `@sort`, `@search` ([schema/directives.gql](schema/directives.gql)).
- **Custom scalars** ([schema/scalars.gql](schema/scalars.gql), [resolvers/scalars/](resolvers/scalars/)): `URL`, `Latitude`, `Longitude`, `Date`, `Birthday`, `DateTime`, `Age`, `Name`, `Description`, `Email`, `GeoAddress`, `CellPhone`. The **`ID`** scalar serializes Mongo `primitive.ObjectID` values to string.
- **Permissions reconciled from code**: the `TypeAccess` catalog is rebuilt on every startup ([main.go:98-103](main.go#L98-L103)), so the available permissions always reflect the running binary's state.

## Logs

- System: [etc/error.log](etc/error.log) — path declared in [etc/config.json](etc/config.json) under `systemlog`.
- Access: [etc/access.log](etc/access.log) — declared under `accesslog`.
- Verbosity ramps up when the binary is built with the `debugmode` build tag (`github.com/pjmd89/goutils/systemutils/debugmode`), which is exactly what the **`Medical History - Backend`** entry in [launch.json](.vscode/launch.json) enables.
