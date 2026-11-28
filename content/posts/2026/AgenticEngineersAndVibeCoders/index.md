---
date: 2026-11-28
draft: false
slug: agentic-engineers-and-vibe-coders
title: "Agentic Engineers and Vibe Coders"
summary: >
  Everyone is going to build with AI agents. The difference I keep noticing is
  what happens after the agent finishes: some people ship and move on, and some
  people ask the agent what it built and why. Here is how I think about the two.
categories:
  - ai
tags:
  - ai
  - agents
  - automation
  - leadership
author: jvanderaa
coverAlt: >
  The same agent-written code diff shown twice. For the Vibe Coder the diff
  lines are blank bars, marked shipped and on to the next task. For the
  Agentic Engineer the diff is readable, marked shipped, with an amber note
  explaining what the change does.
params:
  showComments: true
---

The closing keynote at AutoCon was more eventful than most closing keynotes at a technical conference. As the Q&A dove deeper into AI, the room had opinions, and two sides stood out. I agree with one more than the other, but heard back to back, they sent a bit of a mixed message.

The first opinion was to slow down, nearly to a stop, on using AI until we understand it and know the systems it touches. That is where the warning to stay away from AI slop came in: output that looks finished, but that nobody has really checked. The second opinion was the opposite: keep moving forward and put AI to work. If you walked out of that room, it would be fair to wonder which one you were supposed to follow. Stop and learn, or go and build?

My answer is both, in that order: go and build, but make sure you learn along the way. I sit much closer to the second camp and use AI as much as I possibly can. The agent can read just about anything it needs from the network. What it doesn't get is direct write access. When a change needs to reach the production network, the agent goes through [Nautobot Jobs](https://docs.nautobot.com/projects/core/en/stable/user-guide/platform-functionality/jobs/) that I have exposed to it. More on that below.

Learning doesn't have to mean stopping. The same agent that writes the code can explain it, if you ask. Over the past year I've noticed that whether people ask is what splits them into two groups, and it has nothing to do with which model they use or how fast they ship.

Both groups ship. The difference is what happens after the agent says it is done. Some people take the output and move on to the next thing. Others stop and ask the agent what it built, what it changed, and why -- these are the curious ones (and yes, I typed that double dash myself, that is not AI). I've started calling the first group Vibe Coders and the second group Agentic Engineers.

<!-- more -->

## Everyone Is Going to Be Agentic

Let's get this out of the way first. Using AI to build things is no longer what sets anyone apart. Soon, saying "I use AI agents to write code" will be about as notable as saying "I use an IDE." I think that is a good thing for network engineers. They can now describe the outcome they want and get much closer to the business result they were after, without first having to become full-time developers.

I have been building a lot with AI agents this year, and along the way I've been building trust in the models and harnesses I use. My blog (editing, image generation, and some collaboration) and my home lab run through some kind of agent workflow most days. In my day job, AI has become the assistant I could never have justified hiring, and now it is simply part of my day to day.

One theme came up again and again at AutoCon: know what you want to own and maintain long term, and what you want others to help with. That goes well beyond getting something to run today. Owning what an agent produced means owning how it runs, how it gets maintained, and the lifecycle of every dependency it pulled in, for as long as it is in service.

So the interesting question is not who uses agents. It's how people relate to what the agent produced.

