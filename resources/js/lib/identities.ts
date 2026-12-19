import { usePage } from "@inertiajs/react";

import { t } from "@/i18n";

export const IdentityRole = { Registration: "registration" } as const;
export type IdentityRole = (typeof IdentityRole)[keyof typeof IdentityRole];

export type Identity = {
  type: string;
  code: string;
};

export interface IdentityType {
  key: string;
  role?: IdentityRole;
  numeric?: boolean;
}

export type IdentityTypes = Record<string, IdentityType[]>;

const ANY_COUNTRY = "*";

export const identityTypesOf = (all: IdentityTypes, country: string | null | undefined) =>
  all[(country ?? "").toUpperCase()] ?? all[ANY_COUNTRY] ?? [];

export const registrationTypeOf = (all: IdentityTypes, country: string | null | undefined) =>
  identityTypesOf(all, country).find((type) => type.role === IdentityRole.Registration);

export const isRegistration = (type: IdentityType) => type.role === IdentityRole.Registration;

export const identityCode = (identities: readonly Identity[] | null | undefined, key: string) =>
  identities?.find((identity) => identity.type === key)?.code ?? "";

export const withoutSpaces = (code: string) => code.replace(/\s/g, "");

export const declaredIdentities = (
  identities: readonly Identity[],
  types: readonly IdentityType[],
  changed?: Identity,
): Identity[] =>
  types.flatMap((type) => {
    const code = changed?.type === type.key ? changed.code : identityCode(identities, type.key);
    return code ? [{ type: type.key, code }] : [];
  });

const retypedKey = (all: IdentityTypes, from: string, to: string, key: string) => {
  if (from.toUpperCase() === to.toUpperCase()) return key;
  if (registrationTypeOf(all, from)?.key === key) return registrationTypeOf(all, to)?.key;
  return identityTypesOf(all, to).find((type) => type.key === key && !isRegistration(type))?.key;
};

export const retypedIdentities = (
  all: IdentityTypes,
  identities: readonly Identity[],
  from: string | null | undefined,
  to: string,
): Identity[] => {
  const out: Identity[] = [];
  for (const identity of identities) {
    const type = retypedKey(all, from ?? "", to, identity.type);
    if (identity.code && type && !out.some((kept) => kept.type === type)) {
      out.push({ type, code: identity.code });
    }
  }
  return declaredIdentities(out, identityTypesOf(all, to));
};

export const identityLabel = (key: string) => t(`identities.${key}` as "identities.registration");

export function useIdentityTypes() {
  return usePage().props.identityTypes;
}

export const identityHint = (key: string) =>
  t(`identityHints.${key}` as "identityHints.sk-dic", { defaultValue: "" }) || undefined;

export const identityError = (
  errors: object,
  identities: readonly Identity[],
  key: string,
): string | undefined => {
  const messages = errors as Partial<Record<string, string>>;
  const index = identities.findIndex((identity) => identity.type === key);
  if (index < 0) return undefined;
  return (
    messages[`identities.${index}.code`] ??
    messages[`identities.${index}.type`] ??
    messages[`identities.${index}`]
  );
};

export const registrationIdentity = (
  all: IdentityTypes,
  identities: readonly Identity[] | null | undefined,
  country: string | null | undefined,
): Identity | undefined => {
  const type = registrationTypeOf(all, country);
  return type && identities?.find((identity) => identity.type === type.key && identity.code);
};

export const identityText = (identity: Identity) =>
  `${identityLabel(identity.type)} ${identity.code}`;
