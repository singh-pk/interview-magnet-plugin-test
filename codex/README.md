# Interview Magnet

> **This is the test channel, for development only.** It installs test builds, which work only with test license keys, not with keys you buy. To use Interview Magnet, install it from https://interviewmagnet.app/install.

Interview Magnet finds jobs that fit you, applies, and reaches out to the people hiring, from your own computer and browser. It works inside Claude Code (in the terminal or the Code tab in Claude Desktop) and Codex. You set it up once in about an hour: it turns your resume and other work into confirmed facts, learns which roles and pay you want, and then searches, scores roles, applies and writes to people within limits you set, asking you first whenever you choose approval mode.

Website: https://interviewmagnet.app/

## Install

Interview Magnet needs a license key and its engine, a program that runs on your computer. This plugin connects your AI app to that engine.

**Claude Code**

```
claude plugin marketplace add singh-pk/interview-magnet-plugin-test
claude plugin install interview-magnet-test@interview-magnet-plugin-test
```

**Codex**

```
codex plugin marketplace add singh-pk/interview-magnet-plugin-test
codex plugin add interview-magnet-test@interview-magnet-plugin-test
```

Then start a new chat and say "set up Interview Magnet". If the engine isn't on your computer yet, Claude or Codex offers to install it with the official installer and asks for your license key. Restart the app once it's done, and say "set up Interview Magnet" again.

The installer on the website adds this same plugin to Claude Code and Codex for you, so if you installed from there, you already have it.

## What's in this repository

- `claude/`: the plugin for Claude Code. Its skills, and `engine.mcpb`, which tells Claude Code to start the installed engine at `~/.interview-magnet-test/engine/current/interview-magnet serve` (`interview-magnet.exe` on Windows). The bundle contains no program.
- `codex/`: the same plugin for Codex. Codex can only start a program inside the plugin, so `launcher/start` (a shell script, macOS and Linux) and `launcher/start.exe` (Windows, built from `launcher/start.go`) start that same installed engine and do nothing else.
- Both folders hold the same five skills: setup, run, review, settings and status.

## What it runs, sends and fetches

- **The engine on your computer.** The plugin starts the engine installed in `~/.interview-magnet-test` and gives Claude or Codex its tools. The engine keeps everything in that folder: your profile, facts, resume, the roles it found, what it sent and its browser profile with your sign-ins.
- **Installing the engine.** When the engine is missing, the setup skill asks before it runs the official installer from https://releases-test.interviewmagnet.app (`install.sh` on macOS and Linux, `install.ps1` on Windows). The installer downloads the engine and checks its signature.
- **Your AI app's provider.** Claude Code or Codex sends what it reads and writes to its provider under your own account, as with anything else you do in it.
- **License checks.** The engine sends your license key to Dodo Payments, the payment provider, when you activate it and from time to time after that.
- **Updates.** The engine checks https://releases-test.interviewmagnet.app for a newer signed release at most once an hour while it runs.
- **Usage stats.** On unless you turn them off. The engine sends PostHog (EU servers) anonymous counts and short codes about how it runs: how runs went and what stopped them, which steps failed, why a license key did not activate, whether the browser or an update failed, and the broad kinds of jobs applied to. With them go a random id made on your computer (not linked to your license), the app version, the operating system and processor, and your country. A failed install sends one note with the system, version and failed step, and no id. Never names, companies, job titles, links, your profile or anything you or an employer wrote. To stop them, ask Interview Magnet to "turn off usage stats", or before installing create an empty file named `telemetry-off` in the `.interview-magnet` folder in your home folder. Details: https://interviewmagnet.app/privacy
- **The sites it works on.** To find and apply for roles it visits job boards, employers' sites, application forms, search engines and, if you turn those on, LinkedIn, X and your webmail, from your computer and its own browser, as you would.

We don't receive your profile, resume, applications, messages or browsing. Full details: https://interviewmagnet.app/privacy

## Support

Terms: https://interviewmagnet.app/terms · Privacy: https://interviewmagnet.app/privacy · Contact: https://interviewmagnet.app/contact
