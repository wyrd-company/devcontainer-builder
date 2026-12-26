#!/bin/bash
set -e
source dev-container-features-test-lib
check "green" bash -c "color-green | grep 'color is green, bright is true'"
reportResults
