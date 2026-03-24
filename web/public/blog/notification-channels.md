# Four Ways to Know When Something Goes Wrong: Pushover, Telegram, Webhook, and Email

Your VPN platform is running. Tunnels are up. Peers are connected. Everything looks fine -- until a server drops off the network at 3 AM and nobody notices for four hours because the single notification channel you configured was an email that got buried under 200 other messages.

One channel is not enough. Different events need different destinations. A security breach needs to wake someone up immediately. A certificate expiring in 30 days can wait for the morning digest. A failed login attempt should feed your SIEM, not your phone.

Privycs now supports four independent notification channels, each with per-category routing, so you can direct events exactly where they need to go.

---

## The Four Channels

### Pushover: Mobile Push, Instant Delivery

Pushover is a paid service (one-time purchase per platform) that delivers push notifications to iOS and Android devices. It is purpose-built for alerting: messages arrive in under a second, the app uses minimal battery, and it supports priority levels including an emergency mode that repeats until acknowledged.

Use Pushover when you need a dedicated alerting app on your phone that will not get lost in the noise of your messaging platform. It is especially good for on-call scenarios where you need guaranteed delivery with sound and vibration.

### Telegram: Free, Flexible, Works Everywhere

Telegram bots are free to create, free to use, and work behind corporate firewalls (Telegram traffic uses HTTPS on port 443). You can send notifications to a private chat for personal alerts, or to a group chat so your entire operations team sees them.

Setting up a Telegram bot takes about three minutes:

1. Open Telegram, search for **@BotFather**, and send `/newbot`.
2. Follow the prompts. BotFather gives you a bot token -- a string like `123456789:ABCdefGHIjklMNOpqrsTUVwxyz`.
3. Start a conversation with your new bot and send any message. This initializes the chat.
4. Find your chat ID by opening `https://api.telegram.org/bot<TOKEN>/getUpdates` in a browser. The `chat.id` field is what you need.
5. Enter the token and chat ID in Privycs under **User Settings > Notifications > Telegram**.
6. Click **Validate Token** to confirm the token is valid, then **Send Test Message** to verify end-to-end delivery.

For team notifications, add the bot to a Telegram group. The chat ID for groups is a negative number -- the same `getUpdates` method reveals it.

### Webhook: Universal Integration

The webhook channel sends an HTTP POST with a JSON payload to any URL you configure. This is the most flexible option because the receiving end can be anything: a Slack incoming webhook, a Discord channel webhook, a PagerDuty integration endpoint, an OpsGenie alert API, a custom SIEM ingestion endpoint, or a script on your own server.

Every webhook delivery includes these fields:

```json
{
  "event": "agent_disconnected",
  "severity": "warning",
  "title": "Agent Offline: gateway-prod-01",
  "message": "Agent gateway-prod-01 has been unreachable for 5 minutes.",
  "category": "server_status",
  "timestamp": "2026-03-24T14:32:00Z",
  "metadata": {
    "agent_id": "a1b2c3d4-e5f6-7890-abcd-ef1234567890",
    "agent_name": "gateway-prod-01",
    "last_seen": "2026-03-24T14:27:00Z"
  }
}
```

The `metadata` object varies by event type. A `certificate_expiry` event includes the certificate name and expiration date. A `security_alerts` event includes the source IP and failure reason. The `severity` field maps cleanly to PagerDuty urgency levels or Slack message colors.

#### HMAC Signing

When you configure a webhook secret, Privycs computes an HMAC-SHA256 signature over the raw request body and includes it in the `X-Privycs-Signature-256` header. The value looks like `sha256=5d41402abc4b2a76b9719d911017c592`. Your receiving server should verify this signature before processing the payload to ensure the request actually came from Privycs.

Verification in Python:

```python
import hmac
import hashlib

def verify_signature(payload_body: bytes, secret: str, signature_header: str) -> bool:
    expected = "sha256=" + hmac.new(
        secret.encode("utf-8"),
        payload_body,
        hashlib.sha256
    ).hexdigest()
    return hmac.compare_digest(expected, signature_header)
```

Verification in Node.js:

```javascript
const crypto = require("crypto");

function verifySignature(payloadBody, secret, signatureHeader) {
  const expected =
    "sha256=" +
    crypto.createHmac("sha256", secret).update(payloadBody).digest("hex");
  return crypto.timingSafeEqual(
    Buffer.from(expected),
    Buffer.from(signatureHeader)
  );
}
```

Without a secret configured, the header is omitted and payloads are sent unsigned.

### Email: The Compliance Channel

Email is the oldest notification mechanism and still the most appropriate for certain use cases. Compliance auditors expect email records. Weekly digest summaries make sense as email. Certificate expiration warnings that need to be forwarded to a team distribution list belong in email.

Email notifications use the SMTP configuration from **Settings > Email** in the admin panel. Once SMTP is working, the Email channel appears in the notification settings with the same per-category toggles as the other channels.

---

## Per-Category Routing

Every channel supports six notification categories:

| Category | Events |
|----------|--------|
| **security_alerts** | Failed logins, brute-force detection, unauthorized access |
| **server_status** | Agent connect/disconnect, service health changes |
| **vpn_changes** | Interface and peer additions, deletions, modifications |
| **maintenance** | System updates, scheduled tasks, backup events |
| **health_alerts** | Resource threshold breaches (CPU, memory, disk) |
| **certificate_expiry** | TLS and VPN certificates approaching expiration |

You can enable different categories on different channels. A practical configuration might look like this:

- **Pushover**: security_alerts, health_alerts (things that need to wake you up)
- **Telegram group**: server_status, vpn_changes (team situational awareness)
- **Webhook to PagerDuty**: security_alerts, health_alerts (incident management)
- **Email**: certificate_expiry, maintenance (things that can wait)

This way a security alert triggers your phone and PagerDuty simultaneously, while a certificate expiring in 30 days sends a calm email. No alert fatigue. No missed emergencies.

---

## Critical Event Override

Some events are too important to be silenced by a category toggle. If a critical security breach is detected or a total service failure occurs, Privycs delivers the notification to all enabled channels regardless of whether the relevant category is toggled on.

The logic is simple: if you enabled a channel at all, you have told Privycs that it is a valid way to reach you. Critical events respect that decision. You can still disable an entire channel with the master toggle if you truly do not want any notifications through it, but you cannot accidentally filter out a critical alert by disabling the wrong category.

---

## Putting It All Together

The notification system is designed around a principle: the person who runs the VPN should decide how they want to be told about problems, not the platform. Some people live in Telegram. Some have PagerDuty wired into their entire incident response process. Some still check email first thing in the morning.

All four channels are configured at **User Settings > Notifications**. Each channel has its own section with credentials, a master toggle, category checkboxes, and a test button. Configuration is per-user, so different administrators can route notifications differently based on their role and preferences.

The API supports full programmatic configuration as well. Every setting available in the UI is exposed through REST endpoints under `/api/v1/user/notifications/telegram` and `/api/v1/user/notifications/webhook`. See the [API documentation](/docs/api-system) for curl examples and payload schemas.
