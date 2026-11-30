---
dcb: patch
---

Send a `seccomp=<file>` security option's profile JSON to Docker, as `docker run` does, instead of the path, which Docker rejected when the container started.
