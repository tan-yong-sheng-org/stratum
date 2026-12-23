package clientcheck

import (
	"errors"
	"fmt"
	"strings"
)

// Exit codes a failed client preflight maps to. They are the contract an
// operator or a wrapper script reads: each names a different fix, so none
// of them may collapse into the generic exit 1.
//
//	20  target unreachable  - the checks did not run; this is never a pass
//	21  binary missing      - a declared binary is not on PATH
//	22  version/protocol    - the binary is there but too old or incompatible
//	23  wrong pairing mode  - the host is not set up the way pairing needs
//	24  no link             - the client has no link to evaluate
const (
	CodeUnreachable   = 20
	CodeMissingBinary = 21
	CodeIncompatible  = 22
	CodeWrongMode     = 23
	CodeNoLink        = 24
)

// Error is a blocking preflight outcome carrying its exit code.
type Error struct {
	Code   int
	Client string
	Detail string
}

func (e *Error) Error() string {
	return fmt.Sprintf("client %q preflight: %s", e.Client, e.Detail)
}

// ExitCode returns the code an error maps to, and false when it is not a
// preflight error.
func ExitCode(err error) (int, bool) {
	var pe *Error
	if errors.As(err, &pe) {
		return pe.Code, true
	}
	return 0, false
}

// CodeForKind maps a check kind to the exit code its failure carries.
func CodeForKind(kind string) int {
	switch kind {
	case "binary":
		return CodeMissingBinary
	case "min_version":
		return CodeIncompatible
	}
	return CodeWrongMode
}

// CodeForFinding maps one finding to the exit code its failure carries.
// A probe's declared failure class decides; the other kinds map by kind.
func CodeForFinding(f Finding) int {
	if f.Kind == "probe" {
		switch f.Failure {
		case FailureIncompatible:
			return CodeIncompatible
		case FailureNoLink:
			return CodeNoLink
		default:
			return CodeWrongMode
		}
	}
	return CodeForKind(f.Kind)
}

// Unreachable builds the error for a target the checks could not reach.
func Unreachable(client string, cause error) *Error {
	return &Error{Code: CodeUnreachable, Client: client,
		Detail: "target unreachable, checks did not run: " + cause.Error()}
}

// FromFindings returns an Error for the blocking failures in findings, or
// nil. With several failures the first one's kind decides the code; the
// detail names every failure so one run says everything that is wrong.
func FromFindings(client string, findings []Finding) error {
	var details []string
	code := 0
	for _, f := range findings {
		if f.OK || !f.Blocking() {
			continue
		}
		if code == 0 {
			code = CodeForFinding(f)
		}
		details = append(details, f.ID+": "+f.Detail)
	}
	if code == 0 {
		return nil
	}
	return &Error{Code: code, Client: client, Detail: strings.Join(details, "; ")}
}
