#!/usr/bin/env bash
# register.sh - register the Orca environment for a link.
#
# Sourced by link.sh. Holds the step that turns a pairing offer into an
# Orca environment and tells the caller which id to record.
#
# The helpers need ORCA_BIN, ORCA_JSON, LABEL, LINK_NAME, PAIR_URL and
# PAIR_CODE, and they set ENV_ID and ENV_ID_FROM_ENVELOPE. RECORD_ONLY
# says the host was already linked, so no environment is registered and
# the pairing code is not spent.
#
# Usage: . register.sh
#
# A failure prints the reason and exits the script: a link that cannot
# name its environment must not go on to record one.

# env_id prints the environment id a JSON envelope carries.
env_id() {  # $1 = JSON envelope
  printf '%s' "$1" | python3 "$ORCA_JSON" env-id 2>/dev/null
}

# env_ok prints yes, no or unknown for a JSON envelope.
env_ok() {  # $1 = JSON envelope
  printf '%s' "$1" | python3 "$ORCA_JSON" env-ok 2>/dev/null
}

# env_ids prints the space-separated environment ids a JSON envelope
# carries.
env_ids() {  # $1 = JSON envelope
  printf '%s' "$1" | python3 "$ORCA_JSON" env-ids 2>/dev/null
}

# err_msg prints the error a JSON envelope carries.
err_msg() {  # $1 = JSON envelope
  printf '%s' "$1" | python3 "$ORCA_JSON" err-msg 2>/dev/null
}

# register_environment registers the environment, or keeps the existing
# one when RECORD_ONLY is set. $1 is the space-separated environment ids
# the list carried BEFORE this run's add: a suspect is an environment
# that appeared since.
register_environment() {
  local before_ids="$1" add_out add_rc add_ok err extra env_id suspect

  if [ "$RECORD_ONLY" -eq 1 ]; then
    # Already linked: the environment exists and points at this host, so
    # the add is skipped entirely. Calling it would spend a second
    # pairing code on a host the CLI refuses anyway, and the refusal
    # costs the code.
    echo "    [ok] this host is already linked in Orca as '$LINK_NAME' ($ENV_ID); the pairing code was not used"
    return 0
  fi

  add_out="$("$ORCA_BIN" 9>&- environment add --name "$LABEL" --pairing-code "$PAIR_URL" --json 2>/dev/null)"
  add_rc=$?
  add_ok="$(env_ok "$add_out")"

  if [ "$add_rc" -ne 0 ] || [ "$add_ok" != "yes" ]; then
    err="$(err_msg "$add_out")"
    # A CLI error can quote the rejected credential, either as the whole
    # URL or as the bare code. Neither may reach the operator's logs (the
    # kit captures this script's stderr and puts it in the apply log), so
    # both are replaced before the message is printed. The replacement is
    # done in the shell, not in a child process, so the code does not
    # land on a second command line either.
    err="${err//"$PAIR_URL"/[redacted]}"
    err="${err//"$PAIR_CODE"/[redacted]}"
    extra=""
    if [ "$add_ok" = "yes" ]; then
      # The envelope says the add succeeded but the CLI exited non-zero.
      # The environment exists and its id is in the envelope, so it can be
      # removed safely, exactly as the record-write path does below.
      env_id="$(env_id "$add_out")"
      if [ -n "$env_id" ]; then
        if "$ORCA_BIN" 9>&- environment rm --environment "$env_id" --json >/dev/null 2>&1; then
          echo "    [warn] the add reported success but exited $add_rc; removed the Orca environment $env_id it registered" >&2
        else
          echo "    [warn] the add reported success but exited $add_rc; remove the Orca environment $env_id by hand" >&2
        fi
      else
        extra="; the add reported success but carried no environment id, so an Orca environment named '$LABEL' may exist that no record points at"
      fi
    elif [ "$add_ok" != "no" ]; then
      # ok:false is an explicit refusal, so Orca registered nothing. Any
      # other outcome is unknown: the CLI may have registered the
      # environment and then failed to report it. Re-list and name a
      # suspect, so an environment no record points at is visible instead
      # of silent. It is not removed here: an id found by a name lookup
      # cannot be proven to be this run's, and removing another writer's
      # environment would break a link the operator did not ask to break.
      suspect="$("$ORCA_BIN" 9>&- environment list --json 2>/dev/null | python3 "$ORCA_JSON" suspect "$LABEL" "$before_ids" 2>/dev/null)"
      if [ -n "$suspect" ]; then
        extra="; Orca may hold environment $suspect named '$LABEL' that no Stratum record points at - check Orca and remove it if it is unwanted"
      fi
    fi
    echo "LINK_FAIL: could not register the Orca environment as '$LABEL': ${err:-orca-ide environment add failed}${extra}" >&2
    exit 6
  fi

  ENV_ID="$(env_id "$add_out")"
  ENV_ID_FROM_ENVELOPE=1
  if [ -z "$ENV_ID" ]; then
    ENV_ID_FROM_ENVELOPE=0
    # The add succeeded but the envelope carried no id. The environment
    # exists in Orca, so it has to be found there: an entry that was not
    # registered would leave an Orca entry that no later unlink can
    # target.
    ENV_ID="$("$ORCA_BIN" 9>&- environment list --json 2>/dev/null | python3 "$ORCA_JSON" find-env-id "$LABEL" 2>/dev/null)"
  fi
  if [ -z "$ENV_ID" ]; then
    # Neither the envelope nor the list names it. The environment cannot
    # be identified, so it cannot be removed safely: a name-keyed remove
    # could delete an entry another writer (the Orca app, another link)
    # created in the meantime. Report it and leave it to the operator.
    echo "LINK_FAIL: the environment was registered as '$LABEL' but could not be identified" >&2
    echo "    [warn] remove the Orca environment '$LABEL' by hand" >&2
    exit 6
  fi

  echo "    [ok] registered Orca environment '$LABEL' ($ENV_ID)"
  return 0
}
