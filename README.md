# plugin-hook

The kind `hook`: a script that a repository gives the harnesses to run on an event. A harness is the
program an agent works in, such as Claude Code.

## What it provides

- `kind:hook` — the script, the event it runs on, and which tool calls it is for.

## Use it

The kind is built into charly, so a repository's `charly.yml` names it directly:

```yaml
guard-push:
  hook:
    description: Refuses a force-push before it reaches the remote.
    location: .agents/hooks/guard-push.sh
    event: pre_tool_use
    matcher: Bash
    when: {contains: git push}
```

Before an agent runs a shell command that contains `git push`, its harness runs the script, which decides
whether to refuse the call. The names of the events are the same for every harness. Run `charly box validate`
in the repository's root to check the entry. It refuses, for example, `event: PreToolUse`, which is one
harness's own name for `pre_tool_use`.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-hook/plugin-hook/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
