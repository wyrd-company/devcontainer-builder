#!/bin/bash
set -e
source dev-container-features-test-lib
check "greeting" greet
reportResults
