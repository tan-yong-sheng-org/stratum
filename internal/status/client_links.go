package status

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
)

const t3ListTimeout = 30 * time.Second

type t3Environment struct {
	EnvironmentID    string          `json:"environmentId"`
	EnvironmentIDAlt string          `json:"environment_id"`
	Status           string          `json:"status"`
	ExpiresAt        string          `json:"expiresAt"`
	ExpiresAtAlt     string          `json:"expires_at"`
	LastError        json.RawMessage `json:"lastError"`
	LastErrorAlt     json.RawMessage `json:"last_error"`
}

// expiresAt returns the deadline the CLI reports for this environment,
// or "" when it reports none.
//
// The CLI owns this deadline. It renews a link's expiry when the link is
// used and reports the new date, so the value is already activity-adjusted
// and stratum must not compute an age of its own - and must not hold a
// 30-day window either, because the window is upstream's to state.
//
// An absent or empty deadline means the CLI said nothing about one, which
// is not the same as "expired". A link with no deadline is not known to be
// expired and is not treated as such.
func (e t3Environment) expiresAt() string {
	if e.ExpiresAt != "" {
		return e.ExpiresAt
	}
	return e.ExpiresAtAlt
}

// expired reports the deadline as a date and whether it has passed.
//
// The comparison is against the CLI's own deadline, never against the age
// of the link: an actively used link has its deadline pushed out, so an
// age check would declare a live link expired. A deadline that cannot be
// parsed is unknown, not passed - an unreadable date is not evidence of
// expiry, and stratum has no deadline to compare.
func (e t3Environment) expired(now time.Time) (string, bool) {
	deadline := e.expiresAt()
	if deadline == "" {
		return "", false
	}
	parsed, err := time.Parse(time.RFC3339, deadline)
	if err != nil {
		return "", false
	}
	return parsed.Format("2006-01-02"), now.After(parsed)
}

func (e t3Environment) id() string {
	if e.EnvironmentID != "" {
		return e.EnvironmentID
	}
	return e.EnvironmentIDAlt
}

func (e t3Environment) lastError() string {
	raw := e.LastError
	if len(raw) == 0 {
		raw = e.LastErrorAlt
	}
	var message string
	if len(raw) > 0 && string(raw) != "null" {
		if err := json.Unmarshal(raw, &message); err != nil {
			return ""
		}
	}
	return redactT3Error(message)
}

type clientLinkRecord struct {
	EnvironmentID    string `json:"environment_id"`
	EnvironmentIDAlt string `json:"environmentId"`
}

func (r clientLinkRecord) id() string {
	if r.EnvironmentID != "" {
		return r.EnvironmentID
	}
	return r.EnvironmentIDAlt
}

type clientLinkRef struct {
	machine string
	index   int
	bin     string
	id      string
}

