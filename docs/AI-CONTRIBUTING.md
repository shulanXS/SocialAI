# AI Contributing Guide — SocialAI

This project is designed for AI-augmented development. Follow these rules to ensure maintainability and predictability.

## Before Any Change

1. Read `.cursor/rules/PROJECT_STRUCTURE.md` — understand the layout
2. Read `.cursor/rules/CODING_STANDARDS.md` — follow the conventions
3. Identify the target feature directory (`internal/auth/`, `internal/image/`, etc.)

## Module Location Map

| Feature | Directory | Entry File |
|---------|----------|-----------|
| User registration/login | `internal/auth/` | `handler.go` → `service.go` → `repo.go` → `db/queries/` |
| Image upload/list/delete | `internal/image/` | Same chain |
| JWT/Auth middleware | `internal/middleware/auth.go` | — |
| Rate limiting | `internal/middleware/ratelimit.go` | — |
| Config | `internal/config/config.go` | — |
| Database queries | `internal/db/queries/` | `.sql.go` files |

## Change Rules

### Scope

- **One file per change**: modify one file per logical step
- **≤50 lines diff per change**: if a change exceeds this, split it across multiple steps
- **One feature at a time**: do not mix auth changes with image changes

### How to Add a New Feature

1. Create feature directory: `internal/{feature}/`
2. Create `model.go` — define request/response types and domain models
3. Create `errors.go` — define sentinel errors
4. Create `repo.go` — call sqlc queries
5. Create `service.go` — business logic
6. Create `handler.go` — HTTP layer
7. Wire up in `cmd/server/main.go`
8. Write tests alongside the code

### How to Modify Existing Logic

1. Read the feature chain: `handler.go` → `service.go` → `repo.go`
2. Identify which file needs the change
3. Make the minimal necessary change
4. If the change affects multiple files, do them in dependency order (repo → service → handler)

### Code Generation

- `sqlc generate` for database code — regenerate after any `.sql` file change
- Do NOT manually edit `*.sql.go` files — they are generated
- If sqlc fails, fix the `.sql` files in `internal/db/queries/`

### Naming

When uncertain, prefer:
- **Verbose but clear** over short and cryptic: `GetUserByEmail` not `GetUser`
- **Consistent with existing codebase** over personal preference
- **Feature directory** over adding new directories

## What NOT to Do

- Do NOT add files to `pkg/` unless truly cross-module reusable
- Do NOT create `impl/`, `usecase/`, `domain/` directories
- Do NOT write raw SQL outside `internal/db/queries/` files
- Do NOT store tokens in localStorage or Zustand
- Do NOT add global state or singletons outside of `config/`
- Do NOT add features not in the MVP scope (user auth, image CRUD, search, pagination)
- Do NOT log Authorization headers or tokens
- Do NOT exceed file line limits (150 Go / 200 TS)
