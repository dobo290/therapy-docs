#!/bin/sh
# Fails when go.mod or go.sum would change after go mod tidy. The Forge CI
# checks out a copy without .git, so compare copies instead of using git diff.
set -eu
cp go.mod /tmp/tidy-go.mod
had_sum=0
if [ -f go.sum ]; then
	cp go.sum /tmp/tidy-go.sum
	had_sum=1
fi
go mod tidy
cmp /tmp/tidy-go.mod go.mod
if [ "$had_sum" = 1 ]; then
	cmp /tmp/tidy-go.sum go.sum
else
	test ! -f go.sum
fi
go mod verify