// inspectClientLinks compares T3 client records with the T3 Code environment
// list. It reads only the environment id from stratum's record and never
// returns the rest of that record or command output.
func inspectClientLinks(d *config.Doc, machines []string, includeLive bool) (map[string][]ClientLinkHealth, []string, bool) {
	byMachine := make(map[string][]ClientLinkHealth)
	var refs []clientLinkRef
	bins := map[string]bool{}
	problems := []string{}
	foundClient := false

	for _, machine := range machines {
		m := d.Config.Machines[machine]
		for _, key := range m.Clients {
			plugin := d.Clients[key]
			if !isT3Client(key, plugin) {
				continue
			}
			foundClient = true
			link := ClientLinkHealth{Client: key, State: ClientLinkNotLinked}
			record, exists, err := readClientLinkRecord(d, key, machine)
			if err != nil {
				// An unreadable record is unverifiable, not known to be
				// wrong: it stays a detail so a healthy fleet does not
				// exit nonzero because a record file was unreadable.
				link.State = ClientLinkUnknown
				link.Detail = "link record is not readable"
				byMachine[machine] = append(byMachine[machine], link)
				continue
			}
			if !exists {
				byMachine[machine] = append(byMachine[machine], link)
				continue
			}
			environmentID := record.id()
			if environmentID == "" {
				// link.sh can write an id-less record (no python3 on the
				// control plane, or a link made before ids were recorded).
				// It is still a recorded link; it just cannot be checked.
				link.State = ClientLinkUnknown
				link.Detail = "record has no environment id"
				byMachine[machine] = append(byMachine[machine], link)
				continue
			}
			link.State = ClientLinkUnknown
			index := len(byMachine[machine])
			byMachine[machine] = append(byMachine[machine], link)
			bin := "t3"
			if plugin != nil && plugin.LocalBin != "" {
				bin = plugin.LocalBin
			}
			bins[bin] = true
			refs = append(refs, clientLinkRef{machine: machine, index: index, bin: bin, id: environmentID})
		}
	}

	if len(refs) == 0 {
		return byMachine, problems, foundClient
	}

	lists := make(map[string][]t3Environment, len(bins))
	listErrors := make(map[string]error, len(bins))
	for bin := range bins {
		list, err := t3EnvironmentList(bin)
		if err != nil {
			listErrors[bin] = err
			continue
		}
		lists[bin] = list
	}

	for _, ref := range refs {
		link := &byMachine[ref.machine][ref.index]
		if err := listErrors[ref.bin]; err != nil {
			// A failed list is a transient condition: the CLI may be
			// missing, slow or briefly broken. It stays a detail so a
			// healthy fleet does not fail status or doctor because the
			// client could not be asked, not because a link is gone.
			link.State = ClientLinkUnknown
			link.Detail = err.Error()
			continue
		}
		var match *t3Environment
		for i := range lists[ref.bin] {
			if lists[ref.bin][i].id() == ref.id {
				match = &lists[ref.bin][i]
				break
			}
		}
		if match == nil {
			link.State = ClientLinkMissing
			link.Detail = "environment is absent from the T3 environment list"
			problems = append(problems, fmt.Sprintf("machine %s: recorded T3 environment is missing", ref.machine))
			continue
		}
		link.State = ClientLinkPresent
		// The expiry is a fact of the environment list, not a live probe,
		// so it is reported whenever the list answered - plain status as
		// well as --live and doctor. An expired link is drift: apply
		// re-links it, so the recorded link no longer matches what apply
		// would produce.
		//
		// The deadline is the CLI's, not stratum's: it renews a link's
		// expiry when the link is used, so an actively used link is not
		// expired and stratum must not compute an age of its own.
		if expires, expired := match.expired(time.Now()); expires != "" {
			link.ExpiresAt = expires
			link.Expired = expired
			if expired {
				problems = append(problems, fmt.Sprintf("machine %s: recorded T3 link expired on %s", ref.machine, expires))
			}
		}
		if includeLive {
			link.EnvironmentStatus = sanitizeT3Status(match.Status)
			link.LastError = match.lastError()
			// Only a status that says the peer cannot be reached is a
			// failure. An empty status means the CLI did not say, which
			// is unverifiable, not known to be wrong: adding a problem
			// for it would fail a healthy fleet's status and doctor.
			if LinkUnreachable(link.EnvironmentStatus) {
				problems = append(problems, fmt.Sprintf("machine %s: T3 environment status is %s", ref.machine, link.EnvironmentStatus))
			}
		}
	}
	return byMachine, problems, foundClient
}

// doctorClientLinkCheck is the doctor view of the link health status
// reports: one check that fails when a recorded environment is gone and
// stays a detail when the link could not be verified.
func doctorClientLinkCheck(d *config.Doc, machines []string) (Check, bool) {
	linksByMachine, _, found := inspectClientLinks(d, machines, true)
	if !found {
		return Check{}, false
	}
	check := Check{Subject: "client links", State: StateOK}
	linked, checked := 0, 0
	for _, machine := range machines {
		for _, link := range linksByMachine[machine] {
			check.Details = append(check.Details, machine+": "+DescribeClientLink(link))
			if link.State != ClientLinkNotLinked {
				checked++
			}
			if link.State == ClientLinkPresent {
				linked++
			}
			// A missing environment is the warning this check exists for.
			// An unreachable peer and an unverifiable link (the CLI
			// failed, timed out, or the record has no id) are transient or
			// weaker, not gone, so they stay details: doctor must not fail
			// a healthy fleet because the client could not be asked.
			//
			// An expired link is neither: the link is still there and
			// still does not work, so it is a failure like a missing one
			// - the next apply has to re-mint it, and an operator who is
			// not told will find out when an agent cannot reach the
			// machine.
			if link.State == ClientLinkMissing || link.Expired {
				check.State = StateFailed
			}
		}
	}
	check.Summary = fmt.Sprintf("%d recorded T3 link(s), %d present", checked, linked)
	if check.State != StateOK {
		check.Summary = fmt.Sprintf("%d recorded T3 link(s), %d present, needs attention", checked, linked)
	}
	return check, true
}

