import { usePage } from "@inertiajs/react";

export function SignedInUsername() {
  const email = usePage().props.auth.user?.email;
  if (!email) {
    return null;
  }
  return <input type="email" autoComplete="username" value={email} readOnly hidden />;
}
