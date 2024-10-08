package policy

import "sort"

// AgentAction models a single tool invocation from an agent runtime.
type AgentAction struct {
	Tool  string `json:"tool"`
	Actor string `json:"actor,omitempty"`
}

// PolicyRule is intentionally JSON-friendly (string literals only).
type PolicyRule struct {
	Priority int    `json:"priority"`
	Tool     string `json:"tool,omitempty"`
	Actor    string `json:"actor,omitempty"`
	Decision string `json:"decision"`
}

func matches(rule PolicyRule, action AgentAction) bool {
	if rule.Tool != "" && rule.Tool != action.Tool {
		return false
	}
	if rule.Actor != "" && rule.Actor != action.Actor {
		return false
	}
	return true
}

// Evaluate returns the first matching decision using descending priority.
func Evaluate(action AgentAction, rules []PolicyRule) string {
	sorted := append([]PolicyRule(nil), rules...)
	sort.SliceStable(sorted, func(i, j int) bool {
		return sorted[i].Priority > sorted[j].Priority
	})

	for _, rule := range sorted {
		if matches(rule, action) {
			return rule.Decision
		}
	}

	return "review"
}
