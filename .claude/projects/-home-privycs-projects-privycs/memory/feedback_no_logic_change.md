---
name: No logic changes without asking
description: Never change business logic or remove features from queries/APIs without explicit user approval
type: feedback
---

Do not change what data is included in API responses or dashboard metrics without asking first.
**Why:** User explicitly wanted VPN exit points counted in connected clients stats. I removed them without asking and was corrected.
**How to apply:** When a metric seems wrong, fix the calculation method (e.g., use historical timeseries instead of current constant), but do not remove categories of data from the result. Always ask before changing what is counted.
