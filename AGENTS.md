# Cadence

Cadence is a habit tracker and focus timer that shows NSGo on nine platforms, each in its own design language. Read [ARCHITECTURE.md](ARCHITECTURE.md) before coding, then the relevant subjects.

## Principles

- Write a screen once, against the contract in `look/`. Never branch a screen on the platform.
- Make each look follow its platform's published design language, not NSGo's `ui` look. Read [Looks](docs/architecture/looks.md) before changing one.
- Build only what [the requirements](docs/requirements.md) list. Ask before adding a feature, a service or a platform.
- Keep data on the device. Add no account, server or analytics.

## Working with the user

- Confirm with the user before choosing an answer to one of the [open questions](ARCHITECTURE.md#open-questions).
- Ask before using a paid service or changing repository settings.

## Verification

- The build and test commands are in [README Development](README.md#development).
- When a change touches a look, check it on that platform in light and dark, and compare it with the platform's own apps.

## Documentation

- Update a document only when a fact its reader needs changes.
- Avoid secondary labels and descriptions that restate a heading or value; let the layout explain.
- Write only what code and comments cannot show: purpose, boundaries and reasons, not names, fields, defaults or step-by-step behavior.
- Keep each document within its budget; check its size after editing it and trim it before handing off when it is over.
- Record user-visible outcomes as fragments in `changelog.d/`, as [its README](changelog.d/README.md) says, never directly in `CHANGELOG.md`. At release time, fold them into `CHANGELOG.md`; remove the published section once its GitHub Release is live.
- Do not write roadmap files; track planned work in GitHub Issues, with `Depends on #N` for order.
- Repair documents you touch instead of only appending to them.
- Keep `README.md` and `docs/readme/README.zh-CN.md` equivalent; everything else, including code comments, is English.
- Keep documentation on the code branch and reconcile it during merges.
