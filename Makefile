# The UI-only FreeHand kit.
#
#   make test     Go tests against the SDK of the PiG checkout in use
#   make validate check the demo Piglet resolves
#
# Variables:
#   PIG_SDK_DIR      SDK directory to test against (default: the running pig's)
#   PIG_SOURCE_ROOT  PiG source checkout to test against instead
#   PIG              pig executable (default: pig)

SHELL := /bin/sh
PIG ?= pig

.PHONY: test validate

test:
	@scripts/test.sh

validate:
	@for f in freehand-ui.yaml freehand-ui-minimal.yaml; do $(PIG) piglet validate ./$$f; done
