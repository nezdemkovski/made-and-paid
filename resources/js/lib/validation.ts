import { createContext, useContext, useSyncExternalStore } from "react";
import { useTranslation } from "react-i18next";

import { capitalizesNouns, currentLanguage, t } from "@/i18n";

const TEMPLATES: [template: string, key: string][] = [
  ["The :attribute field must be accepted.", "rules.accepted"],
  ["The :attribute field must be accepted when :other is :value.", "rules.accepted_if"],
  ["The :attribute field must be a valid URL.", "rules.active_url"],
  ["The :attribute field must be a date after :date.", "rules.after"],
  ["The :attribute field must be a date after or equal to :date.", "rules.after_or_equal"],
  ["The :attribute field must be a date after today.", "rules.after_today"],
  ["The :attribute field must only contain the following keys: :values.", "rules.allowed_keys"],
  ["The :attribute field must only contain letters.", "rules.alpha"],
  [
    "The :attribute field must only contain letters, numbers, dashes, and underscores.",
    "rules.alpha_dash",
  ],
  ["The :attribute field must only contain letters and numbers.", "rules.alpha_num"],
  ["The :attribute field is invalid.", "rules.any_of"],
  ["The :attribute field must be an array.", "rules.array"],
  [
    "The :attribute field must only contain single-byte alphanumeric characters and symbols.",
    "rules.ascii",
  ],
  ["The :attribute field must be a valid Base64 string.", "rules.base64"],
  ["The :attribute field must be a date before :date.", "rules.before"],
  ["The :attribute field must be a date before or equal to :date.", "rules.before_or_equal"],
  ["The :attribute field must be a date before today.", "rules.before_today"],
  ["The :attribute field must have between :min and :max items.", "rules.between.array"],
  ["The :attribute field must be between :min and :max kilobytes.", "rules.between.file"],
  ["The :attribute field must be between :min and :max.", "rules.between.numeric"],
  ["The :attribute field must be between :min and :max characters.", "rules.between.string"],
  ["The :attribute field must be true or false.", "rules.boolean"],
  ["The :attribute field contains an unauthorized value.", "rules.can"],
  ["The :attribute field confirmation does not match.", "rules.confirmed"],
  ["The :attribute field is missing a required value.", "rules.contains"],
  ["The password is incorrect.", "rules.current_password"],
  ["The :attribute field must be a valid date.", "rules.date"],
  ["The :attribute field must be a date equal to :date.", "rules.date_equals"],
  ["The :attribute field must match the format :format.", "rules.date_format"],
  ["The :attribute field must have :decimal decimal places.", "rules.decimal"],
  ["The :attribute field must be declined.", "rules.declined"],
  ["The :attribute field must be declined when :other is :value.", "rules.declined_if"],
  ["The :attribute field and :other must be different.", "rules.different"],
  ["The :attribute field must be :digits digits.", "rules.digits"],
  ["The :attribute field must be between :min and :max digits.", "rules.digits_between"],
  ["The :attribute field has invalid image dimensions.", "rules.dimensions"],
  ["The :attribute field has a duplicate value.", "rules.distinct"],
  ["The :attribute field must not contain any of the following: :values.", "rules.doesnt_contain"],
  [
    "The :attribute field must not end with one of the following: :values.",
    "rules.doesnt_end_with",
  ],
  [
    "The :attribute field must not start with one of the following: :values.",
    "rules.doesnt_start_with",
  ],
  ["The :attribute field must be a valid email address.", "rules.email"],
  ["The :attribute field must be encoded in :encoding.", "rules.encoding"],
  ["The :attribute field must end with one of the following: :values.", "rules.ends_with"],
  ["The selected :attribute is invalid.", "rules.enum"],
  ["The selected :attribute is invalid.", "rules.exists"],
  ["The :attribute field must have one of the following extensions: :values.", "rules.extensions"],
  ["The :attribute field must be a file.", "rules.file"],
  ["The :attribute field must have a value.", "rules.filled"],
  ["The :attribute field must have more than :value items.", "rules.gt.array"],
  ["The :attribute field must be greater than :value kilobytes.", "rules.gt.file"],
  ["The :attribute field must be greater than :value.", "rules.gt.numeric"],
  ["The :attribute field must be greater than :value characters.", "rules.gt.string"],
  ["The :attribute field must have :value items or more.", "rules.gte.array"],
  ["The :attribute field must be greater than or equal to :value kilobytes.", "rules.gte.file"],
  ["The :attribute field must be greater than or equal to :value.", "rules.gte.numeric"],
  ["The :attribute field must be greater than or equal to :value characters.", "rules.gte.string"],
  ["The :attribute field must be a valid hexadecimal color.", "rules.hex_color"],
  ["The :attribute field must be an image.", "rules.image"],
  ["The selected :attribute is invalid.", "rules.in"],
  ["The :attribute field must exist in :other.", "rules.in_array"],
  [
    "The :attribute field must contain at least one of the following keys: :values.",
    "rules.in_array_keys",
  ],
  ["The :attribute field must be an integer.", "rules.integer"],
  ["The :attribute field is invalid.", "rules.invalid"],
  ["The :attribute field must be a valid IP address.", "rules.ip"],
  ["The :attribute field must be a valid IPv4 address.", "rules.ipv4"],
  ["The :attribute field must be a valid IPv6 address.", "rules.ipv6"],
  ["The :attribute field must be a valid JSON string.", "rules.json"],
  ["The :attribute field must be a list.", "rules.list"],
  ["The :attribute field must be lowercase.", "rules.lowercase"],
  ["The :attribute field must have less than :value items.", "rules.lt.array"],
  ["The :attribute field must be less than :value kilobytes.", "rules.lt.file"],
  ["The :attribute field must be less than :value.", "rules.lt.numeric"],
  ["The :attribute field must be less than :value characters.", "rules.lt.string"],
  ["The :attribute field must not have more than :value items.", "rules.lte.array"],
  ["The :attribute field must be less than or equal to :value kilobytes.", "rules.lte.file"],
  ["The :attribute field must be less than or equal to :value.", "rules.lte.numeric"],
  ["The :attribute field must be less than or equal to :value characters.", "rules.lte.string"],
  ["The :attribute field must be a valid MAC address.", "rules.mac_address"],
  ["The :attribute field must not have more than :max items.", "rules.max.array"],
  ["The :attribute field must not be greater than :max kilobytes.", "rules.max.file"],
  ["The :attribute field must not be greater than :max.", "rules.max.numeric"],
  ["The :attribute field must not be greater than :max characters.", "rules.max.string"],
  ["The :attribute field must not have more than :max digits.", "rules.max_digits"],
  ["The :attribute field must be a file of type: :values.", "rules.mimes"],
  ["The :attribute field must have at least :min items.", "rules.min.array"],
  ["The :attribute field must be at least :min kilobytes.", "rules.min.file"],
  ["The :attribute field must be at least :min.", "rules.min.numeric"],
  ["The :attribute field must be at least :min characters.", "rules.min.string"],
  ["The :attribute field must have at least :min digits.", "rules.min_digits"],
  ["The :attribute field must be missing.", "rules.missing"],
  ["The :attribute field must be missing when :other is :value.", "rules.missing_if"],
  ["The :attribute field must be missing unless :other is :value.", "rules.missing_unless"],
  ["The :attribute field must be missing when :values is present.", "rules.missing_with"],
  ["The :attribute field must be missing when :values are present.", "rules.missing_with_all"],
  ["The :attribute field must be a multiple of :value.", "rules.multiple_of"],
  ["The selected :attribute is invalid.", "rules.not_in"],
  ["The :attribute field format is invalid.", "rules.not_regex"],
  ["The :attribute field must be a number.", "rules.numeric"],
  ["The :attribute field must contain at least one letter.", "rules.password.letters"],
  [
    "The :attribute field must contain at least one uppercase and one lowercase letter.",
    "rules.password.mixed",
  ],
  ["The :attribute field must contain at least one number.", "rules.password.numbers"],
  ["The :attribute field must contain at least one symbol.", "rules.password.symbols"],
  [
    "The given :attribute has appeared in a data leak. Please choose a different :attribute.",
    "rules.password.uncompromised",
  ],
  ["The :attribute field must be present.", "rules.present"],
  ["The :attribute field must be present when :other is :value.", "rules.present_if"],
  ["The :attribute field must be present unless :other is :value.", "rules.present_unless"],
  ["The :attribute field must be present when :values is present.", "rules.present_with"],
  ["The :attribute field must be present when :values are present.", "rules.present_with_all"],
  ["The :attribute field is prohibited.", "rules.prohibited"],
  ["The :attribute field is prohibited when :other is :value.", "rules.prohibited_if"],
  ["The :attribute field is prohibited when :other is accepted.", "rules.prohibited_if_accepted"],
  ["The :attribute field is prohibited when :other is declined.", "rules.prohibited_if_declined"],
  ["The :attribute field is prohibited unless :other is in :values.", "rules.prohibited_unless"],
  ["The :attribute field prohibits :other from being present.", "rules.prohibits"],
  ["The :attribute field format is invalid.", "rules.regex"],
  ["The :attribute field is required.", "rules.required"],
  ["The :attribute field is required when :other is :value.", "rules.required_if"],
  ["The :attribute field is required when :other is accepted.", "rules.required_if_accepted"],
  ["The :attribute field is required when :other is declined.", "rules.required_if_declined"],
  ["The :attribute field must contain entries for: :values.", "rules.required_keys"],
  ["The :attribute field is required unless :other is in :values.", "rules.required_unless"],
  ["The :attribute field is required when :values is present.", "rules.required_with"],
  ["The :attribute field is required when :values are present.", "rules.required_with_all"],
  ["The :attribute field is required when :values is not present.", "rules.required_without"],
  [
    "The :attribute field is required when none of :values are present.",
    "rules.required_without_all",
  ],
  ["The :attribute field must match :other.", "rules.same"],
  ["The :attribute field must contain :size items.", "rules.size.array"],
  ["The :attribute field must be :size kilobytes.", "rules.size.file"],
  ["The :attribute field must be :size.", "rules.size.numeric"],
  ["The :attribute field must be :size characters.", "rules.size.string"],
  ["The :attribute field must start with one of the following: :values.", "rules.starts_with"],
  ["The :attribute field must be a string.", "rules.string"],
  ["The :attribute field must be a valid timezone.", "rules.timezone"],
  ["The :attribute field must be a date after or equal to today.", "rules.today_or_after"],
  ["The :attribute field must be a date before or equal to today.", "rules.today_or_before"],
  ["The :attribute field must be a valid ULID.", "rules.ulid"],
  ["The :attribute has already been taken.", "rules.unique"],
  ["The :attribute failed to upload.", "rules.uploaded"],
  ["The :attribute field must be uppercase.", "rules.uppercase"],
  ["The :attribute field must be a valid URL.", "rules.url"],
  ["The :attribute field must be a valid UUID.", "rules.uuid"],
  ["Enter a new email or a new password.", "messages.newEmailOrPassword"],
  ["The provided password was incorrect.", "messages.passwordIncorrect"],
  ["This password reset token is invalid.", "messages.resetInvalid"],
  ["The two-factor code is invalid.", "messages.twoFactorInvalid"],
  ["These credentials do not match our records.", "messages.credentials"],
  ["Enter the code from your app or a recovery code.", "messages.codeRequired"],
  ["Log in with your password first.", "messages.passwordFirst"],
  ["The recovery code is invalid.", "messages.recoveryInvalid"],
  ["Log out to end the current session.", "messages.currentSession"],
  ["The country has no such VAT rate.", "messages.noVatRate"],
  ["This email is already in the account.", "messages.memberExists"],
  ["The local currency cannot have a fixed rate.", "messages.localCurrencyRate"],
  ["The rate must be positive.", "messages.ratePositive"],
  ["Use at most 11 whole digits and 5 decimal places for a unit price.", "messages.inventoryPrice"],
  ["There are no tax rules for this country.", "messages.noTaxRules"],
  ["Unclosed # token in the number format", "messages.formatUnclosed"],
  [
    "The number format may contain only hyphens, digits and capital letters A–Z",
    "messages.formatLiteral",
  ],
  ["Unknown token #:token# in the number format", "messages.formatToken"],
  ["The number format must contain exactly one sequence number #d…#", "messages.formatSequence"],
  ["Choose an identifier used in this country.", "messages.identityType"],
  ["Enter each identifier only once.", "messages.identityOnce"],
  ["The identifier may not be longer than 255 characters.", "messages.identityLength"],
];

