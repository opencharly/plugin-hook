# DESIGN.md — plugin-hook: the kind `hook`

The umbrella `DESIGN.md` holds the laws and the rules general to every word. This file holds the design of
the kind `hook`, which this repository serves. Its rules have ids of their own, `D-HOOK-<n>`.

**D-HOOK-1 The kind `hook` is a script that a repository gives a harness to run on an event.** `location`
names the script by its path in the project; the text of the file never stands in the node, and the node
never names its language. The script is emitted as it stands, with its `mode`; `wire: false` gives the
harness the file alone, for another hook to call. A hook's fields are authored, never derived from the name
of the node.

**D-HOOK-2 `event` names when the harness runs the script**, by the same word for every harness:
`session_start`, `user_prompt_submit`, `pre_tool_use`, `post_tool_use` and `stop`. A harness's own name for
an event is refused.

**D-HOOK-3 `matcher` names the tool whose calls the script is for, on the two events about tools; without it
every tool.** `when` is a further condition on the call, and the script decides what it refuses among the
calls that match, in the way its harness expects.

## Shapes

`schema/hook.cue` holds `#Hook`, with the event rows `_hookEvent` and their derived word list.
