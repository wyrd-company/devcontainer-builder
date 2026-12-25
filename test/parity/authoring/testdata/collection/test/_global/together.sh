#!/bin/bash
set -e
source dev-container-features-test-lib
check "together" bash -c "color-gold && greet"
reportResults
