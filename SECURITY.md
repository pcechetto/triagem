# Security

## Report a vulnerability

Use [private vulnerability reporting](https://github.com/pcechetto/triagem/security/advisories/new) on GitHub. Please do not open a public issue.

Include the version (`triagem version`), the command and what you expected. **Do not attach a real evidence package**: it describes your cluster, and masking is pattern-based. Reproduce it with synthetic data, or describe the part that matters.

This is a personal project: there is no guaranteed response time. Only the [latest release](https://github.com/pcechetto/triagem/releases/latest) gets fixes.

## What matters most

- A request that gets past the read-only guard (`internal/kube/readonly.go`): anything other than GET, HEAD and the SelfSubjectAccessReview POST, or a read of a secret or configmap.
- An environment variable value, or a credential in a format the [README](README.md#security) lists as masked, that ends up in the package.
- More access than described in the RBAC manifests (`deploy/rbac-*.yaml`).
- The webhook server: a collection or a download without the right token, or a read outside the package folder.
- The Helm chart (`charts/triagem`): a ServiceAccount that can do more than impersonate the read identity.
- The installers: installing a package that does not match `SHA256SUMS`, or changing more than the [install guide](docs/install.md#installer-security) says.

A credential in an unlisted format that gets through is a known limit, not a vulnerability. A normal issue with a synthetic example is welcome.
