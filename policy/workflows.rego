package main

import rego.v1

# Require explicit top-level permissions (least privilege).
deny contains msg if {
	not input.permissions
	msg := "GitHub workflow must declare explicit top-level 'permissions'"
}

# Deny write-all permissions.
deny contains msg if {
	input.permissions == "write-all"
	msg := "GitHub workflow must not use 'permissions: write-all'"
}

# Require timeout-minutes on every job to prevent stuck runners.
deny contains msg if {
	some job_name, job in input.jobs
	not job["timeout-minutes"]
	msg := sprintf("Job '%s' must define 'timeout-minutes'", [job_name])
}
