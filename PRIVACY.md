# SSH-X-Term Privacy Policy

**Last updated:** January 2, 2027

## Summary

- SSH-X-Term does not include telemetry, analytics, advertising or tracking.
- Connection profiles and settings are stored locally on the user's device.
- Credentials saved locally are kept in the operating system's credential storage.
- Network connections are made only to provide functionality requested or configured by the user.
- Bitwarden integration is optional. Connections saved through it are stored in the user's Bitwarden vault.

## 1. Overview

SSH-X-Term (SXT) is a free and open-source, cross-platform SSH client and terminal workspace developed and maintained by Eugen Iofciu Vasile.

SSH-X-Term is designed to operate locally on the user's device, providing SSH connection management, terminal sessions, SFTP file transfers, credential management and network tunneling.

This Privacy Policy describes how SSH-X-Term accesses, processes, stores and transmits information.

## 2. Data Collection and Telemetry

SSH-X-Term does not collect or transmit user information to the project maintainer for analytics, advertising, tracking or profiling purposes.

The application does not include:

- Usage analytics or telemetry.
- Advertising or tracking services.
- Automatic crash reporting.
- A centralized user account system.
- A project-operated service for storing user connections or credentials.

The project maintainer does not receive users' SSH credentials, terminal activity, transferred files or network traffic through normal application use.

## 3. Local Data Storage

SSH-X-Term may access or store information locally to provide its functionality, including:

- SSH connection names, hostnames, IP addresses, ports and usernames.
- SSH configuration and private key file paths.
- Trusted SSH host keys and fingerprints.
- Connection profiles, tags, favorites and ordering preferences.
- Tunnel and proxy configurations.
- Saved workspace layouts.
- Application settings and keyboard shortcuts.
- Configuration backups and local diagnostic logs.
- Optional Bitwarden account email addresses and server URLs.

Application configuration is stored in the user's local configuration directory, typically `~/.config/ssh-x-term/`.

The application may also access existing OpenSSH files, including `~/.ssh/config` and `~/.ssh/known_hosts`.

These files may contain sensitive information and should be protected accordingly.

## 4. Credential Management

SSH-X-Term supports authentication using passwords, SSH private keys, SSH agents and optional Bitwarden integration.

When users choose to save credentials locally, SSH-X-Term uses the operating system's credential storage facilities through its keyring integration, such as:

- Windows Credential Manager.
- macOS Keychain.
- Linux Secret Service-compatible keyrings.

Passwords and private key passphrases are not intentionally persisted in plaintext within SSH-X-Term configuration files.

Authentication credentials may be temporarily processed in application memory when required to establish connections.

SSH private keys are accessed locally when required for authentication. Private key material is not transmitted to remote SSH servers as part of standard public-key authentication.

## 5. Network Communications

SSH-X-Term establishes network connections to provide functionality requested or configured by the user, including:

- SSH connections to remote servers.
- SFTP file uploads and downloads.
- Local, remote and dynamic SSH port forwarding.
- SSH jump hosts and upstream proxy connections.
- DNS resolution and connection diagnostics.
- Automatic tunnel activation and reconnection, when configured.

SSH authentication information, terminal input and output, transferred files and forwarded network traffic are exchanged with the relevant remote endpoints as required by these operations.

SSH communications are encrypted according to the negotiated SSH protocol. Traffic outside the SSH transport may be subject to the security characteristics of the destination protocol or intermediary service.

SSH-X-Term does not require connections to be routed through infrastructure operated by the project maintainer.

Remote servers, proxies and network providers may independently process or retain information according to their own policies.

## 6. Bitwarden Integration

SSH-X-Term provides optional integration with Bitwarden through the official Bitwarden CLI.

When enabled by the user, SSH-X-Term may access and manage vault items associated with SSH connections. When a key-based connection is saved to Bitwarden, the contents of its private key are stored in the selected vault.

Depending on the selected configuration, the Bitwarden CLI may communicate with:

