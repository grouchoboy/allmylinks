---
name: golang-migrate
description: Write and refine SQLite golang-migrate migrations in migrations/. Use when the user asks to "edit a migration", "create a migration", "write a migration", or update migration SQL, including empty or partially written up/down files.
---

# Write golang-migrate migrations

## Project context

- Database: SQLite3. Use SQLite-compatible SQL, not PostgreSQL or MySQL syntax.
- Migration directory: `migrations/` at the project root.
- Migration format: golang-migrate paired `<version>_<name>.up.sql` and `<version>_<name>.down.sql` files.
- The project uses sequential versions. New pairs can be scaffolded with `make migrate-create name=<name>`.

## Instructions

1. Resolve the destination before writing:
   - If the user specifies a migration filename, version, or name, use that migration and its matching up/down pair.
   - Otherwise, list migration filenames in `migrations/` and select the last migration in lexicographical order. Treat its up/down files as one migration; do not ask the user to choose a file.
   - This default also applies to requests such as "create a migration": the user may already have scaffolded empty files. Create a new pair only when the user explicitly requests a new version/pair, or when no migrations exist. Follow the existing naming and version-padding conventions; ask for the intended change or a descriptive name only if needed.
2. Read both destination files if they exist, even if they may be empty. Preserve unrelated SQL and build on any existing code. If one side is missing, create the matching file rather than choosing another migration.
3. Read relevant earlier up migrations in lexicographical order to understand the schema immediately before the target migration. Do not assume later migrations have already run. Clarify missing requirements instead of inventing tables, columns, defaults, or data-conversion behavior.
4. Write the requested schema or data changes in the up file and the corresponding rollback in the down file. Reverse dependent operations in the correct order. If rollback would discard data or cannot faithfully restore it, explain the limitation; ask before introducing unrequested destructive behavior.
5. Account for SQLite's ALTER TABLE limitations, constraints, indexes, and foreign keys. If a table rebuild is necessary, preserve existing data and recreate relevant constraints and indexes. Do not use golang-migrate-incompatible statement markers from other migration tools.
6. If the user indicates that an existing migration has already been applied or shared, explain that editing it will not update databases that already ran it and recommend a new migration. Do not silently rewrite applied history.
7. Keep the scope to the requested migration pair. Do not edit Go code, sqlc queries, generated files, or configuration. Do not apply or roll back migrations against the project's database unless explicitly requested.
8. After editing, briefly report the affected file paths, what changed, and any rollback limitations.
