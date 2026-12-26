#!/bin/bash
set -e
source dev-container-features-test-lib
check "options" echo "$FAVORITE $BRIGHT, default $FAVORITE__DEFAULT $BRIGHT__DEFAULT"
check "other values" bash -c "color-$FAVORITE | grep 'bright is $BRIGHT'"
check "default values" bash -c "color-$FAVORITE__DEFAULT | grep 'bright is $BRIGHT__DEFAULT'"
reportResults
