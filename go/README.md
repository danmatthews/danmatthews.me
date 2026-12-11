# Dan Matthews' blog on Laravel for Go

Created with the official Laravel CLI 0.5.2 using `laravel new go --go`, then ported onto `go.laravel.com` v0.3.0. The original PHP application is preserved in `../php/`. The installer-generated scaffold is a separate commit, before the blog changes.

Laravel provides routing, middleware, CSRF protection, session authentication, remember cookies, validation, SQLite models/migrations, storage, cache locks, console commands, HTTP/process clients, head metadata and Inertia 3. The blog supplies its Markdown/front-matter parser, feed, gallery ordering and preview-card template. The original Vue components replace the scaffold's React frontend.

## Run locally

Use Go 1.27+, Node 22.18+ and the official [Laravel installer](https://laravel.com/go/docs/installation). Run these commands from `go/`:

```sh
cp .env.example .env # first installation only
npm ci
go mod download
go run . key:generate
go run . migrate
npm run build
go run . serve
```

In an Amp orb, run `.agents/setup` from the repository root, then `amp orb services ensure`. The PHP and Go applications have separate portals, databases and session cookies. Orb setup does not import live photos or enable management.

## Content and management

The blog includes posts, links, type filters, infinite scrolling, topics, stable-ID post redirects, About/Work/Uses, Atom feed, SEO metadata, light/dark themes, and the mini-painting gallery with pagination and keyboard lightbox. Management retains uploads (including the Vue photo resizing/EXIF flow), caption/date editing, date placement, manual order and deletion.

```sh
go run . graphein:post
go run . graphein:link
go run . graphein:build-posts --json
go run . minipainting:pull --from=https://danmatthews.me
```

`graphein:build-posts` needs Chrome: set `PUPPETEER_EXECUTABLE_PATH` to an installed executable, or install Puppeteer's browser with `npx puppeteer browsers install chrome`. It generates 1200×630 PNGs on the public Laravel disk. Markdown is parsed and syntax-highlighted at application startup; restart the server after changing content. There is no separate PHP-style page cache to build. `minipainting:pull` keeps local-only photographs unless `--prune` is supplied. Gallery JSON remains compatible with the PHP importer.

Set `MANAGE_PASSWORD` in `.env`, then run `go run . manage:sync` to create or rotate the manager account. Visit `/manage/login`. Run the command again with an empty password to disable access. Password rotation revokes existing sessions. Laravel's remember cookie lasts up to 400 days (the PHP app uses 90 days); both require a new login after logout or password rotation.

This is an experimental port on a beta framework. Node remains required at startup for Shiki highlighting and when generating preview cards. SSR is disabled, as in the PHP app; Laravel renders SEO head tags. Keep `APP_URL` correct for the deployed origin, persist `storage/`, and set `APP_DEBUG=false` in production. Nothing in this branch deploys either application.

## Checks

```sh
go test ./...
go vet ./...
npm run types:check
npm run build
```

The TypeScript check covers the entry point and Vite configuration; the retained JavaScript Vue components are exercised by the build and browser checks.

## About Laravel

Laravel for Go is a full-stack web framework built for ambitious applications. We believe building software should be a productive, rewarding experience from day one. Laravel gives you everything you need out of the box by handling the foundational pieces of modern web development, such as:

- [Simple, fast routing engine](https://laravel.com/go/docs/routing).
- Expressive [request validation](https://laravel.com/go/docs/validation).
- Multiple back-ends for [session](https://laravel.com/go/docs/session) and [cache](https://laravel.com/go/docs/cache) storage.
- Expressive, intuitive [database ORM](https://laravel.com/go/docs/models).
- Database agnostic [schema migrations](https://laravel.com/go/docs/migrations).
- [Robust background job processing](https://laravel.com/go/docs/queues).
- [Concurrent task management](https://laravel.com/go/docs/tasks).
- [Durable, fault-tolerant workflows](https://laravel.com/go/docs/workflows).
- [Real-time event broadcasting](https://laravel.com/go/docs/broadcasting).
- Modern full-stack frontend integration with [Inertia](https://laravel.com/go/docs/inertia).

Laravel is accessible, powerful, and provides tools required for large, robust applications.

## Learning Laravel

Laravel for Go has extensive and thorough [documentation](https://laravel.com/go/docs), making it a breeze to get started with the framework. If you're new to Laravel for Go, start with the [installation guide](https://laravel.com/go/docs/installation).

## Code of Conduct

In order to ensure that the Laravel community is welcoming to all, please review and abide by the [Code of Conduct](https://laravel.com/docs/contributions#code-of-conduct).

## Security Vulnerabilities

If you discover a security vulnerability within Laravel, please send an e-mail to Taylor Otwell via [taylor@laravel.com](mailto:taylor@laravel.com). All security vulnerabilities will be promptly addressed.

## License

Laravel for Go is open-sourced software licensed under the [MIT license](https://opensource.org/licenses/MIT).
