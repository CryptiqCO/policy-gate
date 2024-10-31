# policy-gate

Go library and CLI for evaluating lightweight **allow / deny / review** rules on `{tool, actor}` agent actions—useful for gating cryptographic automation safely.

## Try the CLI

From the repository root, run the evaluator against bundled fixtures:

```sh
go run ./cmd/policygate fixtures/baseline-policy.json fixtures/sample-action.json
```

The command prints the decision (`allow`, `deny`, or `review`) on stdout.

## Test the module

```sh
go test ./...
```

## Library sketch

```go
package main

import "github.com/CrypticCO/policy-gate/policy"

func main() {
	rules := []policy.PolicyRule{
		{Priority: 10, Tool: "filesystem:delete", Decision: "deny"},
	}
	decision := policy.Evaluate(policy.AgentAction{Tool: "filesystem:delete"}, rules)
	_ = decision
}
```
## Module path

The published import path is `github.com/CrypticCO/policy-gate/policy` for library code and `github.com/CrypticCO/policy-gate/cmd/policygate` for the CLI main package.
