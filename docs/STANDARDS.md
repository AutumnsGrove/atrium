# Standards

The house standard is `homelab/docs/project-start.md` section 2. Only the local choices are here.

- Go: standard library first, `log/slog`, errors wrapped with `%w`, context first, deadlines on I/O.
- Frontend: Svelte 5 runes, TypeScript strict, plain CSS with custom properties, no component library.
- One typed client module; components do not call `fetch`.
- 44 px targets, focus rings, reduced motion, state never by colour alone, every route reachable at
  every layout.
- Done means `make check` is green and the docs match.
