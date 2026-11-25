`runServe` in `cmd/ddb/serve.go` loads and validates the config, builds one set of observability pillars so a config that fails to boot can still log, and calls this.

Three calls split the work:

1. `grpcapi.BuildInjector` fills the container. The next step opens it.
2. `httpapi.RegisterHTTPServerServices` adds what the HTTP server serves: the payment processors' webhooks, three platform HTTP surfaces, and the router they are mounted on beside the OAuth2 authorization endpoints. The server itself is platform's, built by `service.Register` from the `HTTPServer` block.
3. `service.New(injector)` builds everything eagerly, so a misconfigured dependency is a startup error, and returns the lifecycle.

What `Server` keeps for itself is small, and each field's comment says why it is not platform's:

- `profiler`: the one pillar built outside the container. Registering it too would have both the container's shutdown and `Pillars.Shutdown` stop it, and pyroscope's uploader panics on the second `Stop`.
- `shutdownContainer`: `service.Service` holds an ordering, not the injector, so anything the container built that platform's walk does not name is still the container's to release.

`Run`, below the highlight, is `s.svc.Run(ctx)` followed by releasing those two. Its comment records that the serve loop, the signal handling and the drain order used to be written out longhand here. That is the first thing platform took from this repo: not a store, the process lifecycle.

Press `j` to follow `BuildInjector`.
