package main

import (
	"encoding/json"
	"fmt"
	"os"

	"github.com/CrypticCO/policy-gate/policy"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: policygate <policy.json> <action.json>")
		os.Exit(1)
	}

	policyBytes, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}
	actionBytes, err := os.ReadFile(os.Args[2])
	if err != nil {
		panic(err)
	}

	var rules []policy.PolicyRule
	if err := json.Unmarshal(policyBytes, &rules); err != nil {
		panic(err)
	}
	var action policy.AgentAction
	if err := json.Unmarshal(actionBytes, &action); err != nil {
		panic(err)
	}

	fmt.Println(policy.Evaluate(action, rules))
}
