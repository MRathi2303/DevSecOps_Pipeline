package main

import rego.v1

deny contains msg if {
	some i
	input[i].Cmd == "from"
	val := input[i].Value[0]
	endswith(val, ":latest")
	msg := sprintf("Dockerfile must not use ':latest' base image: %s", [val])
}

deny contains msg if {
	some i
	input[i].Cmd == "user"
	user := lower(input[i].Value[0])
	user in {"root", "0", "0:0"}
	msg := sprintf("Dockerfile must not run as root user: %s", [user])
}

deny contains msg if {
	not has_user
	msg := "Dockerfile must set an explicit USER instruction"
}

has_user if {
	some i
	input[i].Cmd == "user"
}

deny contains msg if {
	some i
	input[i].Cmd == "add"
	msg := "Dockerfile should use COPY instead of ADD"
}

