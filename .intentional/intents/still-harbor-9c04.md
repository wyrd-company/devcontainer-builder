---
dcb: major
---

Reading the tags of a Feature from a registry on `localhost` now uses plain HTTP, as reading its manifests already did. A registry that serves only HTTPS there no longer answers `dcb outdated` and `dcb features info tags`, or `PublishedTags` and `PublishedTagValue` in `pkg/oci`. Refer to it by another host name.