func isT3Client(key string, plugin *config.ClientPlugin) bool {
	if plugin != nil && strings.EqualFold(plugin.Name, "t3") {
		return true
	}
	return filepath.Base(key) == "t3"
}

func readClientLinkRecord(d *config.Doc, client, machine string) (clientLinkRecord, bool, error) {
	if !safeRecordName(machine) {
		return clientLinkRecord{}, false, fmt.Errorf("unsafe machine name")
	}
	clientDir := d.ClientRecordDir(client)
	linksDir := filepath.Dir(clientDir)
	for _, dir := range []string{linksDir, clientDir} {
		info, err := os.Lstat(dir)
		if os.IsNotExist(err) {
			return clientLinkRecord{}, false, nil
		}
		if err != nil {
			return clientLinkRecord{}, false, fmt.Errorf("cannot inspect link record directory")
		}
		if !info.IsDir() {
			return clientLinkRecord{}, false, fmt.Errorf("link record directory is not a real directory")
		}
	}

	path := filepath.Join(clientDir, machine+".json")
	info, err := os.Lstat(path)
	if os.IsNotExist(err) {
		return clientLinkRecord{}, false, nil
	}
	if err != nil {
		return clientLinkRecord{}, false, fmt.Errorf("cannot inspect link record")
	}
	if !info.Mode().IsRegular() {
		return clientLinkRecord{}, false, fmt.Errorf("link record is not a regular file")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return clientLinkRecord{}, false, fmt.Errorf("cannot read link record")
	}
	var record clientLinkRecord
	if err := json.Unmarshal(data, &record); err != nil {
		return clientLinkRecord{}, true, fmt.Errorf("link record is invalid")
	}
	return record, true, nil
}

func safeRecordName(name string) bool {
	return name != "" && name != "." && name != ".." && filepath.Base(name) == name && !strings.Contains(name, "\\")
}

func t3EnvironmentList(bin string) ([]t3Environment, error) {
	ctx, cancel := context.WithTimeout(context.Background(), t3ListTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "environment", "list", "--json")
	output, err := cmd.Output()
	if err != nil {
		if ctx.Err() != nil {
			return nil, fmt.Errorf("t3 environment list timed out")
		}
		return nil, fmt.Errorf("t3 environment list failed: %w", err)
	}
	return parseT3EnvironmentList(output)
}

func parseT3EnvironmentList(output []byte) ([]t3Environment, error) {
	trimmed := bytes.TrimSpace(output)
	if len(trimmed) == 0 {
		return nil, fmt.Errorf("t3 environment list returned no data")
	}
	if trimmed[0] == '[' {
		var environments []t3Environment
		if err := json.Unmarshal(trimmed, &environments); err == nil && environments != nil {
			if err := validateT3Environments(environments); err == nil {
				return environments, nil
			}
		}
	}

	var invalidArray bool
	for offset, ch := range trimmed {
		if ch != '[' {
			continue
		}
		decoder := json.NewDecoder(bytes.NewReader(trimmed[offset:]))
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			continue
		}
		var environments []t3Environment
		if err := json.Unmarshal(raw, &environments); err != nil || environments == nil {
			continue
		}
		if err := validateT3Environments(environments); err != nil {
			invalidArray = true
			continue
		}
		return environments, nil
	}
	if invalidArray {
		return nil, fmt.Errorf("t3 environment list contains an entry without an environment id")
	}
	return nil, fmt.Errorf("t3 environment list is not a JSON array")
}

func validateT3Environments(environments []t3Environment) error {
	for _, environment := range environments {
		if environment.id() == "" {
			return fmt.Errorf("missing environment id")
		}
	}
	return nil
}

var (
	bearerSecretPattern = regexp.MustCompile(`(?i)(bearer\s+)[A-Za-z0-9._~+/-]+=*`)
	querySecretPattern  = regexp.MustCompile(`(?i)([?&](?:token|pairing[-_]?code|code|secret|access[_-]?token|api[_-]?key|pass(?:wd|phrase))=)[^&\s]+`)
	jsonSecretPattern   = regexp.MustCompile(`(?i)("(?:token|pairingCode|accessToken|authorization|pass(?:wd|phrase)|secret)"\s*:\s*")[^"]*(")`)
	urlCredentials      = regexp.MustCompile(`(?i)(https?://)[^/@\s]+@`)
	urlQueryValue       = regexp.MustCompile(`([?&][^=&#\s]+=)[^&#\s]*`)
	// A pairing code can travel in the path of a URL (e.g.
	// https://host/pair/ABCD1234), where no query pattern reaches it.
	// Redact the segment that follows such a path word.
	urlPathSecret = regexp.MustCompile(`(?i)(/(?:pair|pairing|pairing[-_]?code|code|token|secret|key)/)[^/?#\s]+`)
	// A URL in the text, so its path segments can be examined one by one.
	urlInText = regexp.MustCompile(`(?i)https?://[^\s"'<>]+`)
)

