# Zero Trust Starts at the Device: How Posture Checks Keep Your Network Honest

A valid username and password used to be enough. Then we added MFA. Then we added network segmentation. And still, breaches kept happening.

The missing piece was never the user's identity. It was the device they were sitting at.

A perfectly authenticated user on a compromised laptop is still a threat. Zero Trust means verifying not just who is connecting, but what they are connecting with -- every single time.

---

## What Is Device Posture, and Why Should You Care?

Device posture is the security state of the endpoint connecting to your network. Think of it as a health check for the device itself:

- Is the firewall turned on?
- Is the disk encrypted?
- Is the operating system up to date?
- Is antivirus software running and current?
- Are there prohibited applications installed?

If any of these checks fail, the device might be compromised, misconfigured, or simply out of compliance. Allowing it full network access is a risk you do not need to take.

Privycs performs these checks automatically when a device connects -- and continuously while it stays connected.

---

## What Privycs Checks

### Firewall Status

A device without an active firewall is an open door. Privycs verifies that the host firewall is enabled and active:

- **Windows:** Windows Defender Firewall status across all profiles (Domain, Private, Public)
- **macOS:** Application Firewall (ALF) status
- **Linux:** iptables/nftables rule presence

If the firewall is off, you know about it before the device touches your internal resources.

### Disk Encryption

An unencrypted laptop is a data breach waiting to happen. One stolen device, one lost backpack, and your company's data is exposed.

Privycs checks for:

- **Windows:** BitLocker encryption status on system drives
- **macOS:** FileVault encryption state
- **Linux:** LUKS encryption on root partitions

No encryption? The device does not get full access. Period.

### Antivirus and Endpoint Protection

Running without endpoint protection in 2026 is negligent. Privycs verifies:

- Whether antivirus software is installed and running
- Whether virus definitions are up to date
- Whether real-time protection is active

This is not about trusting a specific vendor. It is about ensuring baseline protection exists.

### Operating System Version

Old operating systems carry old vulnerabilities. Privycs tracks the OS version and patch level:

- Major and minor version numbers
- Build identifiers
- Comparison against your defined minimum requirements

You set the threshold. Privycs enforces it.

### Software Inventory

Beyond the basics, Privycs can check for the presence (or absence) of specific software:

- Required software that must be installed (your MDM agent, your endpoint protection suite)
- Prohibited software that should not be present (unauthorized remote access tools, known-risky applications)
- Version requirements for critical applications

---

## Enforcement: What Happens When a Device Fails

Detection without enforcement is just a dashboard. Privycs gives you three enforcement levels, configurable per check and per policy:

### Warn

The device is allowed to connect, but a notification is sent to administrators. The user may see a warning in their client. This is your gentle nudge -- useful during rollouts when you want visibility before enforcement.

**Use this when:**
- You are deploying posture checks for the first time and need to measure compliance
- The check is important but not critical (e.g., antivirus definitions are 24 hours old)
- You want to give users time to remediate before blocking

### Block

The device is denied VPN access entirely. The user sees a clear message explaining which check failed and what they need to fix. No exceptions, no grace period.

**Use this when:**
- Disk encryption is off on a device with access to sensitive data
- The operating system is critically out of date (known exploited vulnerabilities)
- Required security software has been uninstalled
- The device is clearly non-compliant with your security policy

### Quarantine

The device is allowed to connect, but with restricted access. It can reach remediation resources (your IT help desk, software update servers, your MDM enrollment page) but nothing else.

**Use this when:**
- A device needs to download updates to become compliant
- You want to help users fix issues without cutting them off completely
- The risk is moderate and temporary (e.g., antivirus update is pending)

---

## The Compliance Dashboard

All of this data flows into a centralized compliance dashboard that answers the questions your security team actually asks:

### Fleet Overview

At a glance, see how many devices are compliant, how many have warnings, and how many are blocked. Drill down by operating system, department, or location.

### Trend Analysis

Are things getting better or worse? Track compliance rates over time. See if that new encryption policy you rolled out last month is actually being adopted.

### Individual Device Detail

Click on any device to see its full posture report:
- Every check that was run
- The result of each check
- When the check was last performed
- Historical compliance state

### Policy Violations

A dedicated view for devices that are actively failing checks. Sort by severity, filter by check type, and export reports for compliance audits.

---

## How It Works Under the Hood

### Collection

When a device connects to Privycs, the Privycs Connect client gathers posture data from the operating system. This is not a scan -- it is a set of targeted API calls to the OS:

- WMI queries on Windows
- System profiler commands on macOS
- Procfs and sysfs reads on Linux

The data is collected in seconds and sent to the Privycs server as part of the connection handshake.

### Evaluation

The server evaluates the posture data against your configured policies. Each check produces a result (pass, warn, fail) and an enforcement action.

### Enforcement

Based on the evaluation:
- Firewall rules are adjusted to allow, block, or restrict the device
- The user and administrators are notified
- The compliance dashboard updates in real time
- Audit logs record the decision

### Continuous Monitoring

Posture is not a one-time check. The Privycs agent periodically re-evaluates device state and sends updates. If a user disables their firewall after connecting, Privycs detects it and applies the appropriate enforcement action.

---

## Real-World Deployment Scenarios

### Scenario 1: The BYOD Challenge

Your company allows personal devices. You cannot mandate specific software, but you can require baseline security:

- **Firewall:** Must be enabled (block if off)
- **Disk encryption:** Must be enabled (block if off)
- **OS version:** Must be within two major versions (warn if old)
- **Antivirus:** Recommended but not enforced (warn if missing)

Result: Personal devices get access, but only if they meet your minimum bar. No surprises.

### Scenario 2: The Regulated Industry

You are in healthcare or finance. Compliance is not optional:

- **Firewall:** Must be enabled (block if off)
- **Disk encryption:** Must be enabled (block if off)
- **Antivirus:** Must be installed and current (block if missing)
- **OS version:** Must be current patch level (quarantine if behind)
- **Required software:** MDM agent must be present (block if missing)

Result: Every device on your network is provably compliant. Auditors love you.

### Scenario 3: The Gradual Rollout

You are introducing posture checks to an organization that has never had them:

- **Week 1-2:** All checks set to warn. Measure baseline compliance.
- **Week 3-4:** Encryption and firewall moved to block. Give users guidance.
- **Week 5+:** Full enforcement on all checks. Quarantine for remediation.

Result: Smooth adoption without locking everyone out on day one.

---

## Why This Matters More Than You Think

The average cost of a data breach in 2025 was over four million dollars. A significant percentage of those breaches involved compromised endpoints -- devices that were unpatched, unencrypted, or unprotected.

Device posture checks are not a nice-to-have. They are the difference between "we verified the user" and "we verified the user AND their device."

Zero Trust is not a product. It is a principle. And that principle starts with knowing the security state of every device on your network, in real time, without exceptions.

Privycs makes that possible without a fleet of agents, a separate MDM platform, or a six-month integration project. It is built into the VPN connection itself.

Connect. Check. Enforce. Continuously.

---

## Getting Started

1. Deploy the Privycs Connect client to your endpoints
2. Define your posture policies in the Privycs dashboard
3. Start with warn-only enforcement to measure your baseline
4. Review the compliance dashboard and address common failures
5. Gradually move to block/quarantine enforcement
6. Sleep better knowing every device on your network is verified

Your users are who they say they are. Now make sure their devices are what they should be.
