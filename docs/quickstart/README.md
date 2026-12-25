# Quickstarts

One page per capability the CLI and the MCP server drive. Every command on
these pages was run against a real machine and the output shown is what the
run printed. The full transcripts, with the commit they ran at, are in
[../verification/cli-mcp.md](../verification/cli-mcp.md).

- [Remote device](remote-device.md): drive an Android machine - screenshot,
  tap, swipe, type - and read the screen back.
- [Remote browser](remote-browser.md): drive a page in the browser on the
  machine, through `agent-device --platform web`.
- [Ephemeral bash](ephemeral-bash.md): run a command on a machine that the
  vendor deletes when its time is up.
- [Cloud agent](cloud-agent.md): install an agent on a machine and message
  it. The install ran on a Sandscale machine; the message and the agent's
  own reply ran on the `local` origin.

Each page uses one of the origins the kit already ships (`instabox`,
`local`, `sandscale`) and one of the components it already ships. Nothing
here needs a new origin or a new component.

## The two rules that apply to every page

**One command, one cwd.** A command that changes directory has to find its
target, and steps are chained with `&&`, never with `;` after an unchecked
`cd`.

**The transcript names the command.** Each page shows the stratum command
first and the output under it, so a reader can tell which line came from
which command.
