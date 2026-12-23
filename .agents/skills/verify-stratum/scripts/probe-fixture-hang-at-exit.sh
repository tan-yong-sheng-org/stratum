#!/usr/bin/env bash
# probe-fixture-hang-at-exit.sh - a harness whose EXIT trap HANGS.
#
# Usage: probe-fixture-hang-at-exit.sh
#
# The harness installs an EXIT trap that blocks, and returns normally.
# So the source SUCCEEDS (the child prints "REACHED END"), and the
# shell only hangs later, when it exits and runs the trap.
#
# This is the shape the "makes the shell hang at exit" branch is for.
# A fixture that blocks during the SOURCE reaches a different branch
# entirely - the source-bound kill - and never gets here.
#
# The trap sleeps, so the probe's re-source bound expires and kills the
# child's process group. The child was killed at the bound, so its EXIT
# trap never completes and the marker it would write is absent.

trap 'sleep 30' EXIT

echo "harness: installed a blocking EXIT trap"
