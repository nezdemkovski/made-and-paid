# identity

Accounts for the app: sign-up, login with TOTP two-factor, sessions, credentials, password
confirmation, password reset and an event log. Inertia pages over the `web` group (session cookie + CSRF);
pages live in `resources/js/pages/Auth` and `resources/js/pages/User`.

## Wiring

```go
// routes/web.go
identity.Routes(route, identity.Options{
    InvitationRoute: "invitations.show",
    CanSignUp: actions.CanSignUp,
    DeletingUser: actions.AssertOwnsNoAccount,
    SavedProfile: monthlysummary.Update,
})

// a migration
identity.CreateTables(ctx)

// a dangerous route of the app
route.Delete("/account", accounts.Destroy).Middleware(auth.Authenticate{}, auth.RequirePassword{})

// an event of the app's own
identity.Record(ctx, userID, identity.EmailChanged, "new@example.cz")
```

`CanSignUp` decides who may register (invitations, `ALLOW_SIGNUP`); without it
sign-up is open. When general sign-up is closed and there are no users, the first visitor
can create the owner. The browser and `owner:create` both check for existing users under
the same database lock. Keep the installation private until setup finishes.

`SavedProfile` runs inside the transaction that saves the name on either profile or credential updates and may save more of the same form (the app's monthly summary). `DeletingUser` runs in the transaction that deletes a login and may refuse it (the app refuses
while the user owns an account). `CreateUser` makes a login without the sign-up event, `DeleteUser` removes one
with its sessions. Sessions are listed from the `database` session driver. Revoking a device also invalidates the
user’s shared remember token so its cookie cannot restore access. Other active sessions remain signed in
until they expire or are revoked.

The hooks are Fortify's shape: the app's actions decide, and `actions` imports `identity`, so they cannot be direct calls.

## Routes

| Route | Body | Answer |
| --- | --- | --- |
| `GET /register` (`register`) | `?invitation=` | `Auth/Register` or redirect to the configured invitation route |
| `POST /register` | name, email, password (10+), country unless invited, invitation?, first_owner? | redirect home · closed sign-up returns an email error · stale setup redirects to login |
| `GET /login` (`login`) | | `Auth/Login` (guests are sent here) |
| `POST /login` | email, password | redirect to the intended page or home · to `/two-factor-challenge` with two-factor |
| `GET`/`POST /two-factor-challenge` | code | `Auth/TwoFactorChallenge` · enter an authenticator or backup code within ten minutes |
| `POST /logout` | | redirect `/`, history cleared |
| `GET /settings/user` | | `User/Show` |
| `PUT /settings/user/profile` | name | redirect `/settings/user`, toast `PROFILE_SAVED` |
| `DELETE /settings/user` (`user.destroy`) | | logged out, redirect `login`, toast `USER_DELETED` · needs a confirmed password; `DeletingUser` may refuse |
| `PUT /settings/user/credentials` | current_password, email?, password?, name? | redirect `/settings/user`; a new password ends other sessions |
| `GET`/`POST /settings/user/confirm-password` (`password.confirm`) | password, inline? | Laravel confirms the password for three hours within the current session. Inline forms return via `web.Back()`. The standalone page uses `auth.RedirectIntendedRoute`. |
| `GET /settings/user/sessions` | | `User/Sessions` (`device` named from the user agent, e.g. `Firefox 140.0 Windows`) |
| `DELETE /settings/user/sessions/{id}` | | revoke one other session |
| `DELETE /settings/user/sessions` | | `DestroyOtherSessions` signs out all other devices and keeps the current browser signed in |
| `GET /settings/user/events` | | `User/Events`, the last 20 |
| `GET /settings/user/two-factor` | | `User/TwoFactor` (`enabled`, `enrolment` while unconfirmed) |
| `POST /settings/user/two-factor` |  | start setup and display the QR code and manual key |
| `POST /settings/user/two-factor/confirm` · `DELETE /settings/user/two-factor` | code on confirm | confirmation shows eight single-use recovery codes once |
| `POST /settings/user/two-factor/recovery-codes` | | redirect, flash `recoveryCodes` · needs a confirmed password |
| `GET`/`POST /forgot-password` | email | `Auth/ForgotPassword` · unavailable without system mail, otherwise back with `status` whether or not the account exists |
| `GET /reset-password/{token}` · `POST /reset-password` | token, email, password | `Auth/ResetPassword` · redirect to `login` with `status` |

Home is the route named `dashboard`, else `home`, else `/`, as `RedirectIfAuthenticated` decides.
Laravel limits password attempts to five per minute for each email and client network.
The challenge has its own limit of five attempts per minute per account.
All two-factor settings require a confirmed password. Laravel stores pending setup in the
session and saves encrypted credentials in `users.two_factor` after verification.

The API exchanges client credentials for a two-hour Laravel personal access token. The token
name references the unique client ID. Deleting the credential revokes its tokens and webhooks.
