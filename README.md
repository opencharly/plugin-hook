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

- `event` is when the script runs:

  | Event | The script runs |
  |---|---|
  | `session_start` | when a session starts |
  | `user_prompt_submit` | when the user sends a message, before the agent reads it |
  | `pre_tool_use` | before a tool is called; it can refuse the call |
  | `post_tool_use` | after a tool was called |
  | `stop` | when the agent wants to end its turn |

- `matcher`, optional, is the tool whose calls the script is for, for the two events about tools. Without
  it, that is every tool.
- `when`, optional, is a further condition: here, only calls that contain `git push`. The script decides
  what it refuses among them, in the way its harness expects. For Claude Code it ends with exit status 2.
- `mode`, optional, is the mode of the delivered file, such as `"0755"`.
- `wire: false` is for a script that only other hooks call. The harness gets the file as it gets every
  hook's script, but no event starts it. `event` is still required then; name the event of the hook that calls it.

`description`, `location` and `event` are always required. Run `charly box validate` in the repository's
root to check the entry. It refuses, for example, `event: PreToolUse`: that is the harness's own name for
the event, and here every harness has the one name `pre_tool_use`.

Full reference: https://opencharly.ai/reference/plugin/github-com-opencharly-plugin-hook/plugin-hook/

## OpenCharly

**The hive coding tool for you and your agents.**

- Documentation: https://opencharly.ai
- Development happens in the [opencharly/opencharly](https://github.com/opencharly/opencharly) umbrella: its README is the development setup, its `AGENTS.md` is the rulebook.
- Issues: file them in this repository, through the org issue form.
