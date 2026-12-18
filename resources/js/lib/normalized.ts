export const normalized = (text: string) =>
  text
    .toLowerCase()
    .normalize("NFD")
    .replace(/\p{M}/gu, "")
    .replace(/e-mail/g, "email")
    .replace(/[^\p{L}\p{N}]+/gu, " ")
    .trim();