- Bitwarden's cloud infrastructure.
- A self-hosted Bitwarden-compatible server.
- An organization's configured identity provider during SSO authentication.

Account configuration and CLI-managed vault caches may be stored locally. Vault credentials and session information may also be temporarily processed in application memory.

SSH-X-Term does not operate a separate credential synchronization or vault service.

Information processed by Bitwarden is subject to its own [privacy policy](https://bitwarden.com/privacy/).

## 7. Terminal Sessions and File Transfers

SSH-X-Term processes terminal input, terminal output, scrollback history, file metadata and file contents as necessary to provide SSH and SFTP functionality.

Terminal session information may be temporarily retained in application memory.

Saved workspace layouts do not include passwords, terminal commands or terminal scrollback.

Files transferred through SFTP are written to the destinations selected by the user. Interrupted transfers may leave temporary or partially completed files.

Session activity and transferred file contents are not automatically submitted to the project maintainer.

## 8. Network Traffic Inspection

SSH-X-Term includes an optional live traffic inspection feature for SSH tunnels.

When enabled, this feature may temporarily process:

- Network traffic samples.
- Connection metadata.
- Traffic direction and transfer statistics.
- Portions of forwarded network payloads.

Captured traffic samples are maintained in bounded, in-memory buffers and can be copied to the system clipboard by the user.

Traffic inspection may expose sensitive information. Users should only inspect network traffic they are authorized to access.

Captured traffic is not automatically uploaded to the project maintainer.

## 9. Clipboard and Diagnostic Information

SSH-X-Term provides functionality for copying credentials, terminal text, diagnostic information and network traffic samples to the system clipboard.

Credential clipboard expiration can be configured through application settings. Clipboard clearing is performed on a best-effort basis and cannot guarantee removal from external clipboard managers, operating system clipboard history or synchronized clipboards.

Local logs and diagnostic information may contain connection details, usernames, hostnames, file paths or other sensitive information.

Users should review and redact sensitive information before sharing logs, screenshots or diagnostic reports.

## 10. Data Retention and User Control

Users retain control over the information stored by SSH-X-Term on their devices.

Depending on the type of information, users can remove it by:

- Deleting saved connections and credentials.
- Removing saved workspace layouts and tunnel configurations.
- Clearing notification history and captured traffic.
- Removing application configuration files and backups.
- Removing stored credentials through their operating system's credential manager.
- Managing Bitwarden vault items and locally cached data through the Bitwarden CLI.

Persistent information remains on the device until removed or replaced. Temporary session information is generally released when the corresponding session or application terminates.

Uninstalling SSH-X-Term may not automatically remove application configuration, credentials, backups or files stored by third-party integrations.

## 11. Third-Party Services

SSH-X-Term may be distributed through GitHub Releases and third-party package managers, including WinGet, Chocolatey, npm and Homebrew.

These services may independently process information when users download, install or update the application.

Their data processing practices are governed by their respective privacy policies.

## 12. Voluntary Support Requests

Users may voluntarily provide information when submitting bug reports, opening GitHub issues or requesting support.

Information shared through public GitHub issues may become publicly accessible.

Users should never include passwords, private keys, authentication tokens, confidential files or unredacted sensitive network traffic in support requests.

## 13. Changes to This Privacy Policy

This Privacy Policy may be updated to reflect changes in application functionality, data handling practices or applicable requirements.

The latest version will remain publicly available in the official SSH-X-Term GitHub repository.

## 14. Contact

For privacy-related questions or concerns, please contact the project maintainer through the official GitHub repository:

- **Maintainer:** Eugen Iofciu Vasile
- **Project:** [SSH-X-Term](https://github.com/eugeniofciuvasile/ssh-x-term)
- **GitHub:** [@eugeniofciuvasile](https://github.com/eugeniofciuvasile)

Please avoid disclosing sensitive personal information or credentials through public communication channels.
