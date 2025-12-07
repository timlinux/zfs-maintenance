# Security Policy

## Supported Versions

| Version | Supported          |
| ------- | ------------------ |
| 0.1.x   | :white_check_mark: |

## Reporting a Vulnerability

The ZFS Status Panel team takes security seriously. If you discover a security vulnerability, please report it responsibly.

### How to Report

**Please DO NOT report security vulnerabilities through public GitHub issues.**

Instead, please report them via:

1. **GitHub Security Advisories**: Use the [private security advisory](https://github.com/your-username/zfs-status-panel/security/advisories) feature
2. **Email**: Send details to [security@yourproject.com] (if available)

### What to Include

Please include the following information in your report:

- Description of the vulnerability
- Steps to reproduce the issue
- Potential impact
- Any suggested fixes or mitigations
- Your contact information

### Response Timeline

- **Initial Response**: Within 48 hours of receipt
- **Status Update**: Within 7 days with preliminary assessment
- **Resolution**: Security patches will be prioritized and released as soon as possible

### Security Considerations

ZFS Status Panel handles sensitive system information and requires elevated privileges for maintenance operations. Key security considerations:

1. **Privilege Escalation**: The application requires root access for ZFS maintenance operations
2. **Data Exposure**: Pool status and filesystem information could be considered sensitive
3. **Command Injection**: All ZFS commands are executed through controlled interfaces
4. **Input Validation**: User inputs are validated before executing system commands

### Responsible Disclosure

We follow responsible disclosure practices:

- Security issues will be fixed before public disclosure
- Credit will be given to security researchers who report issues responsibly
- Public disclosure will be coordinated with the reporter

### Security Best Practices

When using ZFS Status Panel:

- Only run with necessary privileges
- Use in trusted environments
- Keep the application updated
- Monitor system logs for unusual activity

Thank you for helping keep ZFS Status Panel secure!
