# Design

Policies are evaluated highest `priority` first. Empty `tool` / `actor` fields act as wildcards so blanket rules can coexist with narrowly scoped overrides.

The CLI intentionally accepts only literal JSON so policies remain diff-friendly in GitOps workflows.
