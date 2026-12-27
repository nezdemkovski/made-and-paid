export const passwordConfirmationHeader = "X-Password-Confirmation";

export const passwordProtected = {
  headers: { [passwordConfirmationHeader]: "true" },
};
