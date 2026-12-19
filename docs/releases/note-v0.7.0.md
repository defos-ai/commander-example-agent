# Release v0.7.0

Status: Pending release.

## example-agent v0.7.0

Changes since example-agent v0.6.0.

### Changes

- Built against Commander framework and providers v0.9.2. The demo and
  integration stack use Commander v0.9.2.
- The Docker image and native executables report their release tag when they
  register with Commander. Admin shows it in the agent snapshot's **Version**
  field. `commander-example-agent --version` prints the same tag.

### Upgrade

Redeploy the new image or restart the agent with the new executable. Use
Commander v0.9.0 or later.
