package status

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

// agentConfigHashError is the sentinel the remote script prints when a path
// exists but its hash could not be computed. The parser keeps it and
// agentConfigHashes turns it into a problem: a path that cannot be hashed
// is not a path that is missing.
const agentConfigHashError = "ERROR"

// agentConfigHashPattern is the only hash shape the remote script produces.
// Anything else on the stream is not a hash and is dropped rather than
// reported as one.
var agentConfigHashPattern = regexp.MustCompile(`^[0-9a-f]{64}$`)

// parseAgentConfigOutput reads the script's lines into path -> hash. A
// missing path is kept with an empty hash, so the comparison can report it;
// a failed hash is kept as agentConfigHashError; a line whose hash is
// neither MISSING, ERROR nor a sha256 digest is ignored.
func parseAgentConfigOutput(out string) map[string]string {
	result := make(map[string]string)
	for _, line := range strings.Split(strings.TrimSpace(out), "\n") {
		path, hash, ok := strings.Cut(line, "\t")
		if !ok || path == "" {
			continue
		}
		hash = strings.TrimSpace(hash)
		switch {
		case hash == "MISSING":
			result[path] = ""
		case hash == agentConfigHashError:
			result[path] = agentConfigHashError
		case agentConfigHashPattern.MatchString(hash):
			result[path] = hash
		}
	}
	return result
}

// agentConfigHashFailures names the paths whose hash the remote script
// reported as ERROR.
func agentConfigHashFailures(hashes map[string]string) []string {
	var failed []string
	for path, hash := range hashes {
		if hash == agentConfigHashError {
			failed = append(failed, path)
		}
	}
	sort.Strings(failed)
	return failed
}

// agentConfigComparableHashes drops the failed paths from a hash map and
// names them. The ERROR sentinel is how a failure is DETECTED, but it is
// not a content hash: if it stayed in the map it would be counted as a
// digest by agentConfigReference and could become the fleet reference, so
// a probe failure would be reported as a match (or as drift against the
// sentinel) instead of a problem.
//
// A failed path is left OUT of the map rather than mapped to "": "" means
// "missing on this machine", and the path was present - it just could
// not be hashed. The caller keeps the named paths so it can leave them
// out of the comparison for that machine.
func agentConfigComparableHashes(hashes map[string]string) (map[string]string, map[string]bool) {
	out := make(map[string]string, len(hashes))
	unhashed := make(map[string]bool)
	for path, hash := range hashes {
		if hash == agentConfigHashError {
			unhashed[path] = true
			continue
		}
		out[path] = hash
	}
	return out, unhashed
}

// agentConfigMachine is one machine's hashes for one agent, the input to
// the comparison. A path absent from Hashes, or mapped to "", was missing
// on that machine.

// agentConfigHashes probes one machine for one agent's portable paths.
//
// A path that exists but cannot be hashed is reported as a problem, not as
// absence, and it does NOT discard the hashes of the other paths: one
// unhashable file would otherwise hide the drift on every portable path
// of that agent, and the fleet would read as clean because the machine was
// skipped wholesale. The failed path is kept in the map under the
// ERROR sentinel, so the caller can name it, and the paths that did hash
// are still compared.
//
// The error is returned alongside the map so the caller records the
// problem, and the map is returned too so the caller keeps the paths that
// did hash.
func agentConfigHashes(d *config.Doc, machineName string, m config.Machine, agent *config.AgentContract) (map[string]string, error) {
	script := agentConfigHashScript(agent)
	if script == "" {
		return map[string]string{}, nil
	}
	originScript, env, err := originFor(d, m)
	if err != nil {
		return nil, err
	}
	if originScript == "" {
		return nil, fmt.Errorf("no origin")
	}

	out, code, err := runOriginCapture(originScript, []string{"exec", machineName, "--", "bash", "-lc", script}, env)
	if err != nil {
		return nil, err
	}
	if code != 0 {
		return nil, fmt.Errorf("exit %d", code)
	}
	hashes := parseAgentConfigOutput(out)
	if failed := agentConfigHashFailures(hashes); len(failed) > 0 {
		// The failed path stays in the map under the ERROR sentinel, and
		// the paths that did hash are returned with it. The caller records
		// the problem and still compares the rest.
		return hashes, fmt.Errorf("hash failed for %s", strings.Join(failed, ", "))
	}
	return hashes, nil
}

// runOriginCapture runs an origin adapter and captures its standard output,
// which for a hash probe carries only hashes. Standard error is dropped for
// the same reason runOrigin swallows both: an adapter may echo an
// authenticated request, and that must not reach a terminal or a CI log.
func runOriginCapture(script string, args []string, extraEnv map[string]string) (string, int, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "bash", append([]string{script}, args...)...)
	cmd.Env = os.Environ()
	for k, v := range extraEnv {
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	out, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return "", -1, fmt.Errorf("timed out after 30s")
		}
		if ee, ok := err.(*exec.ExitError); ok {
			return string(out), ee.ExitCode(), nil
		}
		return string(out), -1, err
	}
	return string(out), 0, nil
}
