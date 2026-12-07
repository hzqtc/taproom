package brew

import "log"

// fetchServices runs `brew services list --json` and returns a map of formula
// name to its current service status (e.g. "started", "none", "stopped").
func fetchServices(resultCh chan map[string]string) {
	services := make(map[string]string)
	defer func() {
		resultCh <- services
	}()

	out, err := runBrewNoAutoUpdate("services", "list", "--json")
	if err != nil {
		log.Printf("failed to list brew services: %v", err)
		return
	}

	var list []brewServiceInfo
	if err := parseJson(out, &list); err != nil {
		log.Printf("failed to parse brew services json: %v", err)
		return
	}

	for _, svc := range list {
		if svc.Name != "" {
			services[svc.Name] = svc.Status
		}
	}
}