![Split scene: on the left an engineer studies an agent's explanation of a diagram; on the right someone sends work off with a ship button.](agentic-engineer-vibe-coder-split.jpg)

## The Vibe Coder

The term vibe coding comes from Andrej Karpathy, who put a name to it on X back in February 2025:

{{< x user="karpathy" id="1886192184808149383" >}}

For a weekend project or a throwaway script, that is a perfectly reasonable way to work. I do it myself pretty regularly.

The Vibe Coder takes that approach to everything. They prompt, they get output, they ship it, and they're on to the next thing. Ask them why the agent structured something a certain way and the answer is some version of "that's what it gave me."

I don't think this comes from laziness most of the time. Plenty of Vibe Coders are under deadline pressure or get rewarded for velocity, and the agent's output usually works. The problems show up later.

When it comes to networking, we already know where this leads. Would you let someone push a configuration to production that they couldn't explain line by line? Most of us would say no without even thinking about it. I'm not sure why agent-written code should get a pass that a hand-written router config never would.

The real test is during the high severity outage. When the thing the agent built breaks, can the person who shipped it fix it? Or are they re-prompting blind, hoping the agent figures out what it did the first time?

## The Agentic Engineer

The Agentic Engineer uses agents just as much as the Vibe Coder, and sometimes more. They still ship fast. Before they move on, though, they ask the agent to walk them through what it built. What files changed? Why did it pick this library? What happens if this input is empty? They read the diff, even if it's only the shape of it.

The trait behind this is curiosity rather than distrust. Agentic Engineers want to know how the thing works. Over time that curiosity builds a mental model of the system, and that mental model makes them faster than the Vibe Coder, because they know where to look when something goes sideways.

Karpathy has since landed on a similar name. In February 2026, a year after his original vibe coding post, he said on X that [agentic engineering](https://x.com/karpathy/status/2019137879310836075) was his favorite term for professional work with agents, as opposed to vibe coding. I believe this is where we are going. I like that the word engineering stays in it. Engineering implies that someone owns the outcome.

### The Agentic Leader

The same idea carries into leadership. An Agentic Leader uses AI just as much as an Agentic Engineer does. They still write code with an agent, and they also bring AI into the tools they lead with, like project tracking, reporting, and email, so they can make decisions with more context than before. The curiosity doesn't change with the title. When the agent summarizes a project or recommends a direction, the Agentic Leader asks how it got there and what it might have left out before acting on it. That matters even more here, because a decision built on a summary nobody checked affects a whole team.

### The Networking Connection

There are some things that just exist, such as one part of my configuration that I saw on every Cisco config. I just extended it to every system. This was Nagle's algorithm. I just thought it was part of our standard configuration. Did I understand at the beginning of my career what Nagle's algorithm was? No, I just knew it was on every configuration that I came across. Eventually I did research what it was, and said, yes, that is a good thing to have in the config. That was the Vibe Coder habit in my own past. It worked, but I didn't really own it until I went and learned why it was there.

> [!NOTE]- What is Nagle's algorithm?
> Nagle's algorithm comes from John Nagle's [RFC 896](https://www.rfc-editor.org/rfc/rfc896) in 1984. It solves what he called the "small-packet problem." Without it, every keystroke in a Telnet session goes out as its own packet: 1 byte of data wrapped in 40 bytes of TCP/IP headers. With Nagle's algorithm on, TCP holds onto small chunks of data while it is still waiting for an acknowledgment of earlier data, then sends them together in one segment once the ACK arrives or a full segment's worth has built up.
>
> On Cisco IOS it is turned on with the global `service nagle` command, which applies it to TCP connections the router itself terminates, like Telnet sessions to the VTY lines. The trade-off is a little added latency, and it can interact poorly with delayed ACKs. That is why latency-sensitive applications often turn it off with the `TCP_NODELAY` socket option.

## Let the Agent Read, Make It Ask to Write

This is how "go and build, but learn" works for me on the network. The agent gets read access, and plenty of it. It can pull data from Nautobot, run show commands, and dig through Git history. Reading is how the agent learns the environment, and when I ask it to explain what it found, it is how I keep learning too. Reads rarely take down a network.

> [!NOTE] Level Up: Use a Source of Truth for Reads
> What will level up your AI usage the most is a source of truth (SoT) that your network configurations are generated from. With [Nautobot](https://nautobot.com) as that SoT, the agent can quickly understand what the configuration should look like, and with read access to run show commands, it can compare that against the actual state of the network. I go deeper on this in [Fueling Network AI: The Critical Role of Source of Truth Data](/critical-role-of-sot).

Write access is a different conversation. I don't give an agent direct write access to network devices. When something needs to change in production, the agent runs a Nautobot Job that I have exposed to it, and the Job makes the change.

![An agent reads from a source of truth panel, while its write path stops at a locked Job and approval gate before reaching the network.](agent-sot-job-approval-gate.jpg)

That puts the agent's speed behind guardrails Nautobot already has:

- **A defined change.** A Job only accepts the inputs it was built for, so the agent can't improvise a command nobody has reviewed.
- **A dry run first.** Jobs can be written with a [dry-run option](https://docs.nautobot.com/projects/core/en/stable/development/jobs/job-structure/), so the agent can show what it would change before anything touches a device.
- **Permissions.** Running a Job requires the `extras.run_job` permission in Nautobot, and you can scope it so the agent's account only runs the Jobs you've picked.
- **Approvals.** A Job can be marked as requiring approval, and Nautobot's [approval workflows](https://docs.nautobot.com/projects/core/en/stable/user-guide/platform-functionality/approval-workflow/) can route it through one or more approvers before it runs.
- **A record.** Every run produces a Job result with its inputs and logs, so there is a trail when someone asks what changed.

![Nautobot run form for the Cleanup Custom Fields job, showing Job Data fields and an unchecked Dryrun checkbox with the help text about executing all changes inside a rolled-back transaction.](nautobot-job-form.png "Cleanup Custom Fields run form from the public Nautobot demo at [demo.nautobot.com](https://demo.nautobot.com).")

![Nautobot Job Result for Provision Custom Field, status Completed, showing the run summary and four log lines for initialization, provision_field, a write warning, and a successful post_run completion.](nautobot-job-result.png "A completed Job Result on the same public demo, with the run's summary and logs.")

The Job itself is code I understand and own. The agent decides what needs to happen, and a piece of code I already trust does the work. That addresses what the "slow down" side of the room was worried about, without having to stop.

## The Line Gets Blurry With Experience

Here is where this gets more interesting than a simple two-box chart.

There is someone in the network automation community I've watched build with these tools since the early days. From the outside, their workflow might look a lot like a Vibe Coder's. They move fast, they ship a lot, and they don't seem to labor over every line the agent writes. Talk with them for five minutes, though, and it's clear they understand what the AI is doing. They have spent enough hours with these tools to know what normal looks like, so they can spot when the output is off without reviewing every character.

That person is an Agentic Engineer. Their trust in the agent was earned through experience instead of assumed.

This means you can't tell the two groups apart by speed. You tell them apart by what happens when something goes wrong. The experienced Agentic Engineer can explain the system and fix it, while the Vibe Coder starts over with a new prompt.

It also means these are habits more than permanent labels. I'm happy to be a Vibe Coder on a throwaway script. I try hard to be an Agentic Engineer on anything other people depend on.

## But Isn't This Just Abstraction?

The strongest pushback I've heard goes like this: nobody reads the compiler output or the Linux kernel source either. We've always shipped things we don't fully understand, and agents are just the next layer of abstraction.

I partly agree. You don't need to understand every line the agent writes, the same way I don't need to understand every line of the Python interpreter. There are a couple of differences that matter to me, though. A compiler is deterministic and has been tested by millions of users over decades. The code your agent produced was generated once, for you, and nobody else has ever run it. An abstraction you chose, with a contract you understand, is also a different thing from output you never looked at.

The bar I'm suggesting is understanding the system, at a minimum, well enough to own it when it breaks.

## Moving From Vibe Coder to Agentic Engineer

If you recognize yourself as more of a Vibe Coder on work that matters, the good news is that the agent can teach you. Here is what I've found helps:

- **Ask the agent to explain before you accept.** "Walk me through what you changed and why" is one of the most useful prompts I use.
- **Read the diff.** Even skimming the shape of the change tells you a lot about what got touched.
- **Have the agent write tests, then read the tests.** They describe what the agent thinks it built, which is often the fastest way to find a misunderstanding.
- **Break it on purpose in a lab.** Take down an interface, feed it bad data, and see if you can explain the failure.
- **Track where your trust is earned and where it's assumed.** That list should shift over time as you build experience.

None of these slow you down much, and they pay back the first time something breaks in the middle of the night.

## Summary

Everyone is going to build with AI agents. What separates people is what they do after the agent finishes. I believe strongly in the mantra of __be curious, be observant__. I am trying to instill this with my children. It will be a part of what I believe makes one successful in having AI Agentic partner(s). Vibe Coders ship and move on. Agentic Engineers ship too, but they ask what was built and understand the changes they're responsible for. Experience can make an Agentic Engineer look fast and loose from the outside, and that's fine, because the understanding is still there underneath. If you're shipping agent-built work that other people depend on, take a few extra minutes to ask the agent what it did.

Hope this helps.

-Josh
