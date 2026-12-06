---
date: 2026-12-04
draft: true
slug: site-updates-with-an-agent
title: "Site Updates: Prompt Terminals and Better Callouts, Built With an Agent"
summary: >
  The blog picked up a handful of updates over the last few weeks: a new way
  to show AI prompts, restyled notes and warnings, a refreshed homepage and
  Links page, and a round of fixes from a site audit. Nearly all of it was
  built by working with AI agents. Here is what changed and how it got built.
toc: true
categories:
  - ai
  - automation
tags:
  - ai
  - agents
  - claude
  - hugo
  - blog
author: jvanderaa
coverAlt: >
  Dark navy illustration of a small terminal panel showing an AI prompt with a
  Copy button, next to a lightly tinted callout box with a small WARNING label
  chip, joined by a dotted cyan line.
coverCaption: ""
params:
  showComments: true
---

If you have been on the site in the last few weeks, you may have noticed that a few things look different. There is a new way to show the prompts I give to AI agents, the notes and warnings in posts got a new look, the homepage, About page, and Links page all got refreshed, and a site audit turned up a round of fixes. I didn't hand-write most of that code. I worked through it with AI agents, reviewing each change as a pull request and merging what I liked.

I want to walk through the two pieces I spent the most time on, the `prompt-terminal` shortcode and the callout restyle, and then give a quicker tour of everything else. Along the way I'll share how the work actually went, including the parts where the agent caught things I would have missed.

<!-- more -->

## How I Work on the Site Now

The setup is simple. The site is Hugo with the Congo theme, and it deploys automatically on every push to `main`. An agent works on a branch, builds the site, takes before and after screenshots when something looks different, and opens a pull request. Many of those PRs come from a separate GitHub account I set up for my agents, so they show up for me to approve and merge rather than landing on their own.

That last part matters to me. I talked about this in [Agentic Engineers and Vibe Coders](/agentic-engineers-and-vibe-coders/): the agent can do the building, but I still want to understand what changed on my own site. The before and after screenshots in the PRs that change how a page looks make that review fast.

## Showing Prompts With the prompt-terminal Shortcode

More of my posts now include the prompt I gave to an agent. Up until now I had two options for showing one: a code block or a blockquote. A code block makes a prompt look like something you would paste into a shell, and a blockquote makes it look like something somebody said. Neither one says "this is what I typed to the AI."

