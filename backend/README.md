# Playground Backend

* Requires Go >= v1.20

## Install dependencies

```shell
go mod download
```

### Compiles backend

```shell
go build .
```

### Compiles and runs backend

```shell
go run .
```

You can pass flags when running the backend:

```shell
go run . --log=true --kubeconfig=~/.kube/config
```

### Test policies that use GlobalContext

Add cached data to the Playground's Context editor under `globalContext`. Keys
are GlobalContextEntry names. The optional `projections` map contains the
precomputed values of named projections.

```yaml
globalContext:
  deployment-settings:
    value:
      environment: production
    projections:
      environment: production
```

A CEL expression can read the entry with
`globalContext.get("deployment-settings", "")` or the named value with
`globalContext.get("deployment-settings", "environment")`. A legacy policy can
use `globalReference.name: deployment-settings.environment` for the same
projection. These fixtures are scoped to a single evaluation. The Playground
uses the supplied values without running the entry's API calls or refresh loop.
