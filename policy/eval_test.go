package policy_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/CrypticCO/policy-gate/policy"
)

func TestPrioritySpecificity(t *testing.T) {
	rules := []policy.PolicyRule{
		{Priority: 1, Tool: "deploy", Decision: "review"},
		{Priority: 10, Tool: "deploy", Actor: "release-bot", Decision: "allow"},
	}

	got := policy.Evaluate(policy.AgentAction{Tool: "deploy", Actor: "release-bot"}, rules)
	if got != "allow" {
		t.Fatalf("expected allow, got %s", got)
	}
}

func TestDenyBeatsBroadAllow(t *testing.T) {
	rules := []policy.PolicyRule{
		{Priority: 10, Tool: "filesystem:delete", Decision: "deny"},
		{Priority: 1, Decision: "allow"},
	}

	got := policy.Evaluate(policy.AgentAction{Tool: "filesystem:delete"}, rules)
	if got != "deny" {
		t.Fatalf("expected deny, got %s", got)
	}
}

func TestDefaultsToReview(t *testing.T) {
	if got := policy.Evaluate(policy.AgentAction{Tool: "unknown"}, nil); got != "review" {
		t.Fatalf("expected review, got %s", got)
	}
}

func TestBaselineFixtureDeniesDestructiveTool(t *testing.T) {
	policyBytes, err := os.ReadFile("../fixtures/baseline-policy.json")
	if err != nil {
		t.Fatal(err)
	}
	var rules []policy.PolicyRule
	if err := json.Unmarshal(policyBytes, &rules); err != nil {
		t.Fatal(err)
	}
	got := policy.Evaluate(policy.AgentAction{Tool: "filesystem:delete", Actor: "cleanup-agent"}, rules)
	if got != "deny" {
		t.Fatalf("expected deny, got %s", got)
	}
}
