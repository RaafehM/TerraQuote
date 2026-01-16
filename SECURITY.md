# Security Policy

## Supported Versions

We actively support the latest release and the previous major version. Security updates are provided for:

| Version | Supported          |
| ------- | ------------------ |
| Latest  | :white_check_mark: |
| Latest - 1 | :white_check_mark: |
| < Latest - 1 | :x:                |

## Reporting a Vulnerability

We take security vulnerabilities seriously. If you discover a security vulnerability, please follow these steps:

### 1. **Do NOT** open a public issue

Security vulnerabilities should be reported privately to prevent exploitation.

### 2. Email Security Team

Send an email to: **security@terraquote.dev** (or use GitHub Security Advisories if available)

Include the following information:
- Description of the vulnerability
- Steps to reproduce
- Potential impact
- Suggested fix (if any)
- Your contact information

### 3. Response Timeline

- **Initial Response**: Within 48 hours
- **Status Update**: Within 7 days
- **Fix Timeline**: Depends on severity (see below)

### 4. Severity Levels

- **Critical**: Remote code execution, authentication bypass, data exposure
  - Response: Immediate
  - Fix: Within 7 days
  
- **High**: Privilege escalation, significant data leakage
  - Response: Within 48 hours
  - Fix: Within 14 days
  
- **Medium**: Information disclosure, denial of service
  - Response: Within 7 days
  - Fix: Within 30 days
  
- **Low**: Minor information disclosure, best practice violations
  - Response: Within 14 days
  - Fix: Next release cycle

## Security Best Practices

### For Users

1. **Keep terraquote updated** to the latest version
2. **Review credentials** regularly and rotate them
3. **Use least privilege** IAM policies for cloud provider access
4. **Validate inputs** before processing with terraquote
5. **Monitor logs** for suspicious activity

### For Developers

1. **Never commit credentials** or secrets
2. **Use environment variables** for sensitive configuration
3. **Review dependencies** regularly for vulnerabilities
4. **Run security scans** before committing code
5. **Follow secure coding practices**

## Disclosure Policy

- Vulnerabilities are disclosed after a fix is available
- Credit is given to reporters (unless they prefer anonymity)
- A security advisory is published for medium+ severity issues

## Security Updates

Security updates are released as:
- **Patch releases** for critical/high severity
- **Minor releases** for medium severity
- **Next release** for low severity

## Contact

For security concerns:
- **Email**: security@terraquote.dev
- **GitHub**: Use [Security Advisories](https://github.com/raafeh/terraquote/security/advisories)

For general questions:
- **Issues**: [GitHub Issues](https://github.com/raafeh/terraquote/issues)
- **Discussions**: [GitHub Discussions](https://github.com/raafeh/terraquote/discussions)
