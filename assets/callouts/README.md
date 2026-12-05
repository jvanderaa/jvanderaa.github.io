# Callouts

The notes, warnings and examples in posts (`> [!NOTE]`, `> [!WARNING]-`, `> [!EXAMPLE]+` and so on) are drawn by the site's own render hook and stylesheet. Before this change they used the default look from the [hugo-admonitions](https://github.com/KKKZOZ/hugo-admonitions) module.

## Why

The module's default styling ignored the site's palette and looked cheap next to the `prompt-terminal` shortcode:

- In dark mode, the body was a flat `#1d1e20` gray-black slab on the slate `#1e293b` page. In light mode it was pure white with black text.
- It had 4px corners and a heavy 4px left bar, while the prompt block has 12px corners and a hairline edge.
- Headers were large bold sans in stock colors, and the fold arrow was a literal `>` character.
- `[!TYPE]+` is supposed to start open, but v0.12.1 of the module ignored the `+`, so those callouts started closed.

## What it looks like now

The "quiet aside" style, with a tight title row:

- 0.75rem corners and a 1px edge tinted in the type's color, over a very faint tint of the same color. Both adapt to light and dark mode.
- A small uppercase monospace label chip with a line icon (`NOTE`, `WARNING`, ...), then the title in the body font.
- An SVG chevron on collapsible callouts that turns when opened.
- The body inherits the article's own prose styles (links, inline code, lists), so callout text looks like the rest of the post.

Each type belongs to one color family, set in `callouts.css`:

| Family | Types |
|---|---|
| Blue (default) | note, info, abstract, memo, notify |
| Cyan | tip, question |
| Green | success, conclusion, experiment |
| Amber | warning, idea |
| Red | caution, danger, error |
| Violet | example, important, task, code, quote, goal |

An unknown type renders as a note.

## Writing them

```markdown
> [!NOTE] Optional title
> Static callout.

> [!WARNING]- Optional title
> Collapsible, starts closed.

> [!EXAMPLE]+ Optional title
> Collapsible, starts open.

> [!TIP] ""
> No header row at all, just the tinted box.
```

Without a title, the header shows only the label chip.

## Files

| File | Role |
|---|---|
| `layouts/_default/_markup/render-blockquote-alert.html` | The render hook. Same file name as the module's, so the site's copy wins. |
| `layouts/_partials/callouts/icon.html` | The line icons. Each type maps to one (15 icons for 21 types), and the map sits at the top of the render hook. |
| `layouts/_partials/callouts/assets.html` | Adds the stylesheet once per page. |
| `assets/callouts/callouts.css` | All of the styling. |
| `tests/callouts/callouts_test.go` | Builds a fixture post and checks the callout HTML (see Testing). |
| `docs/images/callouts-*.png` | Before/after screenshots from the pull request that added this. |

The hugo-admonitions module is still imported in `config/_default/module.toml`. It still supplies the translated label text (`Note`, `Warning`, ...), and keeping it is what makes the rollback below a single delete.

Collapsible callouts are still `<details>`/`<summary>`. `assets/js/reading-agenda.js` relies on that: it counts only the summary of a closed callout toward a post's reading time. Because `+` callouts now start open, posts that use them show a slightly longer reading time than before.

## Testing

`tests/callouts/callouts_test.go` builds a temporary copy of the site with one fixture post containing every callout variant, then checks the generated HTML:

- `-` callouts are `<details>` with no `open` attribute, `+` callouts are `<details open>`, and both have a `<summary>` header and a chevron.
- Static callouts are `<div role="note">` with no chevron. Untitled ones show only the label chip, headless (`""`) ones have no header row, and an unknown type renders as a note.
- Each of the 21 types gets its own `callout--{type}` class, its translated label and an icon.
- The callout stylesheet is linked once per page, the module's stylesheet isn't linked, and plain blockquotes stay `<blockquote>`.

```bash
go test ./tests/callouts/        # needs hugo on PATH; skipped without it
```

It checks markup only, not how callouts look: a broken color or spacing rule won't fail it.

CI doesn't run it yet. Changing a workflow file needs a token with GitHub's `workflow` scope, so this step has to be added by hand to `.github/workflows/test-build.yml`, after "Build with Hugo":

```yaml
      - name: Test callout rendering
        run: go test ./tests/callouts/
```

Two deliberate breakages were run to check that it fails when it should:
- Making every collapsible start open failed both `-` cases, showing the bad tag.
- Deleting the render hook (the rollback) failed every callout case.

After a rollback, delete or update this test, because it checks the new markup and will fail.

## How it was decided

Three looks were mocked up against the prompt block, each in light and dark mode:

- **A, Terminal sibling:** the prompt block's dark navy panel and bar, in both modes. Most consistent, but notes would carry as much weight as prompts.
- **B, Quiet aside:** shares the prompt block's corners, hairline and mono label, but sits lightly on the page. **Picked**, with the title row tightened to about 6px above and below.
- **C, Rail:** just a thin colored rule and a label, no box. Easy to skim past.

Two ways to build it were considered:

- **Own render hook and CSS (chosen):** full control of the markup. It's the only way to fix the `+` bug and to use line icons and a real label chip. The cost is about 100 lines the site now owns, and module features (such as v0.13's custom types) no longer arrive automatically.
- **CSS override only:** restyle the module's markup. Less code, but the `+` bug stays, the icons stay the module's heavier solid ones, and the label would have to be faked with `::before` text that a module update could quietly break.

## Review

Before merging, an independent reviewer (a senior front-end reviewer persona: Hugo templates, CSS, accessibility) built the site, tested 14 edge cases, measured contrast in the browser and tried the rollback.

- **Round 1, approve after fixes.** In light mode, the amber and green labels measured just under WCAG AA (4.33 and 4.30 against 4.5), and the collapse chevron was about 2.4:1 against the 3:1 minimum. Both were fixed by darkening the light-mode colors. The project `CLAUDE.md` still said callouts came from the module; that was updated. Nits were also fixed: code-block spacing and borders, label escaping, nested font size, list spacing, `role="note"`, and README details.
- **Round 2, approved.** Every label is now 5.2–7.1:1 and the chevron 4.5–5.1:1 in both modes. Deleting the render hook alone restores the old look and builds clean.

## Rolling back

If the new callouts break something, there are two ways back to the old look.

**Quick: delete one file.** Remove the site's render hook and Hugo falls back to the module's hook, which loads the module's own stylesheet again:

```bash
git rm layouts/_default/_markup/render-blockquote-alert.html
git rm -r tests/callouts          # the test checks the new markup, so it fails after a rollback
hugo --gc --minify                # check the build, then commit and push
```

If the "Test callout rendering" step was added to `.github/workflows/test-build.yml`, remove it too.

The other callout files do nothing once the hook is gone. Delete them too if the rollback is permanent:

```bash
git rm -r layouts/_partials/callouts assets/callouts docs/images/callouts-*.png
```

Also put back the "Admonitions come from the `hugo-admonitions` module" line in the project `CLAUDE.md`.

**Full: revert the change.** Find the commit or merge that added the callouts and revert it:

```bash
git log --oneline -- assets/callouts
git revert <commit>            # for a merge commit: git revert -m 1 <merge-commit>
```

Either way, the old behavior comes back with it: `+` callouts start closed again, because that's how v0.12.1 of the module renders them.

> [!WARNING]
> Don't remove the hugo-admonitions import from `config/_default/module.toml` while rolling back. The old look comes from that module.
