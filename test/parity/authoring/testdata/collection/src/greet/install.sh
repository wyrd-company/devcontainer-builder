#!/bin/sh
set -e
printf '#!/bin/sh\necho "%s, $(whoami)"\n' "$GREETING" > /usr/local/bin/greet
chmod 755 /usr/local/bin/greet
