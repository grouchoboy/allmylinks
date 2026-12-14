---
name: sqlc-query
description: Draft, discuss, refine, and write SQLite SQL and sqlc queries in a user-specified .sql file. Use for requests such as "create a sqlc query", "add a query", "write SQL", or "refine this query".
---

# Write sqlc queries

## Project context

- Database: SQLite3.
- Schema: golang-migrate up migrations in `migrations/`.
- Query directory: `queries/`.
- Queries are used by sqlc with Go and `database/sql`.

## Instructions

1. Work conversationally: refine SQL supplied by the user or bootstrap a draft
   when asked. Iterate on behavior, SQL, and naming without treating every
   discussion turn as a request to edit a file. Discuss performance, benefits,
   drawbacks, and alternative query approaches as useful. Ground performance
   reasoning in SQLite behavior and the schema's indexes; distinguish expected
   trade-offs from measured results. Do not benchmark, run EXPLAIN, or change
   indexes or schema.

2. Before editing a file, require the user to specify the destination `.sql`
   file. If it is missing, ask for it; do not choose a file automatically.
   Drafting and discussion can happen before a destination is chosen.
    
3. Read the destination file if it exists. Read relevant `migrations/*.up.sql`
   in version order to understand the current schema, including later
   alterations and drops. Do not read `sqlc.yaml`, down migrations, or `app.db`.
    
4. Ask about missing query behavior when necessary. Do not invent tables or
   columns. If the schema cannot support the request, explain the mismatch
   rather than changing it.
    
5. Use the query name supplied by the user. If asked to suggest a name, propose
   a descriptive PascalCase name; if no name or naming direction is provided,
   ask whether the user has one or wants a suggestion.
    
6. When the user asks to add or update the query, write the agreed SQL and name
   in the specified file, preserving unrelated queries. Use SQLite-compatible
   SQL and the appropriate sqlc annotation (`:one`, `:many`, `:exec`, or
   `:execrows`). Use `RETURNING` when returned mutation rows are requested.
    
7. Follow the file's parameter conventions; otherwise prefer `sqlc.arg(name)`.
   Parameterize values, prefer explicit column lists, and use deterministic
   ordering when ordering or pagination is requested.
    
8. Only write the requested SQL. Do not create migrations, edit Go code or
   configuration, run generation, run tests, or perform validation.

9. After editing, briefly report the destination file and query names.
