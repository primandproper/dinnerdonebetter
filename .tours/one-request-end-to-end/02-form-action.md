This file is the server half of the `/recipes/new` page. In SvelteKit a `+page.server.ts` runs only on the web app's own server, and `actions.default` is what receives the page's form POST. The page (`+page.svelte` beside it) keeps the recipe being built as client state, serializes it to JSON into a hidden `recipe` field, and submits an ordinary form.

So the browser's part of this request is a form post to the SvelteKit server. The browser never talks to the Go API, and the code on screen is the first place the request becomes a gRPC call.

Two things are already true when the action runs:

- `locals.session` exists. `frontend/admin/src/hooks.server.ts` builds one `Session` per request from the request's cookies and redirects to `/login` when no login is held. It makes no server call to do so: whether the login still works is settled by the first call the page makes.
- The input is typed as the generated `RecipeCreationRequestInput`, but only by assertion. `JSON.parse(...) as RecipeCreationRequestInput` checks nothing, which is why the three guards below it exist.

Those guards (a name, at least one step, at least two steps) duplicate a rule the Go domain enforces again later. They are a courtesy to the form, not the authority: the API has other clients that never pass through this file.

The highlighted call, `createRecipe(session, { input })`, is the hop. Note what the request carries: the recipe and nothing else. No user ID, no account ID.
