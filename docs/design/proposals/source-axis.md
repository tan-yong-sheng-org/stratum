# Source axis: code sources as plugins

Status: not built, and not proposed. The capability the question asks for
already exists in the kit, under two names, in two places.

## The question

> I am thinking to have another axis, perhaps calling "Source" where we can
> make github, gitlab, s3 as the source of code that we can attach to the
> machines we want, is that a good idea to support or not.

## What the kit already does

Two different things in this repo are called a source, and neither needs a
new axis.

**1. Where a plugin comes from.** `[kit] origin_sources`,
`component_sources` and `client_sources` (config/config.toml:49-51) name
places outside the kit that origins, components and clients resolve from,
as `source/name`. A source spec is `name=path:/dir` or
`name=git:<url>[@ref]`; a git source is cloned into the user cache dir and
reused (internal/config/sources.go). This is a source of *plugin
definitions*.

**2. Where a machine's code comes from.** The `sync` component kind
carries a `source` field: `archive:<name>` (shipped with the kit),
`git:<url>[@ref]`, or `s3://bucket/prefix`
(config/schema/component.schema.json:132-135). A `sync` component with
that source is attached to a machine like any other component, so github,
gitlab and s3 trees are already attachable to machines today. This is a
source of *code*.

So the answer to the question is: the capability exists, in the `sync`
component kind, and it is attached to a machine through the machine's
component list. Nothing is missing that an axis would add.

## Why a fourth axis is not warranted

1. **The axes carry plugins, and a source is not a plugin.** Origins,
   components and clients each ship a directory with a manifest, a
   lifecycle and a verb set. A source has none of those. Adding it as an
   axis means the config contract gains a fourth thing that is not a
   plugin, which breaks the rule that the three axes are the plugin model.
2. **It would duplicate `kind = "sync"`.** A `Source` axis and a `sync`
   component's `source` field would be two ways to say "this tree comes
   from there". When both are given, the config contract needs a rule for
   which one wins; a rule that only exists to disambiguate two spellings of
   one idea is the cost the plugin model is meant to avoid.
3. **The machine list is already the attachment point.** A machine's
   components list is where a tree is attached. A `Source` axis would add
   a second list on the same machine, and the operator would have to keep
   the two in step by hand.
4. **The plugin-source case is already an axis-adjacent field, not an
   axis.** `[kit].*_sources` extends the kit without becoming a fourth
   axis, because it names where the existing axes resolve from. A code
   source should extend the same way: a field on the thing that needs it.

## What is genuinely missing, and how to get it

Three real gaps sit behind the question. Each is smaller than an axis.

1. **A shorthand for the common case.** Writing a component file per repo
   is heavier than one line. A `source` field on the machine block
   (`[machines.x] source = "git:https://github.com/o/r@main"`) could
   desugar into a generated `sync` component at load time. That is one
   schema field and one expansion step, not an axis - and it must not
   shadow a `sync` component the operator wrote by hand.
2. **A private repo.** `git:<url>` needs credentials, and s3 needs a key.
   The secrets registry already exists; the missing piece is passing the
   credential to the fetch without writing it into a manifest. That work
   belongs with docs/design/proposals/runtime-secrets.md.
3. **A shipped component that uses it.** No component in the kit is
   currently of kind `sync`, so the machinery is implemented but not
   exercised by anything the kit ships. One component that syncs a
   repository into a machine would prove the path and give the field a
   first use.

## Verdict

Do not add a Source axis. The `sync` component kind already attaches
github, gitlab and s3 trees to machines, and `[kit].*_sources` already
covers where plugins come from. If the operator wants the one-line
shorthand, propose it as a machine field with the expansion rules above, in
its own proposal, once there is a shipped `sync` component to expand into.

## Evidence

- `config/config.toml:49-51` - the kit's source lists
- `config/schema/config.schema.json:37-59` - `origin_sources`,
  `component_sources`, `client_sources`
- `internal/config/sources.go` - how a source spec is parsed and resolved
- `config/schema/component.schema.json:132-135` - the `sync` component's
  `source` field and its three forms
- `internal/apply/sync.go` - the sync machinery that consumes it
