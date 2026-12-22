# plugin-hook

The kind `hook`: a script that a repository gives the harnesses to run on an event.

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

- `event` is `session_start`, `user_prompt_submit`, `pre_tool_use`, `post_tool_use` or `stop`.
- `matcher`, optional, is the tool whose calls the script is for.
- `when`, optional, is a further condition: here, only calls that contain `git push`. The script decides
  what it refuses among them.
- `wire: false` is for a script that only other hooks call. It is delivered with the others, and no event
  starts it. Without `wire`, the event does.

`description`, `location` and `event` are always required. Run `charly box validate` in the repository's
root to check the entry.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-hook/plugin-hook/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
