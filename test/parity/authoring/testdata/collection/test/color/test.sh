#!/bin/bash
set -e
source dev-container-features-test-lib
check "default color" bash -c "color-red | grep 'color is red, bright is false'"
check "user" whoami
reportResults
