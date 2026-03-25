# Zero-Downtime Agent Updates with Automatic Rollback

Pushing a binary update to a remote VPN agent is the easy part. The hard part is what happens when the new binary does not work.

Your WireGuard gateway is running in a branch office 500 kilometers away. You push a new agent version from the dashboard. The agent downloads the binary, verifies the checksum, swaps it in, and restarts. Ten seconds later, the agent crashes. The WireGuard tunnels go down. The branch office is offline. Nobody is on-site to SSH in and fix it.

This is the scenario that Privycs now handles automatically.

---

## The Update Flow

When you click "Update" in the Privycs dashboard, the gateway sends a WebSocket command to the target agent with a download URL, SHA256 checksum, and expected file size. The agent downloads the new binary over HTTPS using the same TLS configuration as the WebSocket connection, verifies the checksum byte-for-byte during download, and verifies the file size after completion.

Before replacing itself, the agent backs up the running binary to a `.previous` file. Then it performs an atomic rename -- the new binary replaces the old one in a single filesystem operation that cannot be interrupted. Finally, the agent creates a timestamp marker file and exits. Systemd, configured with `Restart=always`, starts the new binary within seconds.

The entire process reports progress back to the gateway in real time: downloading, verifying, replacing, restarting. The dashboard shows a progress indicator for each agent being updated.

---

## What Happens When the New Binary Crashes

Every time the agent starts, before it does anything else -- before reading config, before connecting to the gateway, before touching any VPN interface -- it runs a crash detection check.

The check is simple:

1. Does an update marker file exist?
2. Was it written less than two minutes ago?
3. Does a `.previous` backup binary exist?

If all three conditions are true, the agent just crashed after an update. The response is automatic: restore the previous binary, write a rollback indicator, and exit. Systemd restarts the agent with the known-good binary. On this second startup, the agent detects the rollback indicator, connects to the gateway, and reports that the update was rolled back.

The gateway marks the update as failed with a "rollback" state. The admin sees this in the dashboard and knows exactly what happened: the new binary crashed, the agent reverted, and VPN connectivity was restored automatically.

The two-minute window is deliberate. If the agent has been running successfully for more than two minutes, a crash is unlikely to be caused by the update itself. The marker file expires naturally, the `.previous` backup remains as a manual recovery option, and no rollback is triggered.

---

## Health Checks After Update

A successful startup is not the same as a healthy agent. The new binary might start but fail to bring up WireGuard interfaces, or lose its WebSocket connection, or be unable to read its configuration.

After reconnecting to the gateway with the new version, the agent waits 10 seconds for services to stabilize, then runs four health checks:

- **Configuration**: Can the agent read its config file?
- **WebSocket**: Is the gateway connection active?
- **WireGuard**: Are the expected interfaces up?
- **systemd**: Is the agent service in active state?

The results are sent to the gateway as a structured health report. If all checks pass, the agent is marked as "healthy" and the update is complete. If any check fails, the agent is marked as "degraded" -- the update succeeded technically, but something needs attention.

The gateway waits up to 60 seconds for the health report. If none arrives (perhaps the agent is stuck in a boot loop that the rollback catches), the update is marked as "completed without health check" -- a warning state that prompts investigation.

---

## Bulk Updates

The same mechanism works for bulk updates. One click triggers updates for all agents running outdated versions. Each agent downloads, verifies, and restarts independently. The dashboard shows real-time progress for each agent, and the rollback mechanism protects each one individually.

An agent that fails to update does not affect the others. If three out of ten agents roll back, the admin can investigate those three while the other seven run the new version successfully.

---

## API Error Consistency

This release also standardizes every API error response across all 300+ gateway endpoints to a single JSON format:

```json
{
  "success": false,
  "message": "Human-readable description",
  "error": "technical detail"
}
```

Previously, different endpoints returned errors in different formats -- plain text, various JSON structures, or raw HTML. Client applications had to handle multiple error shapes. Now every endpoint uses the same `respondWithError()` helper, which also ensures proper CORS headers on error responses.

---

## Performance Profile Alignment

A smaller but important fix: when you set a performance profile (small, medium, or large scale), the sysctl kernel parameters like `fs.file-max` are applied immediately. But the systemd `LimitNOFILE` for the Privycs services was stuck at a hardcoded 65535, regardless of the profile.

Now, on every agent startup, the current `fs.file-max` value is read from the kernel and propagated to systemd via service drop-in overrides. If you set a large-scale profile with 2 million file handles, the agent and gateway services get matching limits. The install script also reads the system value instead of hardcoding 65535.

---

## The Principle

These three changes -- rollback, health checks, and error consistency -- share a common principle: systems should recover from problems without human intervention, and when they cannot, they should tell you exactly what happened.

A VPN platform that crashes and stays crashed is a liability. A VPN platform that crashes, reverts, reconnects, and tells you about it is infrastructure you can trust.