// LinkUnreachable reports whether a live T3 environment status says the
// peer cannot be reached. Only "reachable" is known to be good; an empty
// status means the CLI did not say, which is unverifiable rather than
// wrong. The status report's problems, the row verdict and the rendered
// label all use this one predicate so their severities cannot drift.
func LinkUnreachable(status string) bool {
	return status != "" && status != "reachable"
}

// sanitizeT3Status bounds and redacts the environment status the T3 CLI
// reports. The value reaches the JSON report and the detail line, so it is
// untrusted text: credential-shaped or overlong content is replaced rather
// than echoed.
func sanitizeT3Status(status string) string {
	status = redactT3Error(status)
	// An overlong value is replaced rather than truncated: a prefix of a
	// credential is still a leak, and the first 64 characters of a token
	// are exactly the part worth stealing.
	if len(status) > 64 {
		return "[redacted]"
	}
	// A status is a short token. Anything carrying a character a
	// credential could hide behind is not a status.
	for _, r := range status {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' ||
			r == '-' || r == '_' || r == '.' {
			continue
		}
		return "[redacted]"
	}
	return status
}

func redactT3Error(message string) string {
	message = bearerSecretPattern.ReplaceAllString(message, `${1}[redacted]`)
	message = querySecretPattern.ReplaceAllString(message, `${1}[redacted]`)
	message = jsonSecretPattern.ReplaceAllString(message, `${1}[redacted]${2}`)
	message = urlCredentials.ReplaceAllString(message, `${1}[redacted]@`)
	message = urlQueryValue.ReplaceAllString(message, `${1}[redacted]`)
	message = urlPathSecret.ReplaceAllString(message, `${1}[redacted]`)
	message = urlInText.ReplaceAllStringFunc(message, redactURLPath)
	message = strings.TrimSpace(message)
	if len(message) > 256 {
		message = message[:256] + "..."
	}
	return message
}

// redactURLPath redacts a path segment that looks like a credential: a
// long run of mixed letters and digits. A short segment (an id, a
// version, a word) is left alone, because over-redacting would hide the
// context an operator needs.
func redactURLPath(url string) string {
	parts := strings.SplitN(url, "?", 2)
	base := parts[0]
	tail := ""
	if len(parts) > 1 {
		tail = "?" + parts[1]
	}
	segments := strings.Split(base, "/")
	for i, seg := range segments {
		if looksLikeSecretSegment(seg) {
			segments[i] = "[redacted]"
		}
	}
	return strings.Join(segments, "/") + tail
}

// looksLikeSecretSegment reports whether a path segment reads as a
// credential rather than a name: at least 20 characters of letters and
// digits, with both present, and no separator inside.
func looksLikeSecretSegment(seg string) bool {
	if len(seg) < 20 {
		return false
	}
	var digits, letters bool
	for _, r := range seg {
		switch {
		case r >= '0' && r <= '9':
			digits = true
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
			letters = true
		default:
			return false
		}
	}
	return digits && letters
}

// DescribeClientLink formats a client link without exposing its stored record.
func DescribeClientLink(link ClientLinkHealth) string {
	switch link.State {
	case ClientLinkNotLinked:
		return link.Client + " is not linked"
	case ClientLinkMissing:
		return fmt.Sprintf("%s environment is missing from the T3 environment list", link.Client)
	case ClientLinkPresent:
		text := fmt.Sprintf("%s environment is present", link.Client)
		if link.ExpiresAt != "" {
			if link.Expired {
				text += " (expired " + link.ExpiresAt + ")"
			} else {
				text += " (expires " + link.ExpiresAt + ")"
			}
		}
		if link.EnvironmentStatus != "" {
			text += " (status " + link.EnvironmentStatus + ")"
		}
		if link.LastError != "" {
			text += "; lastError: " + link.LastError
		}
		return text
	default:
		text := link.Client + " link status is unknown"
		if link.Detail != "" {
			text += ": " + link.Detail
		}
		return text
	}
}
