package apply

import (
	"fmt"
	"strings"

	"github.com/tan-yong-sheng/stratum/internal/clientcheck"
	"github.com/tan-yong-sheng/stratum/internal/config"
)

// checkClientPreflight runs the checks a client declares and reports
// each one. A blocking failure is returned as an error naming every
// failure, so one run says what is wrong instead of stopping at the
// first; a warning is printed and the link continues.
//
// It runs before pushClient, so a client whose binary is missing or too
// old is refused before anything is written on the target and before the
// link script can spend a pairing code.
func checkClientPreflight(c *config.ClientPlugin) error {
	findings := clientcheck.Check(c)
	if len(findings) == 0 {
		return nil
	}
	var blocked []string
	for _, f := range findings {
		state := "ok"
		if !f.OK {
			state = "FAIL"
			if f.Blocking() {
				blocked = append(blocked, f.ID+": "+f.Detail)
			}
		}
		fmt.Printf("[preflight] %s %s: %s\n", state, f.ID, f.Detail)
	}
	if len(blocked) > 0 {
		return fmt.Errorf("%s", strings.Join(blocked, "; "))
	}
	return nil
}
