# verbs/cli.sh - verb implementations for origins/instabox/origin.sh.
# Sourced by origin.sh; not executable on its own.

verb_ssh_config_snapshot_secrets() {
    need_cli
    # These verbs still wrap the vendor CLI; the API equivalents
    # (ssh-tokens, snapshots, secrets) are not yet mapped.
    case "$verb" in
      ssh-config)
        name="${1:?usage: ssh-config <name>}"
        "$CLI" ssh-config "$name"
        ;;
      snapshot)
        sub="${1:?usage: snapshot save|restore|list}"; shift
        case "$sub" in
          save)    name="${1:?usage: snapshot save <name> [snap-name]}"; shift
                   "$CLI" snapshot save "$name" "$@" ;;
          restore) name="${1:?usage: snapshot restore <name> <snap>}"; snap="${2:?}"
                   "$CLI" restore "$name" --snapshot "$snap" ;;
          list)    "$CLI" snapshot ls --json ;;
          *) fail "unknown snapshot verb '$sub'" ;;
        esac
        ;;
      secrets)
        sub="${1:?usage: secrets select <name> --secrets ...}"; shift
        [ "$sub" = "select" ] || fail "only 'secrets select' is supported"
        name="${1:?usage: secrets select <name> --secrets ...}"; shift
        "$CLI" secrets select "$name" "$@"
        ;;
    esac
}
