This list is the gRPC API, and both the mounts and the permission table are built from it.

Sixteen entries. Fourteen mount a service whose proto and server are platform's: audit, comments, identity, issue reports, notifications, OAuth2 clients, billing, settings, sign-in, password reset, passkeys, media registry, waitlists, webhooks. Two are this repo's: `internalopssvcpb` (a queue probe and impersonation, about 300 lines under `internal/services/internalops/grpc`) and the domain, behind its marker.

Read the `permissions:` column for how much each platform surface is amended:

- Six take platform's table unchanged (`auditgrpc.Permissions`, `commentsgrpc.Permissions`, and the notifications, billing, settings and webhooks equivalents).
- Three start from platform's table and amend it: identity, issue reports and waitlists each carry an `overrides` function. The amendments are kept apart from the fragment because the requirements builder checks an override against what was declared, so an override naming a method platform renamed fails the build.
- Media registry and OAuth2 clients pass platform's table through a local function of the same name. Sign-in and passkeys are written out in this repo's `build` packages, because a method is exposed by being named and withheld by being left out. Password reset has no table: every method is anonymous.

Platform's `service` package has its own way to do this: `RegisterTransports` mounts each surface whose store resolves. This repo does not call it. I found no comment saying why; the consequence is this file, the `mount` helpers below it, and one `internal/build/<surface>` package for each of the fourteen platform surfaces: 2,119 non-test lines between them.

The permission vocabulary composes because `authorization.Permission` is an alias for the primitives type, not a defined type. The comment on that alias notes a defined type would have cost one conversion per domain, for thirteen domains.

What one call does once it is through a surface is [One request, end to end](docent:tour/one-request-end-to-end.tour#registration).