So I had an agent build a shortcode for it. The look is borrowed from the terminal on [osnm.josh-v.com](https://osnm.josh-v.com), minus the window dots. You can see it in action in my [home automation agents post](/agents-in-home-automation-network/):

![A small dark terminal panel inside a blog post. The top bar shows the GrokBot logo, the label PROMPT · GROKBOT, and a Copy button. The body shows the prompt text after a green caret, and a "# tested Nov 24, 2026" line underneath.](prompt-terminal.png "The prompt-terminal shortcode in the home automation agents post.")

The bar shows the agent's logo, a label (`PROMPT` by default), the model name, and a Copy button. An optional `tested` date sits under the prompt, so you know when I last ran it. Prompts age quickly as models change, so I like having that date right there.

Here is how it gets used in a post:

```markdown
{{</* prompt-terminal model="Claude Opus 5.5" tested="2026-12-01" */>}}
Your prompt here. Line breaks are kept.
{{</* /prompt-terminal */>}}
```

And here is the same shortcode rendered live. This is the actual prompt, word for word, that started the callout restyle later in this post:

{{< prompt-terminal model="Claude Opus 5.5" tested="2026-12-04" >}}
Is there some way to sharpen the look on them? I look at it and just say that is of lower quality than the rest of the site. Especially when I look at the new AI prompt shortcodes.
{{< /prompt-terminal >}}

### How It Is Built

There isn't much to it, which is what I wanted. The pieces are:

- **The shortcode** (`layouts/shortcodes/prompt-terminal.html`) takes four optional parameters: `model`, `agent`, `tested`, and `label`.
- **A small partial** loads one stylesheet and one copy script, once per page, minified and fingerprinted. Pages without a prompt don't load either one.
- **A data file** (`data/prompt_terminal/agents.yaml`) maps an agent to its logo and color. The logo is picked from the first word of `model`, so `model="Claude Opus 5.5"` finds the `claude` entry. You can set `agent` to override that.

The logos come from [Simple Icons](https://simpleicons.org), which covers Claude, Gemini, Copilot, Cursor, Perplexity, Mistral, Meta AI, and Ollama. Simple Icons doesn't have a Grok icon, so that one uses the official logomark from xAI's brand assets. Anything not on the list, ChatGPT included, shows the model name as text with no logo.

I appreciated two details in the agent's work. The figure carries Congo's `not-prose` class, so the theme's article typography stays off it and it looks the same in light and dark mode. And the Copy button uses the browser's clipboard API, with a fallback for pages that aren't served over HTTPS, such as a local preview opened from another device on your network.

These files are vendored into the site for now. They started as a draft of a standalone Hugo module, and once that has its own repository, the site can import it like any other module.

## Restyling the Callouts

Once the prompt terminal was on the site, the callouts started to bother me. Callouts are the notes, tips, and warnings you write in Markdown like this:

```markdown
> [!WARNING] OpenClaw Warning
> If you are looking to go out and run this yourself...
```

They came from the [hugo-admonitions](https://github.com/KKKZOZ/hugo-admonitions) module, and the module's default look didn't match the rest of the site. Next to the new prompt block, they looked cheap. Here is a warning from one of my posts in dark mode, before:

![A warning callout in dark mode before the change: a flat gray-black box with a heavy orange bar on the left, an orange header reading "OpenClaw Warning", and black text on a near-white body.](callouts-dark-before.png "Before: the module's default warning callout in dark mode.")

I started by asking the agent "What handles the note shortcodes?", then followed with the prompt shown live above. The agent put specifics behind my gut feeling:

- In dark mode, the header was a flat gray-black slab sitting on the site's slate background. The body was near white with black text.
- The corners were 4px with a heavy 4px bar on the left, while the prompt block has 12px corners and a hairline edge.
- The headers were large bold text in stock colors, and the fold arrow on collapsible callouts was a literal `>` character.

### Three Looks, One Pick

Rather than going straight to code, the agent mocked up three looks in the browser, each one next to the prompt block, in both light and dark mode:

- **A, Terminal sibling:** the prompt block's dark navy panel in both modes. The most consistent, but every note would carry as much visual weight as a prompt.
- **B, Quiet aside:** the same corners, hairline edge, and monospace label as the prompt block, but sitting lightly on the page.
- **C, Rail:** just a thin colored line and a label, no box. Easy to skim right past.

I picked B, with one change:

{{< prompt-terminal model="Claude Opus 5.5" tested="2026-12-04" >}}
B quiet side looks a bit sharper. But I think also needs to have less padding above and below the title.
{{< /prompt-terminal >}}

The agent tightened the title row to about 6px above and below. Here is the same warning after:

![The same warning callout in dark mode after the change: a rounded box with a thin amber-tinted edge over a faint tint, a small uppercase WARNING label chip with a line icon, then the title "OpenClaw Warning" and body text in the site's normal colors.](callouts-dark-after.png "After: the quiet aside style in dark mode.")

And in light mode:

![The warning callout in light mode after the change: a pale amber tint with a thin amber edge, the WARNING label chip, and dark body text.](callouts-light-after.png "After: the same callout in light mode.")

Each callout type belongs to one of six color families: blue for notes, cyan for tips, green for success, amber for warnings, red for danger, and violet for examples. The body of the callout now uses the article's own styles for links, inline code, and lists, so the text inside a note reads like the rest of the post.

### The Build: Own the Markup or Override the CSS

There were two ways to build this, and the agent laid out the trade-off before writing anything:

- **Write the site's own render hook and stylesheet.** Full control of the markup, at the cost of about 100 lines the site now owns. Features in newer versions of the module, such as custom callout types, no longer arrive automatically.
- **Override the module's CSS only.** Less code, but the label chip would have to be faked with CSS that a module update could quietly break, the module's heavier solid icons would stay, and the `+` bug below would stay too.

I went with the render hook. Hugo looks for a render hook in the site's `layouts/` folder before it looks in a module, so a file with the same name as the module's hook takes over. The module stays imported, because it still supplies the translated label text (`Note`, `Warning`, and so on).

### A Bug I Didn't Know I Had

Owning the markup also fixed something I hadn't noticed. In the callout syntax, a trailing `-` means "collapsible, starts closed" and a trailing `+` means "collapsible, starts open." Version 0.12.1 of the module ignored the `+`, so every one of those callouts on the site started closed. Here is one from my post on cleaning up my Python environment, before:

![A collapsible example callout before the change, rendered closed: a pink bar reading "Example Output Uninstalling pyenv" with a ">" character on the right and the output hidden.](callouts-open-before.png "Before: a [!EXAMPLE]+ callout that should start open, rendered closed.")

And after, starting open the way I wrote it:

![The same collapsible example callout after the change, rendered open: a violet-tinted box with an EXAMPLE label chip, the title, a chevron on the right, and the brew uninstall output visible inside.](callouts-open-after.png "After: the same callout starts open, with an SVG chevron.")

One side effect: the reading time on a post only counts the title of a closed callout, so posts with `+` callouts now show a slightly longer reading time.

### An Independent Review Before Merging

Before merging, a second agent reviewed the change with a different persona, a senior front-end reviewer focused on Hugo templates, CSS, and accessibility. It built the site, tried 14 edge cases, measured color contrast in the browser, and tested the rollback.

The first round came back as "approve after fixes." In light mode, the amber and green labels measured just under the WCAG AA contrast minimum (4.33:1 and 4.30:1, where AA needs 4.5:1), and the collapse chevron was around 2.4:1 against a 3:1 minimum. It also caught that the project `CLAUDE.md` still described callouts as coming from the module. Darkening the light-mode colors fixed the contrast. On the second round every label measured between 5.2:1 and 7.1:1 in both modes, and it approved.

I would not have measured contrast ratios on my own. I would have looked at it, decided it looked fine, and shipped it.

### Rolling Back

Before any of this was built, I asked for a way back:

{{< prompt-terminal model="Claude Opus 5.5" tested="2026-12-04" >}}
Let's go with it in a worktree for a new branch to push forward. Let's also document how we get back to the old site in case everything blows up on us. But I don't think that will happen. This document can just be a simple readme in the directory. We are probably going to be due to do a blog post written to show what we have all updated and how.
{{< /prompt-terminal >}}

That last sentence is how this post got started. The rollback comes down to deleting one file, the site's render hook:

```bash
git rm layouts/_default/_markup/render-blockquote-alert.html
git rm -r tests/callouts
hugo --gc --minify
```

With the render hook gone, Hugo falls back to the module's hook and its original stylesheet. That only works because the module is still imported, which is why it stays in `config/_default/module.toml`.

The second line is there because of a follow-up question I asked once the change was up for review: "Is there a way to write a test that validates the collapsed state and the boxes rendered?" The answer was a small Go test that builds a fixture post with every callout variant and checks the HTML. It confirms that `-` callouts start closed, `+` callouts start open, and every type gets its label and icon. CI runs it on every pull request. It checks the new markup, so a rollback removes the test and its CI step along with the hook.

> [!TIP]
> If you are customizing a Hugo module's output, write down the rollback before you merge. Mine lives in `assets/callouts/README.md` next to the stylesheet, along with the reasoning, the three options, the review rounds, and the test.

## The Rest of the Updates

The two items above got most of my attention, but they weren't the only changes. Here is a quicker tour.

### Homepage and About Page

The homepage now says what the site is about: network automation, observability, and practical AI. Under the intro there are two buttons, one for *Open Source Network Management, 2nd Edition* and one to get new posts by email.

![The josh-v.com homepage: a round headshot, the name Josh VanDeraa, the tagline "Network automation, observability, and practical AI", social icons, a short intro paragraph, and two buttons for the book and email updates.](homepage.png "The refreshed homepage.")

The About page got a redesign with a bookshelf of all four books and a speaking timeline grouped by year, with badges for keynotes, panels, and talks. Along the way, the agent found that the old timeline's line and dots never rendered at all. They relied on Tailwind utility classes that aren't in Congo's precompiled CSS. The new components use plain CSS on Congo's color variables, so they follow the light and dark color schemes.

### Links Page

The Links page was one long run of headings and bare links carried over from my old MkDocs site. It is now a set of grouped cards with a jump menu, my books and recorded talks up top, and 13 sections of links below that.

![The Links page's Link library section: a row of pill-shaped jump links for each group, then the "Podcast episodes worth your time" section with cards showing the episode title, the show, a short note, and the domain.](links-library.png "The Link library's jump menu and one of its sections, cropped together.")

The links live in a data file now, so adding or removing one is a single YAML entry. Nothing was removed in the redesign: all 99 original links are still there, with 26 updated to the address they already redirected to. The agent also checked the links and flagged the dead ones in the data file for me to decide on later.

### Fixes From a Site Audit

An agent ran an audit of the site, with Lighthouse and a metadata crawl of all 108 pages in the sitemap, and the findings turned into a handful of fix PRs:

- **Broken links and old URLs.** Old links from the Jekyll days of the blog now redirect to the current posts, and a set of internal links that were returning 404 got fixed. A slug collision meant one of my NetBox posts couldn't be reached at all. It has its own URL now.
- **Share images.** 63 of 108 pages had no share image, so links to them unfurled with no picture on LinkedIn or Slack. There is now a default share card. Three posts had feature images over X's 5 MB limit, two of them at 13 MB. Those got resized.
- **Accessibility.** The footer icons had no accessible names and the Subscribe button failed contrast. After the fixes, the homepage's Lighthouse accessibility score went from 93 to 100, measured on a local build.

There is still a known gap: at the time of the audit, 51 images on 22 pages had no alt text, mostly older post covers. Writing good alt text means looking at each image, so that is on my list.

### Reading Rail

The table of contents on longer posts became a reading rail. The line fills in as you read, the header counts down the time left, and each section shows its own reading time. On a phone, a slim bar pins to the top with the section you're in and the time left, and it tucks out of the way while you scroll down.

![A post in dark mode with the reading rail on the right: a connected vertical line that is filled up to the current section "Dry run, then apply", a "2 min left" counter, and a reading time next to each section.](reading-rail.png "The reading rail on a longer post.")

## What I Took Away From It

A few things stood out after a few weeks of working on the site this way.

**Congo's precompiled Tailwind kept coming up.** The About page timeline and the subscribe form both ran into it: Tailwind classes that look right in the template but don't exist in the theme's compiled CSS, so they silently do nothing. Reading the template, everything looks fine. The problem only shows up in the rendered page, which is a good argument for having the agent look at what it built.

**Screenshots made the review fast.** The PRs that changed how something looks came with before and after screenshots, so I could review a visual change without pulling the branch.

**Ask for a second reviewer.** The contrast misses were real, and I would not have caught them by eye. The reviewer also caught that `CLAUDE.md` still described the old setup.

## Summary

The site got a new `prompt-terminal` shortcode for showing AI prompts, callouts that finally match the rest of the site, a refreshed homepage, About page, and Links page, and a round of fixes from an audit. I picked the designs and reviewed every change, and the agents did the building.

How are you using agents on your own blog or documentation site? I'm curious whether you let them change the design, or keep them to content and fixes.

> Discuss this post on LinkedIn: [LINKEDIN_POST_URL]

Hope this helps.

-Josh
