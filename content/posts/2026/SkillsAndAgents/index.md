---
# TODO(Josh): set the real publish date before flipping draft to false.
date: 2026-11-28
slug: skills-and-agents
draft: true
title: "Make the Skills, They're Transposable"
summary: >
  If you're doing knowledge work and you want to stay in the loop, write
  skills. The best part is that agents use those same skills. Build the
  playbook first, then decide how much autonomy to give it.
categories:
  - ai
tags:
  - ai
  - agents
  - skills
  - automation
toc: true
author: jvanderaa
# TODO(Josh): add a cover image to this folder and fill in coverAlt /
# coverCaption to match.
coverAlt: >
  TODO
coverCaption: "TODO"
params:
  showComments: true
---

I keep seeing skills and autonomous agents talked about as if you have to pick one. If you're doing knowledge work, like programming, and you want to stay in the loop, I don't think that's the choice. Use skills. And here's the best part. Agents use those same skills too. Make the skills and they transfer. The same playbook works when you're driving the session and when an agent is running on its own.

<!-- more -->

## Stay in the Loop With Skills

When I write a skill, I'm writing down how I want a job done. Not a prompt I type once and forget. A playbook I can come back to.

Programming is the clearest example I have. Say I want help reviewing a pull request, adding a test, or walking through a Nautobot Job before it touches a device. If I open a chat and start prompting, I have to remember my preferences every time. Use this repo's test command. Don't push to main. Run the Job as a dry run first. Those rules live in my head until I forget them, or until a new session starts and I have to say them again.

A skill captures that. I write a `SKILL.md` with the steps, the commands, and the guardrails. When I start the work, the assistant loads the skill, and I stay in the loop. I can read what it's following. I can stop it. I can change the skill when my process changes. The skill is the documented way I want the work done, not a hidden prompt sitting in a long chat.

That's why I reach for skills when the work is knowledge work and I want to be involved. I'm not trying to disappear from the process. I'm trying to make the process repeatable, and still mine.

This also fits how I think about [Agentic Engineers and Vibe Coders](/agentic-engineers-and-vibe-coders). A skill is one of the ways I keep a mental model of the work. I can read it. I can change it. When I ask the assistant to follow a skill I wrote, I'm still working from my playbook, not accepting a new process invented in the moment.

## The Twist: Agents Load the Same Skills

Here's the part that sold me. Those skills are not only for the sessions where I'm driving. Agents load them too.

I run a crew of Grok Bot agents, named after Star Trek characters, and they share a global skills library. I work with a Chief of Staff for personal and side-business work. Jean-luc is the CEO bot. LaForge handles home infrastructure. Chekov handles travel. Guinan is the career advisor. They each have their own job. They also read from the same skill library, so a playbook I write once can show up in more than one of those conversations.

<!-- TODO(Josh): Name one or two real skills from your library, and which
bots use them. Don't leave this as a generic claim. A short example here
(what the skill does, who loads it) will make this section concrete. -->

That is the transposable part. I don't write one set of instructions for "when I'm at the keyboard" and another set for "when an agent is running on its own." I write the skill. If I want to stay close to the work, I load it myself and watch each step. If I want more autonomy, an agent can load the same skill and follow it. The investment is the skill, not the orchestration around it.

## What Goes in a Good Skill

A skill is a folder with a `SKILL.md` file at the root. The interesting parts are small.

### Front Matter That Actually Triggers

At the top of `SKILL.md` is YAML front matter. The two fields that matter most are `name` and `description`.

The description is not a slogan. It's the trigger. Most assistants only see the name and description until they decide the skill applies. If the description is vague, like "helps with network work", it will get skipped, or it will get loaded for the wrong task. Write it like a routing rule. Say when to use it, and when not to.

A description in this shape works better: "Use when reviewing a Nautobot Job that will change device data. Do not use for ad-hoc GraphQL queries or for reading docs."

### Keep the Instructions Small and Atomic

The body of the file is Markdown instructions. Write the steps in the order you want them followed. Say what "done" looks like. Call out the guardrails: don't push to main, don't skip the dry run, ask before any write.

Keep the skill focused on one job. A skill that tries to cover onboarding, design reviews, and production changes will be too big to trust and too messy to load. If two tasks share a little context, that's fine. If they only share a tool, they probably want two skills.

I also try to keep the file short enough that I can read it in one sitting. If I need long reference material, I put that in a separate file in the same folder and tell the skill when to open it. The agent does not need the entire runbook in context on every call.

### Helper Scripts for the Parts That Should Not Improvise

Skills can include scripts. That's useful for the steps you don't want a model to invent: a formatter, a checksum, a command that collects the right data from Nautobot, a linter. The skill says when to run the script. The script does the work the same way every time.

If a step has to be exact, it probably belongs in a script, not in a paragraph of instructions the model might paraphrase.

### Test It Yourself, Then Test It With an Agent

I test a skill two ways.

First, I follow it by hand, or I sit with the assistant and watch it follow the skill while I stay in the loop. I look for missing steps, leftover assumptions, and places where I said "be careful" instead of saying what to do. If I have to explain something out loud, that sentence belongs in the skill.

Second, I let an agent load it on its own and see what happens. This is where you find the gaps you didn't know you left. The agent will take a vague line literally, or skip a check you thought was obvious. That's useful. Fix the skill, then run it again.

A skill you have only ever watched yourself is not finished. A skill you have only ever handed to an agent is not finished either. You want both.

## Build the Skills First, Then Decide the Autonomy

If you start by picking an agent framework, it's easy to bury the "how" inside that agent's prompt or memory. Then you want a second agent, or you want to do the work yourself, and you have to peel the instructions back out.

Start with the skill. Get the playbook right while you're still in the loop. Use it a few times by hand. Fix the parts that were vague. Then decide how much autonomy to give it.

For network work, that last step matters. I don't give an agent direct write access to a production network. When a change needs to land, it goes through [Nautobot Jobs](https://docs.nautobot.com/projects/core/en/stable/user-guide/platform-functionality/jobs/) that I have already exposed, with dry runs and approvals in front of the write. The skill can say "read from Nautobot, then submit the Job, then stop and wait." The Job is the guardrail. The skill is how I tell the agent to use that guardrail instead of reaching for a lower-level API.

Autonomy is a dial, not a switch. The same skill can be something I step through, or something an agent runs until it hits an approval. I can turn the dial later. I don't have to rewrite the playbook to do it.

Skills can even [ship inside MCP servers](/mcp-server-skills) now, so the playbook and the tools can travel together. I wrote that up as a separate technical post. The point of this one is the playbook itself. Write it so you can use it, and so an agent can use it later.

## Summary

If you're doing knowledge work and you want to stay in the loop, write skills. The best part is that agents use those same skills. I write them once, share them across the bots I run, and then decide how much autonomy to give on a given task. The Nautobot Job is still the write path. The skill is how I tell an agent to use it.

Make the skills. They're transposable.

Hope this helps.

-Josh
