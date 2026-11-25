The surface half. `commentsgrpc.NewServer` is platform's implementation of `CommentsServiceServer`: the RPCs, the conversions, the rule that a caller edits only their own comments, and the transaction around each write.

The doc comment above records what this replaced. `internal/services/comments` forwarded eight RPCs to the store, checked authorship, and converted between two spellings of the same four fields. Platform v14 shipped all three, so the service was deleted.

DDB supplies two functions, both from `internal/authentication/sessions`:

- `sessions.PrincipalFromContext`: who is calling.
- `sessions.GrantsFromContext`: what they hold, which is what lets a holder of `comments.archive` page archived comments.

Those two extractors are the recurring seam. Every platform surface in this repo is handed the same pair, and they are also what the recording spine reads the actor from. A platform server never learns how DDB authenticates; it is told who the caller is.

The server takes the `Store` interface and opens the transaction before calling into it. That ordering is why the hooks from the last step commit or roll back with the write (`TestServer_Integration_RecordingRollsBackWithTheWrite` holds it).

What is absent matters as much: no authorizer option, because platform's default (`OwnCommentsOnly`) is already this application's rule, and the comment says naming one would only restate the default.
