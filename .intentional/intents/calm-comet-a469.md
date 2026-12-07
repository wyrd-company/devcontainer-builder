---
dcb: major
---

BuildKit rejects DSA private-key files passed with `--ssh`. Register a replacement key such as Ed25519 with the SSH server, then point `--ssh` to the new private-key file.
