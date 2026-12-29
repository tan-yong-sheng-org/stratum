package webui

// The screens read the fleet over JSON: the home screen, the apps list, the
// machine list, one machine, and the sessions list.
//
// The inventory behind them is asked once and reused for a short while, so
// paging through the screens does not ask every provider on every click.

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/tan-yong-sheng/stratum/internal/config"
	"github.com/tan-yong-sheng/stratum/internal/status"
)

// snapshot reloads the config and returns it with the current list of
// machines. The config is reloaded on every read, so a fleet the operator
// just edited on disk is the fleet the next click sees.
func (s *Server) snapshot() (*config.Doc, *status.Report, error) {
	doc, err := config.Load(s.dir)
	if err != nil {
		return nil, nil, err
	}
	inv, err := s.inventory(doc)
	if err != nil {
		return nil, nil, err
	}
	return doc, inv, nil
}

// inventory asks the hosting providers once and reuses the answer for a
// short while.
//
// The cached answer belongs to one config. When the config changes, the
// fingerprint changes with it, and the fleet is asked again.
func (s *Server) inventory(doc *config.Doc) (*status.Report, error) {
	key := inventoryKey(doc)
	if inv := s.cachedInventory(key); inv != nil {
		return inv, nil
	}
	// One fetch at a time. Two requests that miss the cache must not both
	// ask the providers, and the second one can use what the first one
	// fetched.
	s.invMu.Lock()
	defer s.invMu.Unlock()
	if inv := s.cachedInventory(key); inv != nil {
		return inv, nil
	}
	inv, err := status.Inventory(doc, "")
	if err != nil {
		return nil, err
	}
	s.mu.Lock()
	s.inv = inv
	s.invKey = key
	s.invAt = time.Now()
	s.mu.Unlock()
	return inv, nil
}

// cachedInventory returns the report when it is still fresh and still
// belongs to this config.
func (s *Server) cachedInventory(key string) *status.Report {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.inv == nil || s.invKey != key || time.Since(s.invAt) >= inventoryTTL {
		return nil
	}
	return s.inv
}

// inventoryKey is a fingerprint of the fleet the inventory is built from.
//
// It covers the machines and the components they carry, because both decide
// what the report says. A fingerprint that cannot be built is empty, and an
// empty fingerprint never matches a cached report, so the fleet is simply
// asked again.
func inventoryKey(doc *config.Doc) string {
	raw, err := json.Marshal(struct {
		Config     *config.Config
		Components map[string]*config.Component
		Origins    map[string]*config.OriginPlugin
	}{doc.Config, doc.Components, doc.Origins})
	if err != nil {
		return ""
	}
	return hashBytes(raw)
}

// sessionCounts says how many live sessions each machine has.
func (s *Server) sessionCounts() (map[string]int, error) {
	counts := map[string]int{}
	list, err := s.sess.list()
	if err != nil {
		return nil, err
	}
	for _, sess := range list {
		counts[sess.Machine]++
	}
	return counts, nil
}

func (s *Server) apiHome(w http.ResponseWriter, r *http.Request) {
	doc, inv, err := s.snapshot()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	list, err := s.sess.list()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, homePayload(doc, inv, list))
}

func (s *Server) apiApps(w http.ResponseWriter, r *http.Request) {
	doc, err := config.Load(s.dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, appsPayload(doc))
}

func (s *Server) apiMachines(w http.ResponseWriter, r *http.Request) {
	doc, inv, err := s.snapshot()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	counts, err := s.sessionCounts()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, machinesPayload(doc, inv, counts))
}

func (s *Server) apiMachine(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	doc, inv, err := s.snapshot()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	live, err := status.Live(doc, name)
	if err != nil {
		// The probe could not run at all. The list fact still stands and
		// the machine page shows it with the probe marked as not run.
		detail, ok := machineDetail(inv, nil, name)
		if !ok {
			writeError(w, http.StatusNotFound, "no machine named "+name+" in this fleet")
			return
		}
		fillMachine(&detail, doc, s.dir, name)
		writeJSON(w, detail)
		return
	}
	detail, ok := machineDetail(inv, live, name)
	if !ok {
		writeError(w, http.StatusNotFound, "no machine named "+name+" in this fleet")
		return
	}
	fillMachine(&detail, doc, s.dir, name)
	writeJSON(w, detail)
}

// fillMachine adds the plan, the checks and the next step to one machine.
func fillMachine(d *MachineDetail, doc *config.Doc, dir, name string) {
	d.Plan = planItems(doc, name)
	d.Doctor = doctorItems(dir, name)
	d.Next = machineNext(*d)
}

func (s *Server) apiSessions(w http.ResponseWriter, r *http.Request) {
	doc, err := config.Load(s.dir)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	// The picker marks machines that do not answer, so the operator finds
	// out before starting a session rather than after.
	inv, err := s.inventory(doc)
	if err != nil {
		inv = nil
	}
	list, err := s.sess.list()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, sessionsPayload(doc, inv, list))
}
