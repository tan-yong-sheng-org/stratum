package config

import "fmt"

// The mcp_* templates are a set: they only mean something for an agent
// that declares the mcp capability, and add/remove are a pair. Login and
// list hang off add, because both act on a server the agent was given.
//
// An agent may offer either form of add - a URL server or a stdio
// command - so either one counts as the add that the rest hang off. The
// rules are the same for both forms: a component that registers a server
// has to be able to take it back out and to read it back to stay
// idempotent.
func validateAgentMCPTemplates(at string, a *AgentContract) []Problem {
	var problems []Problem
	hasAdd := a.MCPAdd != "" || a.MCPAddCommand != ""
	mcpTemplates := hasAdd || a.MCPRemove != "" || a.MCPLogin != "" || a.MCPList != ""
	if mcpTemplates && !a.HasCapability(CapabilityMCP) {
		problems = append(problems, Problem{at,
			fmt.Sprintf("agent declares mcp_* templates but not the %q capability", CapabilityMCP)})
	}
	if hasAdd && a.MCPRemove == "" {
		problems = append(problems, Problem{at,
			"agent has an mcp_add or mcp_add_command template but no mcp_remove: a component could not take its own entry back out"})
	}
	if hasAdd && a.MCPList == "" {
		problems = append(problems, Problem{at,
			"agent has an mcp_add or mcp_add_command template but no mcp_list: a component could not read the entry back to stay idempotent"})
	}
	if a.MCPRemove != "" && !hasAdd {
		problems = append(problems, Problem{at,
			"agent has mcp_remove but no mcp_add or mcp_add_command template: nothing would ever create the entry to remove"})
	}
	if (a.MCPLogin != "" || a.MCPList != "") && !hasAdd {
		problems = append(problems, Problem{at,
			"agent has mcp_login or mcp_list but no mcp_add or mcp_add_command: both act on a server the agent was given"})
	}
	return problems
}
