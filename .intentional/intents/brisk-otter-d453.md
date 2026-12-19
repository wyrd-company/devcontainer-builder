---
dcb: major
dcb-docs: patch
---

Dockerfile parsing rejects unknown flags on `ARG` and `STOPSIGNAL` that older versions ignored. Remove the offending flags before building with dcb.
