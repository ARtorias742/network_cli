# Security Policy

Report vulnerabilities privately to the maintainers — do not open a public
issue. Include reproduction steps; never attach real tokens.

## Operational notes

- Keep `.env` values out of the repository; use `.env.example` for placeholders.
- Rotate any credential ever committed; removing it from HEAD does not purge git history.
- Dependency audits and secret scanning run in CI.