interface Compiled {
  pattern: RegExp;
  names: string[];
  key: string;
  literal: number;
}

const escape = (text: string) => text.replace(/[.*+?^${}()|[\]\\]/g, "\\$&");

const compile = ([template, key]: [string, string]): Compiled => {
  const names: string[] = [];
  const parts = template.split(/(:[a-zA-Z]+)/);
  const source = parts
    .map((part, i) => {
      if (i % 2 === 0) return escape(part);
      names.push(part.slice(1));
      return "(.+?)";
    })
    .join("");
  const literal = parts.filter((_, i) => i % 2 === 0).join("").length;
  return { pattern: new RegExp(`^${source}$`), names, key, literal };
};

let compiled: Compiled[] | null = null;

const templates = () =>
  (compiled ??= TEMPLATES.map(compile).toSorted((a, b) => b.literal - a.literal));

const lowerFirst = (text: string) =>
  !capitalizesNouns(currentLanguage()) && text.length > 1 && text[1] === text[1].toLowerCase()
    ? text[0].toLowerCase() + text.slice(1)
    : text;

const isIndex = (segment: string) => /^\d+$/.test(segment);

const attributeLabel = (raw: string, label?: string) => {
  const segments = raw.split(".");
  const index = segments.find(isIndex);
  const name = segments.findLast((s) => !isIndex(s)) ?? raw;
  const text = label
    ? lowerFirst(label)
    : t(`validation.attributes.${name.replaceAll(" ", "_")}`, { defaultValue: name });
  return index === undefined || label
    ? text
    : t("validation.item", { label: text, position: Number(index) + 1 });
};

