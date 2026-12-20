# What the apply review and approval view should look like

Status: open
Type: prototype
Blocked by: 04-grilling-admin-verbs.md, 09-grilling-run-history-and-rollback.md

## Question

What should the apply review and approval view look like?

Build a throwaway prototype of the screen that shows the plan, per-machine progress, failures, and the snapshot to revert to, so the shape can be judged before any real implementation. The prototype answers a design question, not a build question: it is throwaway, it lives on its own `prototype/<name>` branch, and it is never merged.

The prototype depends on the decision about whether the surface owns fleet-admin operations and what confirmation each mutating action gets, and on whether a run history and rollback point exist.

Facts are the agent's job; the decision is yours.
