# Security Policy

## Read-Only Design

POLTERGEIST-ASTRAL is designed as a **read-only analysis tool**. The application:

- **Never** accepts secret keys, seed phrases, or private keys from users
- **Never** submits transactions to Stellar or any network
- **Never** stores or logs credentials, tokens, or authentication material
- **Never** modifies account state or balances
- Only reads historical operation data from the public Horizon API

This design is fundamental to the project's security posture.

## Reporting a Vulnerability

If you discover a security vulnerability in POLTERGEIST-ASTRAL, please report it privately:

**Do NOT open a public GitHub issue.**

Instead, use GitHub's private security advisory feature:

1. Go to https://github.com/poltergeist-astral/poltergeist-astral/security/advisories
2. Click "New draft security advisory"
3. Describe the vulnerability, impact, and any PoC or steps to reproduce
4. Submit the advisory

We will:
- Review your report promptly
- Determine severity and impact
- Develop a fix
- Credit you in the security advisory (unless you prefer anonymity)
- Release a patched version

## Security Best Practices for Users

### Before Using POLTERGEIST-ASTRAL

- **Never share your secret keys** with any tool or service, including ASTRAL
- If you're analyzing your own account, do so from a trusted network
- Verify the ASTRAL source code is from the official repository

### Deployment

- **Enable HTTPS** in production (use a reverse proxy or load balancer)
- **Configure CORS** to only allow your frontend domain: `ASTRAL_CORS_ORIGINS`
- **Restrict network access** if deployed internally
- **Monitor logs** for suspicious activity
- **Keep Go and dependencies updated**

### Configuration

- Use `ASTRAL_ALLOW_MAINNET=false` (default) for safety in development/testing
- Set appropriate rate limits via `ASTRAL_RATE_LIMIT_RPS`
- Restrict `ASTRAL_MAX_OPS` if needed
- Monitor `ASTRAL_HTTP_TIMEOUT` for hanging requests

## Known Limitations

- ASTRAL analyzes historical operations only; it cannot detect real-time attacks
- Detection rules are heuristic-based and may have false positives
- Results should be reviewed by a human; this tool aids analysis, not replaces it

## Security Updates

Security updates will be published as:
1. GitHub security advisories (private initially, then public after patching)
2. Release notes with security tags
3. Dependabot alerts for dependency vulnerabilities

We follow [semantic versioning](https://semver.org/):
- Patch version bump (e.g., 1.0.1) for security fixes
- Minor version bump for feature additions
- Major version bump for breaking changes

## Dependencies

POLTERGEIST-ASTRAL prefers the Go standard library. Any external dependencies are:
- Reviewed for security
- Pinned to specific versions in `go.mod`
- Updated via Dependabot (weekly)
- Audited with `go list -json -m all | nancy sleuth` (optional, for deeper audits)

## Code Review

All code changes go through peer review before merging:
- Security-sensitive changes are reviewed extra carefully
- Dependencies are justified in PR descriptions
- Tests must pass locally and in CI
- No secrets are committed (`.env` files, keys, tokens, etc.)

## Questions?

For security questions (non-vulnerability), open a discussion:
https://github.com/poltergeist-astral/poltergeist-astral/discussions

Thank you for helping keep POLTERGEIST-ASTRAL secure.
