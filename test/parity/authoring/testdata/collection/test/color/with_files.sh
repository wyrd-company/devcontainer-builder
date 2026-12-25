#!/bin/bash
set -e
source dev-container-features-test-lib
check "image file" cat /from-build.txt
check "both Features" bash -c "color-red && greet | grep 'hello, sample'"
check "lifecycle command" cat created.txt
checkMultiple "two of three" 2 "true" "false" "true"
reportResults
