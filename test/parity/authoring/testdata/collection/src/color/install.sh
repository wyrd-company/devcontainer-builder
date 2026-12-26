#!/bin/sh
set -e
printf '#!/bin/sh\necho "color is %s, bright is %s"\n' "$FAVORITE" "$BRIGHT" > "/usr/local/bin/color-$FAVORITE"
chmod 755 "/usr/local/bin/color-$FAVORITE"
