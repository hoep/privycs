# Privycs User Guide

This guide will walk you through the process of using the Privycs web interface to connect to your organization's VPN.

## Logging In

1.  Open your web browser and navigate to the Privycs URL provided by your administrator (e.g., `https://app.privycs.com`).
2.  Enter your username and password, and click **Login**.
3.  If your organization has enabled Multi-Factor Authentication (MFA), you will be prompted to enter a one-time password from your authenticator app.

## Dashboard

After logging in, you will be redirected to the dashboard. The dashboard provides an overview of your VPN connections and the available servers.

## Connecting to a VPN Server

1.  From the dashboard, navigate to the **Servers** page.
2.  You will see a list of available VPN servers. Click the **Connect** button next to the server you want to connect to.
3.  A dialog box will appear with instructions on how to download and use the VPN configuration file.

## Downloading the VPN Configuration

1.  Click the **Download Configuration** button to save the VPN configuration file to your computer.
2.  The configuration file will have a `.conf` or `.ovpn` extension, depending on the VPN protocol.

## Using the VPN Configuration

1.  Make sure you have a VPN client installed on your device. For WireGuard, you can use the official WireGuard client. For OpenVPN, you can use the OpenVPN Connect client.
2.  Import the downloaded configuration file into your VPN client.
3.  Connect to the VPN using the imported configuration.

## Disconnecting from the VPN

To disconnect from the VPN, simply disconnect from your VPN client.

## User Settings

From the **User Settings** page, you can manage your account settings, such as changing your password and managing your MFA devices.
