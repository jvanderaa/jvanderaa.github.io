---
date: 2026-12-04
draft: false
slug: agents-in-home-automation-network
title: "Agents Helping in My Home Automation Network"
summary: >
  Some of my wireless Kasa light switches started responding slowly in Home
  Assistant. I talked it through with GrokBot, which had connections to both
  Home Assistant and my UniFi network. It tracked the slowdown to unexpected
  DHCP address changes, recommended and applied DHCP reservations for each
  switch, and monitored the environment afterward.
toc: true
categories:
  - ai
  - automation
tags:
  - ai
  - agents
  - automation
  - homeassistant
  - unifi
  - homenet
  - machine-speed
author: jvanderaa
coverAlt: >
  Dark-mode technical illustration of an AI agent bridging wireless smart light
  switches and glowing lightbulbs on the left with a home automation hub and a
  circular wireless access point on the right, linked by a glowing padlock badge
  representing locked DHCP reservations.
coverCaption: ""
params:
  showComments: true
---

My home automation environment had been having challenges at home for some time - where some of my lights were not responding in a reasonable amount of time. Specifically, my [Kasa](https://www.kasasmart.com/) smart switches on the wireless network would take time to respond. I just hadn't made it a priority enough for me to work on and dive into. Nor did I have the proper logging set up for me to visualize and see the events myself. So one day I brought it up with GrokBot, which I have connected to both my [UniFi](https://ui.com/) environment and [Home Assistant](https://www.home-assistant.io/). I originally chalked this up to the internet and service being slow. _I was wrong._

The best part about getting access for the agents to my environments in a proper, secured fashion - I now have the ability to have the agents operate at machine speed. I have [Nautobot](https://nautobot.com) in my home environment. [Tailscale](https://tailscale.com) helps to allow only what is required for the agent to have access to (I didn't just add the agents to Tailscale and say here you go - this is more for an upcoming blog post). And the proper Role-Based Access Control (RBAC) controls for the agents to only have access to what they should. It's an interesting time to be a curious individual.

<!-- more -->

> [!QUESTION]- Never Heard of Nautobot Before?
> Well, you will want to take a look at it for yourself at [demo.nautobot.com](https://demo.nautobot.com). It is the best choice for operating at machine speed and having your agents know what your network looks like.

> [!ABSTRACT] TL;DR
> GrokBot took a simple prompt, diagnosed what was going on (an IP address change on the lights), and applied the fix by creating DHCP reservations for all 20 Kasa light switches. That itself calls for automation, as I have too many of these devices to click through by hand.

{{< video src="agents-home-network-explainer.mp4" poster="explainer-poster.jpg" caption="A short walkthrough of the systems in this post: GrokBot, scoped access with Tailscale and RBAC, Home Assistant, UniFi, and the 20 Kasa switches." >}}

## The Issue

When a light switch lags behind a tap or an automation, everyone in the house notices right away. My Kasa switches were still functioning, just not responding quickly. Because they run over Wi-Fi and [integrate into Home Assistant](https://www.home-assistant.io/integrations/tplink/), the slowdown could have been wireless interference, something inside Home Assistant, or a network issue underneath. Never would I have thought it to have been the Kasa device getting new IP addresses. But it was.

## The GrokBot Prompt

{{< prompt-terminal model="GrokBot" tested="2026-11-24" >}}
There are a lot of lights not showing up in HA via Kasa. Such as the Master Light. Can you dig into it
{{< /prompt-terminal >}}

What I am really liking about AI agents these days is how productive that they are without having a huge prompt. This short of a prompt and just some later follow up and the agent was off and being helpful. I'm seeing this out of several of the agent systems including Claude's Duet and [Dots from ChatGPT](/chatgpt-dots-just-do-things).

## Troubleshooting Across Home Assistant and UniFi

Having an agent be connected to both systems is what made this incredibly helpful - and to the point that I write about it. I explained what was happening with the wireless Kasa switches, and GrokBot went to work researching what was going on inside Home Assistant while also checking the UniFi network side.

Looking across both systems showed what was actually happening. The switches were getting new DHCP addresses. On a home network, devices like smart switches usually renew the same lease over and over, so an IP change is something that rarely happens until it suddenly does. Once those addresses shifted, Home Assistant was left trying to talk to stale IPs, which led to the slow responses and missing lights.

![Diagram showing GrokBot correlating Home Assistant and UniFi Wi-Fi: Home Assistant polls a stale IP address for the Kasa Master Light switch while UniFi shows the switch online on Wi-Fi with a new DHCP lease, resolved by applying DHCP reservations.](cross-system-correlation.png)

> [!NOTE]- How DHCP renewals work
> Under Dynamic Host Configuration Protocol (DHCP), defined in [RFC 2131](https://datatracker.ietf.org/doc/html/rfc2131), a device does not own its IP address permanently. It gets a temporary lease (commonly 24 hours on a home network). Halfway through the lease (the T1 renewal timer, at 50%), the device sends a unicast `DHCPREQUEST` to the DHCP server asking to keep the same IP. Normally the server replies with a `DHCPACK`, resets the timer, and the address never changes.
>
> If that renewal does not go through, the device waits until 87.5% of the lease has passed (the T2 rebinding timer) and broadcasts a `DHCPREQUEST` to any DHCP server on the network. If the lease still expires or the device reconnects after a drop or reboot and cannot reclaim its old address, it falls back to a fresh `DHCPDISCOVER`. Without a DHCP reservation tying the device's Media Access Control (MAC) address to a specific IP, the server is free to hand it a different address from the pool.
>
> ![Timeline of a 24-hour DHCP lease. The lease is granted at 0 hours. At 12 hours (T1, 50%) the device sends a unicast DHCPREQUEST, and in the normal case the server's DHCPACK keeps the same IP and restarts the timer. At 21 hours (T2, 87.5%) a device that got no reply broadcasts a DHCPREQUEST to any server. If the lease expires, or the device drops off Wi-Fi or reboots, it starts over with DHCPDISCOVER. With a DHCP reservation it gets the same address back; without one it may get a different address from the pool, while Home Assistant still has the old one.](dhcp-lease-timeline.png "The RFC 2131 renewal timers on a 24-hour lease. Only a device that falls back to DHCPDISCOVER risks a new address.")

## The Fix and Monitoring

Once GrokBot figured out that the IP addresses were changing, it recommended adding DHCP reservations so the switches would keep the same IP. I had 20 Kasa devices that needed reservations, which is not something I wanted to go click through by hand in UniFi. GrokBot went ahead and set up all 20 reservations for me in UniFi, then kept an eye on the environment afterward to make sure the switches held their addresses and the lights started responding normally again.

## Summary

Most of the time, home network issues sit on the back burner because digging through multiple tools to line everything up takes time I do not want to spend. Having GrokBot connected to both Home Assistant and UniFi made it easy to finally deal with this one. It found an IP change I would not have suspected, set up DHCP reservations for all 20 Kasa devices, and followed up to verify things stayed working.

-Josh
