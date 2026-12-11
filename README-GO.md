# Laravel Go experiment

The blog runs on the official [Laravel Go](https://laravel.com/go/docs/installation) framework, pinned to `go.laravel.com v0.3.0`, with the existing Vue/Inertia frontend. PHP remains available alongside it. Nothing here changes the production deployment.

Laravel Go is beta and may introduce breaking changes before 1.0. Treat this branch as a migration experiment, not a production cutover.

## Run in an Amp orb

`.agents/setup` installs checksum-verified Go 1.27.5, PHP and frontend dependencies, builds both versions, and generates Open Graph images. `.amp/services.yaml` adds a supervised `go` service alongside PHP and Vite.

```sh
amp orb services ensure
```

Open the printed **Laravel Go blog** portal. Go serves built frontend assets, ignoring PHP's Vite hot file. After editing Go or content, run `amp orb service restart go`. After editing Vue or CSS, run `pnpm run build:go` first.

## Build without PHP

Requires Go 1.27+, Node.js, pnpm, and Chrome for image generation. Run commands from the repository root. Keep `-mod=readonly` on Go build/run/test commands because this repository's PHP `vendor/` directory would otherwise activate Go vendoring.

```sh
pnpm install --frozen-lockfile
go mod download
pnpm run build:go
```

The binary is `storage/go/blog`. It reads `.env`; copy `.env.example` if that file is absent. Retain an existing `APP_KEY`. On a new installation only, generate one with `storage/go/blog key:generate`.

Set `APP_URL` to the URL visitors use and `SERVER_PORT` to the listening port. The default port is set by Laravel Go. Set `MANAGE_PASSWORD` privately in `.env` to enable management; `MINIPAINTING_PASSWORD` remains a fallback. An unset password denies all logins. The orb supervisor supplies the public URL and port automatically.

For Open Graph images, set `PUPPETEER_EXECUTABLE_PATH` to an installed Chrome executable, or install Puppeteer's browser with `pnpm exec puppeteer browsers install chrome`. The orb setup reuses its preinstalled Chrome.

```sh
storage/go/blog graphein:build-posts
storage/go/blog
```

Deployments would need the binary, `content/`, `public/`, `resources/`, `graphein/resources/phiki-themes/`, Node dependencies and writable persistent Go storage. This is not a standalone-binary deployment yet. No database is needed by the Go blog.

## Existing features remain available

| Feature | Go implementation |
| --- | --- |
| Posts and links | Reads existing Markdown/front matter and `links.json`; preserves post URLs, IDs, canonical redirects and feed entry IDs |
| Browsing | All/posts/links filters, topic pages, pagination and Inertia infinite scrolling |
| Content | GFM Markdown, trusted authored HTML, tables, task lists and syntax-highlighted code with the existing light/dark themes |
| Pages | Home biography, about/resume, work, uses and miniature gallery using the existing Vue components |
| Sharing | Atom feed, server-rendered SEO and article JSON-LD, Open Graph preview HTML and generated PNGs |
| Management | Password login, intended redirects, 90-day encrypted remember cookie, logout, password-rotation revocation, CSRF protection and login throttling |
| Gallery | JPEG/PNG/WebP uploads, dimensions, captions, dates, date ordering, manual reorder, deletion, load-more, lightbox and public JSON |
| Authoring | `graphein:post`, `graphein:link`, `graphein:build-posts`, and `minipainting:pull` commands |

New-entry commands accept `--title`, `--excerpt`, `--date=YYYY-MM-DD` and comma-separated `--topics`. Links additionally accept `--url`. Title and link URL prompt if omitted. Run `storage/go/blog help COMMAND` for flags.

## PHP and Go keep separate storage

Go writes to `storage/go/` by default. `GO_STORAGE_PATH` overrides it. The gallery manifest is `minipainting.json`, images live under `public/minipainting/`, and generated cards live under `public/opengraph/`, all within that root. Gallery changes use a file lock and atomic manifest replacement. Back up the whole storage directory together.

To copy the public production gallery into local Go storage:

```sh
storage/go/blog minipainting:pull --from=https://danmatthews.me
```

This reads the source site and writes only local Go storage. It retains local-only photos; `--prune` explicitly removes them. It does not upload changes back to PHP or production. Alternatively, with the server stopped, copy PHP's `storage/app/minipainting.json` and `storage/app/public/minipainting/` into the corresponding Go paths.

Go uses its own cookie names and ignores PHP database/cache/session drivers. `GO_SESSION_DRIVER` defaults to `cookie`, `GO_CACHE_STORE` to `memory`, and `GO_LOG_CHANNEL` to `stderr`. Set `GO_TRUSTED_PROXIES` only to trusted proxy addresses; the orb uses `127.0.0.1`. An HTTPS `APP_URL` forces secure cookies. Memory-backed login throttling resets on restart and is per process; a multi-instance deployment needs a shared cache.

## Differences to review before a cutover

- Content is parsed and syntax-highlighted at startup, then held in memory. Restart after content changes; regenerate Open Graph images when posts change. There is no Go content watcher yet.
- `content/site.json` is a snapshot of PHP's `config/site.php` for navigation, work and resume data. Edit both while maintaining both backends; the Markdown content remains shared.
- The Go server exposes the site's page routes and gallery JSON. It does not recreate Graphein's generated public cache-file API, its plugin API, or the package's initialization command.
- Markdown uses Goldmark and highlighting uses Shiki rather than CommonMark/Phiki. The current content renders with the existing CSS, but parser edge cases and reading-time estimates can differ.
- Open Graph cards retain the layout and local assets, with a locally bundled font rather than the PHP view's remote font loading. They are not pixel-identical.
- The template bridges Laravel Go's Inertia 3 bootstrap payload to this site's Inertia 2 client. Filters, infinite scroll, forms and gallery merging have been exercised; recheck this bridge when upgrading either dependency.
- PHP and Go sessions are separate. A cutover requires signing in again. The gallery and generated images need persistent storage, and the file-lock implementation targets Unix systems.

## Checks

```sh
go test -mod=readonly -race ./...
go vet -mod=readonly ./...
php artisan test
```

Go feature tests use disposable content and storage. They cover page/filter/feed contracts, Markdown, local-only content, redirects, metadata, authentication and throttling, gallery mutations and pagination, concurrent uploads, and import safety. The existing PHP tests remain unchanged.
