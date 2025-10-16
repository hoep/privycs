# Privycs Administrator Guide

This guide provides instructions for administrators on how to manage users, servers, and security settings in Privycs.

## Dashboard

The administrator dashboard provides a comprehensive overview of the entire VPN infrastructure, including the status of all servers, connected users, and real-time metrics.

## User Management

Navigate to the **Users** page to manage user accounts.

### Adding a User

1.  Click the **Add User** button.
2.  Fill in the user's details, including their username, email, and password.
3.  Assign the user to the appropriate groups and access policies.
4.  Click **Save** to create the new user account.

### Editing a User

1.  From the user list, click the **Edit** button next to the user you want to edit.
2.  Modify the user's details as needed.
3.  Click **Save** to apply the changes.

### Deleting a User

1.  From the user list, click the **Delete** button next to the user you want to remove.
2.  Confirm the deletion in the dialog box.

## Server Management

Navigate to the **Servers** page to manage your VPN servers.

### Adding a Server

1.  Click the **Add Server** button.
2.  Select the server type (WireGuard or OpenVPN).
3.  Fill in the server details, including its name, hostname, and location.
4.  Configure the server settings, such as the VPN network, DNS servers, and security policies.
5.  Click **Save** to add the new server.

### Managing a Server

From the server list, you can view the status of each server, see the number of connected users, and access the server's configuration.

## Security Settings

Navigate to the **Security** page to manage the security settings of your Privycs instance.

### Firewall Rules

-   Create and manage firewall rules to control the traffic between your VPN servers and the internet.
-   You can create rules based on IP addresses, ports, and protocols.

### Access Control Lists (ACLs)

-   Define ACLs to control which users can access which resources on your network.
-   ACLs can be based on user groups, IP addresses, and time of day.

### CrowdSec Integration

-   Privycs integrates with CrowdSec to provide proactive threat protection.
-   You can view the list of blocked IP addresses and manage the CrowdSec settings from the **CrowdSec** tab.

### Suricata Integration

-   Privycs uses Suricata for network intrusion detection.
-   You can view the Suricata alerts and manage the Suricata settings from the **Suricata** tab.

## System Configuration

Navigate to the **Settings** page to configure the system-wide settings of your Privycs instance.

-   **General Settings:** Configure the application name, logo, and other general settings.
-   **Email Settings:** Configure the SMTP server for sending email notifications.
-   **Authentication:** Configure the authentication providers, such as LDAP and OAuth.
-   **SSL/TLS:** Manage the SSL/TLS certificates for the web interface and the VPN servers.
