# Release vNEXT

## example-agent vNEXT

### Changes

- `fetch-hn-stories` reports each story as a `story.observed/v1` message while its
  task runs. Commander saves the messages and, with RabbitMQ, forwards them to the
  topic `commander.outbound.example-agent` for systems outside Commander.

### Upgrade

Upgrade Commander first: an older controller refuses an agent that declares message
types, so none of its actions could run.
