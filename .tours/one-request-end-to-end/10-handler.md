The handler, reached with a session on the context and the permission already checked. Its job is translation in both directions, and it is short on purpose.

Top to bottom:

- **Nil input.** `platformerrors.ErrEmptyInputParameter` is returned bare, with no status. That still reaches the client as `InvalidArgument`, because the error encoding interceptor maps the sentinel on the way out.
- **Who.** `sessions.RequireFromContext(ctx)` reads the session the interceptor attached. The comment on `sessions.FromContext` says handlers behind the interceptor can treat a missing session as impossible; the `Unauthenticated` branch is what a context without one would get.
- **Convert.** The generated proto type becomes the domain's `RecipeCreationRequestInput`. Nothing below this line imports generated gRPC types.
- **Delegate.** `s.mealPlanningManager.CreateRecipe(ctx, sessionContextData.GetUserID(), input)`. The creator is the session's user. This is the only identity the handler passes down, and no account goes with it: a recipe row has a `created_by_user` and no owning account.
- **Errors.** `PrepareAndLogGRPCStatus(err, logger, span, codes.Internal, "creating recipe")`. `codes.Internal` here is a default, not a decision. The edge-case step shows what overrides it.
- **Respond.** The domain recipe converted back, plus the trace ID.

The handler opens no transaction. `serviceImpl` does hold a `database.Client`, and `inTransaction` in `service.go` beside this file explains what it is for: platform-go stores (comments, the media registry) take the caller's `database.Tx`, so handlers that write through them open one. The mealplanning repository does not have that shape, as the repository step shows.
