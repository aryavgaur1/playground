# Playground Backend

* Requires the Go version declared in [go.mod](./go.mod).

## Prepare the backend

From the repository root, build the assets embedded in the server.

```shell
make build-backend-assets
```

Then run the following commands from the `backend` directory.

## Install dependencies

```shell
go mod download
```

### Compiles backend

```shell
go build .
```

### Run the backend

Use the `run` subcommand to start the standalone server. Run
`go run . run --help` to list its flags.

```shell
go run . run --server-host=127.0.0.1 --gin-log
```

The policy evaluation endpoint accepts request bodies up to 2 MiB
(`2097152` bytes) by default. Increase the limit if a policy, resource, and
context payload needs more room.

```shell
go run . run --server-host=127.0.0.1 --gin-max-body-size=4194304
```

For Helm installations, set the same limit in the chart values.

```yaml
config:
  gin:
    maxBodySize: 4194304
```

The chart passes this setting to the server as `--gin-max-body-size`.
The standalone `--config` flag reads an optional YAML file for Playground
version links. In Helm, set those links through `config.versions`.

See the [cluster-connected guide](../docs/CLUSTER.md) to run against a Kubernetes
cluster.
