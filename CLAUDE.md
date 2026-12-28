# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## What this is

Josh VanDeraa's personal blog (https://josh-v.com), built with Hugo and the Congo v2 theme, deployed on push to `main`. Two builds run: Cloudflare Pages, which serves josh-v.com (the response headers are Cloudflare's and `static/_redirects` is honoured, which GitHub Pages ignores), and the GitHub Pages workflow in `.github/workflows/deploy.yml`, which publishes the same site at jvanderaa.github.io (that host redirects to josh-v.com). CI builds PRs with `.github/workflows/test-build.yml` (Hugo extended 0.170.1 + Dart Sass, `hugo --gc --minify`, `python3 .github/scripts/check-internal-links.py public`, then `go test ./tests/callouts/`).

## Commands

```bash
hugo server                                        # local dev server at http://localhost:1313
hugo --gc --minify                                 # production build (what CI runs)
hugo new content content/posts/YYYY/YourTitle/index.md   # scaffold a new post
go run ./cmd/check-more-tag content/posts          # verify posts have a <!-- more --> summary break
python3 .github/scripts/check-internal-links.py public  # after hugo --gc --minify: every internal link must resolve
python3 .github/scripts/check-em-dashes.py             # fail if the branch adds an em-dash to content (compares with origin/main)
go test ./tests/callouts/                          # build a fixture post and check the callout HTML (needs hugo)
```

The theme is loaded two ways: Hugo modules (`config/_default/module.toml` + `go.mod`, the active mechanism — `theme` is commented out in config.toml) and git submodules in `themes/` (`git submodule update --init --recursive` after a fresh clone). Go is required for Hugo modules to resolve.

## Content structure

- See `WRITING_STYLE.md` for Josh's blog voice, tone, and post-structure guidelines.
- Posts are page bundles: `content/posts/<YYYY>/<PostTitle>/index.md` with a `feature.jpg`/`feature.png` cover image alongside.
- Permalinks strip the date: posts publish at `/:slug` (set `slug:` in front matter or the bundle directory name is used).
- Front matter is YAML: `date`, `title`, `summary`, `categories`, `tags`, `author: jvanderaa`, `coverAlt`, `coverCaption` (HTML attribution for Unsplash images), `params.showComments`.
- Posts longer than two paragraphs need a `<!-- more -->` tag to mark the summary break — enforced by `cmd/check-more-tag`.
- Drafts live in `content/draft/`.

## Customizations over the theme

- `layouts/shortcodes/` — `subscribe`, `tabs`/`tab`, `timeline`, `prompt-terminal` (an AI prompt as a small terminal with the agent's logo and a Copy button; its CSS/JS live in `assets/prompt-terminal/`, the agent list in `data/prompt_terminal/agents.yaml`).
- `layouts/_default/_markup/` — render hooks for code blocks, images, and callouts (`render-blockquote-alert.html`).
- Partials go in `layouts/_partials/` (Hugo 0.146+ layout; Congo v2.14 looks there, and there is no `layouts/partials/`).
- `layouts/_partials/home/profile.html` — the homepage, with a "Start here" row of topic cards between the intro and recent posts. Cards come from `data/start_here.yml`; a card with a `tag` shows that tag's live post count.
- `layouts/_partials/comments.html` — giscus comments (GitHub Discussions).
- Newsletter subscribe forms POST to a Cloudflare Workers endpoint configured in `[newsletter]` in `config/_default/params.toml`.
- Callouts (`> [!NOTE]`, `> [!WARNING]-`, `> [!EXAMPLE]+`) are drawn by the site's own render hook and `assets/callouts/callouts.css`, not by the `hugo-admonitions` module's styling. The module stays imported only for its translated labels and as the rollback path. See `assets/callouts/README.md`.

## Rules and what enforces them

| Rule | Enforced by |
| --- | --- |
| Internal links (`/slug/` or `https://josh-v.com/...`) must resolve to a built page or a `static/_redirects` rule | `.github/scripts/check-internal-links.py` (not wired into `test-build.yml` yet) |
| No em-dashes (U+2014) in new post or page prose (the `— Josh` sign-off is fine) | `.github/scripts/check-em-dashes.py` (not wired into `test-build.yml` yet) |