const problems = new Map<string, string>();
const listeners = new Set<() => void>();
let version = 0;

export const rememberProblem = (code: string, message: string) => {
  if (problems.get(message) === code) return;
  problems.set(message, code);
  version += 1;
  for (const listener of listeners) listener();
};

const subscribe = (listener: () => void) => {
  listeners.add(listener);
  return () => listeners.delete(listener);
};

const translateSentence = (sentence: string, label?: string): string | null => {
  for (const { pattern, names, key } of templates()) {
    const match = pattern.exec(sentence);
    if (!match) continue;
    const values: Record<string, string> = {};
    names.forEach((name, i) => {
      const value = match[i + 1];
      values[name] =
        name === "attribute"
          ? attributeLabel(value, label)
          : name === "other"
            ? attributeLabel(value)
            : value;
    });
    return t(`validation.${key}`, { ...values, defaultValue: sentence });
  }
  return null;
};

export const translateValidation = (message: string, label?: string) => {
  const code = problems.get(message);
  if (code) return t(`errors.${code}`, { defaultValue: message });
  return message
    .split(/(?<=\.)\s+/)
    .map((sentence) => translateSentence(sentence, label) ?? sentence)
    .join(" ");
};

export const FieldLabelContext = createContext<string | undefined>(undefined);

export const useValidationMessage = (message: string | undefined) => {
  useTranslation();
  useSyncExternalStore(
    subscribe,
    () => version,
    () => version,
  );
  const label = useContext(FieldLabelContext);
  return message === undefined ? undefined : translateValidation(message, label);
};
