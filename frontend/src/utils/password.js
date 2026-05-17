export const PASSWORD_REGEX = /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d).{8,}$/;
export const PASSWORD_REQUIREMENTS =
  'Password must be at least 8 characters and include uppercase, lowercase, and a number.';

export function validatePassword(password) {
  return PASSWORD_REGEX.test(password);
}
