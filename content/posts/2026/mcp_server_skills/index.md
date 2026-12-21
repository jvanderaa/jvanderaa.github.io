---
# TODO(Josh): set the real publish date before flipping draft to false.
date: 2026-11-28
slug: mcp-server-skills
draft: true
title: "How the MCP Skills Extension Works"
summary: >
  A technical look at the MCP Skills extension: how a server advertises and
  serves Agent Skills, how clients discover, fetch, and approve them, current
  SDK and client support, and a FastMCP example I ran locally.
categories:
  - automation
  - ai
tags:
  - ai
  - mcp
  - agent-skills
  - nautobot
toc: true
author: jvanderaa
# TODO(Josh): add feature.png to this folder and fill in coverAlt / coverCaption.
coverAlt: >
  TODO
coverCaption: "TODO"
params:
  showComments: true
---

<!-- TODO(Josh): add a short personal intro line here if you want one. -->

A Model Context Protocol (MCP) server can expose tools, resources, and prompts. It can also serve Agent Skills, the same `SKILL.md` folders described by the [Agent Skills specification](https://agentskills.io/specification). This post covers how that extension works on the wire, which SDKs and clients support it, a FastMCP example I ran locally, and the security rules hosts have to follow.

<!-- more -->

## What the extension is

The work is [SEP-2640: Skills Extension](https://modelcontextprotocol.io/seps/2640-skills-extension), written by the [Skills Over MCP Working Group](https://github.com/modelcontextprotocol/ext-skills). The proposal was opened on April 23, 2026. The [pull request merged on September 13, 2026](https://github.com/modelcontextprotocol/modelcontextprotocol/pull/2640). The SEP is Final.

The extension itself is still at the Beta stage of the [MCP extension lifecycle](https://modelcontextprotocol.io/seps/3392-extension-lifecycle). A Beta revision may include breaking changes. If you need a fixed copy of the spec, pin to a commit in the [ext-skills](https://github.com/modelcontextprotocol/ext-skills) repository. The current specification is written against MCP base protocol revision `2026-07-28`. The extension identifier is `io.modelcontextprotocol/skills`.

The extension does not define a new skill format. A skill is still a folder with a `SKILL.md` file at the root. That file starts with YAML front matter that has at least `name` and `description`. The folder may also hold reference files, templates, and scripts. MCP only defines how those files are advertised and read over the protocol.

## How it works

### Advertising support

A server that serves skills declares the `resources` capability and the `io.modelcontextprotocol/skills` extension in `server/discover`. This is the example from the [extension overview](https://modelcontextprotocol.io/extensions/skills/overview):

```json
{
  "capabilities": {
    "resources": {},
    "extensions": {
      "io.modelcontextprotocol/skills": {
        "directoryRead": true
      }
    }
  }
}
```

`directoryRead` is optional and defaults to false. If the server sets it to true, it must implement `resources/directory/read`. Every server that declares the extension must implement `skills/list` and `skills/get`.

### Listing and fetching

Clients call `skills/list` after they see that declaration. Each entry includes:

- `uri`, the resource URI of the skill's `SKILL.md`
- `frontmatter`, the YAML fields as written, including `name` and `description`
- `resources`, a complete file list, or the string `"dynamic"` for generated content

A complete manifest lists every file, including `SKILL.md`, with its URI, SHA-256 digest, and size. After paging through the list, a client has enough to present the skill, bind an approval to that exact set of files, and verify later reads. It does not need `skills/get` for a listed skill.

`skills/get` returns the same entry shape for a single skill, by the URI of its `SKILL.md`. A server must answer for every skill it serves, even skills left out of a partial `skills/list`. A URI can also come from a user, from another skill, or from the server's `instructions` field. That last option is part of base MCP, so it works on clients that have not implemented the extension. The [Ansible Automation Platform MCP server](https://github.com/ansible/aap-mcp-server) uses this pointer, and documented a test of it in [pull request 209](https://github.com/ansible/aap-mcp-server/pull/209).

Servers should use the `skill://` URI scheme. The usual form is `skill://<skill-path>/<file-path>`. The main file is always `skill://<skill-path>/SKILL.md`. The last segment of `<skill-path>` must match the skill's `name`. Prefix segments are optional and are for organization, such as `skill://acme/billing/refunds/SKILL.md`. A server may use another scheme. A host must not treat a URI as a skill just because of its scheme. Identity is the originating server plus the skill URI. Names are labels and are not unique across servers.

### Reading files

File bytes come back through the normal `resources/read` method. Relative links inside a skill resolve against that skill's root. `references/data-standards.md` in `skill://nautobot-device-audit/SKILL.md` becomes `skill://nautobot-device-audit/references/data-standards.md`.

A raw `resources/read` of `SKILL.md` is not a skill load. The host has to send the read through its skill-loading path, which checks the digest against the entry and applies any required approval.

### Approvals and updates

When a host stores a per-skill approval, the spec requires that approval to be bound to the entry's `resources` set, every URI and digest, as observed at approval time. If a later `skills/list` or `skills/get` shows a different set, a file added, removed, or replaced, the host must treat the old approval as revoked and ask again before loading or running the skill.

The host does not have to poll. If it is already acting on the skill and a file has changed, the next read fails verification. If it fetches a fresh entry, the rule above revokes the approval.

A skill whose `resources` value is `"dynamic"` cannot be bound this way. Hosts may refuse to load it. They must not treat a stored approval as covering whatever the server serves later.

## A FastMCP example

[FastMCP](https://gofastmcp.com/servers/skills) added skills in version 4.2.0. I used 4.2.6, the current stable release as of this writing. FastMCP 4.2.7a1 is an alpha. The official MCP Python SDK has the extension merged in [pull request 3485](https://github.com/modelcontextprotocol/python-sdk/pull/3485), but not in a release yet. The latest Python SDK release is still v2.3.0.

<!-- TODO(Josh): if you want this example pointed at a specific Nautobot MCP server, name the public project or lab server here. -->

The example is a small server with one tool and one skill. The tool fetches a device from Nautobot. The skill tells the agent how to audit that record. Here is the folder layout:

```text
nautobot-lab/
├── server.py
└── skills/
    └── nautobot-device-audit/
        ├── SKILL.md
        └── references/
            └── data-standards.md
```

`SKILL.md` holds the front matter used in discovery, and the steps the agent follows once the skill is loaded:

```markdown
---
name: nautobot-device-audit
description: Check that a device in Nautobot meets our data standards before it is used for config generation. Use when asked to audit, validate, or review a device record.
---

# Nautobot device audit

1. Use the `get_device` tool to pull the device by name.
2. Compare the record against `references/data-standards.md`.
3. Report each standard as PASS or FAIL with the field value you found.
4. Do not change any data in Nautobot. This skill is read-only.
```

The rules themselves sit in `references/data-standards.md`. The agent only reads this file once it is doing an audit.

```markdown
# Device data standards

- Name is lowercase and follows `<site>-<role>-<number>`, for example `msp01-leaf-01`.
- Status is `Active` before the device is used for config generation.
- Location, Role, and Platform are all set.
- A primary IPv4 address is assigned.
```

`SkillsDirectoryProvider` publishes every skill folder under `skills/`. The folder path becomes the skill URI. The tool is a call to the Nautobot REST API.

```python
import os

import httpx
from fastmcp import FastMCP
from fastmcp.skills.provider import SkillsDirectoryProvider

mcp = FastMCP("nautobot-lab", providers=[SkillsDirectoryProvider("skills")])


@mcp.tool
def get_device(name: str) -> dict:
    """Get a device record from Nautobot by name."""
    response = httpx.get(
        f"{os.environ['NAUTOBOT_URL']}/api/dcim/devices/",
        params={"name": name, "depth": 1},
        headers={"Authorization": f"Token {os.environ['NAUTOBOT_TOKEN']}"},
        timeout=30,
    )
    response.raise_for_status()
    return response.json()


if __name__ == "__main__":
    mcp.run()
```

The `providers=` argument is the only skills-specific line. FastMCP registers the extension and the new methods. I ran this with FastMCP 4.2.6. There was no live Nautobot behind the tool, so this is a listing test, not an end-to-end audit.

<!-- TODO(Josh): re-run this against your lab Nautobot and add a screenshot of an agent running the audit. -->

`fastmcp list` showed the tool and the skill together:

```text
$ fastmcp list server.py --skills
Tools (1)

  get_device(name: str) -> dict
    Get a device record from Nautobot by name.

Skills (1)

  skill://nautobot-device-audit/SKILL.md
    Check that a device in Nautobot meets our data standards before it is used
    for config generation. Use when asked to audit, validate, or review a device
    record.
    skill://nautobot-device-audit/SKILL.md (490 bytes)
    skill://nautobot-device-audit/references/data-standards.md (264 bytes)
```

This is the `skills/list` entry a client gets back. Each file has a digest, so the client can check that a later read matches what it was shown:

```json
{
  "uri": "skill://nautobot-device-audit/SKILL.md",
  "frontmatter": {
    "name": "nautobot-device-audit",
    "description": "Check that a device in Nautobot meets our data standards before it is used for config generation. Use when asked to audit, validate, or review a device record."
  },
  "resources": [
    {
      "uri": "skill://nautobot-device-audit/SKILL.md",
      "digest": "sha256:e6cb7bd1de7c3236c27ed5f88f60bac93fbd29d4b5f56f137dbc99fbab081e89",
      "size": 490
    },
    {
      "uri": "skill://nautobot-device-audit/references/data-standards.md",
      "digest": "sha256:3569aa246198d2dd65980ae9e311a5c3d9d20f5a1e377a6214f237e5e777f5f4",
      "size": 264
    }
  ]
}
```

When the skill files change, the digests in the next listing change with them.

## SDK and client support

I re-checked the working group's [implementations list](https://github.com/modelcontextprotocol/ext-skills/blob/main/docs/implementations.md) and the official [extension client matrix](https://modelcontextprotocol.io/extensions/client-matrix) on November 28, 2026. These lists move quickly.

### SDKs

- TypeScript SDK v2.4.0, released October 23, 2026, as `ext/skills`
- C# SDK v2.4.0, released November 7, 2026, as the experimental `ModelContextProtocol.Extensions.Skills` package
- Rust SDK (rmcp), first shipped in 3.9.0, with a directory loader since 3.10.0. The current release is 3.12.0
- Ruby SDK, first shipped in v1.9.0 on November 3, 2026. The current release is v1.12.0
- FastMCP v4.2.0 and later. I used 4.2.6
- Official Python SDK, merged on October 11, 2026, not in a release yet. The latest release is still v2.3.0
- Official Go SDK, [pull request 1238](https://github.com/modelcontextprotocol/go-sdk/pull/1238) merged November 27, 2026, on `main`, not in a release yet. The latest tag is `v1.9.0-pre.1`, which predates the merge
- Official Java SDK, still in progress, [pull request 1141](https://github.com/modelcontextprotocol/java-sdk/pull/1141) is open

### Clients

The official matrix marks Skills support for Claude on the web, Claude Code, VS Code with GitHub Copilot, MCPJam, Archestra.AI, mcpc, Glean, mcp-use, and OpenCode. It marks ChatGPT, fast-agent, and MCP Inspector as partial. Cursor is not marked.

The implementations list is more specific in a few places, and it does not always agree with the matrix:

- VS Code 1.147 and later, on by default, with per-server consent. Microsoft [announced this on November 18, 2026](https://techcommunity.microsoft.com/blog/azuredevcommunityblog/skills-over-mcp-are-now-available-in-vs-code/4574580).
- Claude Code, public beta since v2.1.331. Skills run as `/<server>:<skill>`, with per-version approval. See the [Claude Code MCP docs](https://code.claude.com/docs/en/mcp#use-skills-from-mcp-servers).
- Claude on the web, public beta for connectors, on by default for Pro, Max, and Ultra plans, per the implementations list.
- ChatGPT and Codex are listed as planned on the implementations list. That list says skill import at plugin submission was rolled back in November 2026 until support ships across both products. The official matrix still marks ChatGPT as partial.
- OpenCode is marked supported on the official matrix. The implementations list still has it as in progress, behind the `mcp_skills` flag.

On the server side, the [GitHub MCP Server](https://github.com/github/github-mcp-server) has made this an opt-in since v2.2.0. v2.3.0 is current. The Ansible Automation Platform MCP server [merged skill serving](https://github.com/ansible/aap-mcp-server/pull/209) on October 28, 2026, off by default, and [put it under administrative control](https://github.com/ansible/aap-mcp-server/pull/213) on November 3.

## Security

The spec treats MCP-served skill content as untrusted model input. Connecting to a server does not make its skills authoritative. Hosts must treat these skills as higher risk than a remote tool call.

Other host requirements from the [security considerations](https://github.com/modelcontextprotocol/ext-skills/blob/main/specification/beta/skills.mdx) include:

- Tag skill content with the server it came from. Do not present it as a local filesystem skill.
- Do not let a served skill cause host-side code execution without explicit per-skill approval.
- Ignore front matter that widens tool or filesystem permissions, including `allowed-tools`, unless the user approved that grant for that skill.
- Resolve skill names per server. A name is not unique, and one server must not silently replace a same-named skill from another origin, including local skills.
- Digests confirm that the bytes match the entry. They are not a trust signal about the server. They are unsigned and come from the same server as the content.

Read a skill before you use it. Only connect to servers you already trust.

## Trying it in VS Code

Here is how to try it in VS Code 1.147 or later with GitHub Copilot, following Microsoft's [announcement](https://techcommunity.microsoft.com/blog/azuredevcommunityblog/skills-over-mcp-are-now-available-in-vs-code/4574580).

1. Confirm VS Code is 1.147 or later. Skills over MCP is on by default. The setting is `chat.agentHost.mcpSkills.enabled`.
2. Run the server over HTTP, for example `fastmcp run server.py --transport http --port 8000`.
3. Add the server to `~/.copilot/mcp-config.json`:

```json
{
  "mcpServers": {
    "nautobot-lab": {
      "type": "http",
      "url": "http://localhost:8000/mcp",
      "tools": ["*"]
    }
  }
}
```

4. Start a new chat and type `/`. The server's skills show up as slash commands.
5. VS Code asks before it loads skills from that server. You can allow once or always.

<!-- TODO(Josh): if you try this, add a screenshot of the slash command list and the consent prompt. -->

Claude Code is another option, from v2.1.331. The skill name is `<server>:<skill>`. See the [Claude Code MCP docs](https://code.claude.com/docs/en/mcp#use-skills-from-mcp-servers).

-Josh
