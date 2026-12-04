---
name: setup
description: Set up Interview Magnet for job searching in about an hour over nine steps that can be paused and resumed - sign in once in its browser, turn the resume and other work into confirmed facts and highlights, say which roles and pay are wanted, sharpen the resume and LinkedIn, and run a first search. Use when the person wants to start, set up, or redo their Interview Magnet profile.
---
Call the `im` tool with `return im.status()`. If it is not activated, ask for the license key and call `im_act("license_activate", {key})`.
Then load the playbook (`return im.playbook({name: "setup"})`) and follow it exactly.

If you have no `im` tool, the Interview Magnet engine (the program this plugin starts on the person's computer) isn't installed yet. Then, instead:

1. Say so in plain words, and ask whether to install it now with the official installer. Ask for their license key too. If they don't have one, say Interview Magnet needs one and that https://interviewmagnet.app/ has the details, and stop.
2. With their OK, read the official install instructions at https://interviewmagnet.app/install.md, run the installer command they give for this computer (macOS or Linux, or Windows PowerShell) with the person's key in place of the placeholder and the installer from https://releases-test.interviewmagnet.app, and wait for it to finish.
3. Tell them whether it worked. If it failed, say why and what they can do, and don't try other ways to install it. If the key is in use on another computer, they free it there or write to support.
4. When it worked, tell them to quit and reopen this app, start a new chat, and say "set up Interview Magnet".
