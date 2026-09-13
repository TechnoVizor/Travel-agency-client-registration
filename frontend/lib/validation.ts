export const EMAIL_RE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/;

export function isEmail(value: string): boolean {
  return EMAIL_RE.test(value.trim());
}

// bcrypt (used server-side) silently truncates/errors past 72 bytes, so this
// mirrors the backend's boundary. Byte length, not `.length` (UTF-16 code
// units), since a password full of multi-byte characters can be under the
// character count but over the byte limit bcrypt actually enforces.
export const PASSWORD_MIN_LENGTH = 8;
export const PASSWORD_MAX_BYTES = 72;

export function passwordByteLength(value: string): number {
  return new TextEncoder().encode(value).length;
}

export type FieldErrors = Record<string, string>;

// Mirrors the link-drop heuristic the API applies server-side, so obvious
// spam is caught before a round trip: a URL in the name, or several URLs
// dropped into the message. Two separate (non-stateful) regexes, reusing
// one `g`-flagged RegExp across both a `.test()` and a `.match()` call would
// leak `lastIndex` state between them.
const URL_LIKE_RE = /https?:\/\/|www\.[a-z0-9-]+\.[a-z]{2,}/i;
const URL_LIKE_RE_GLOBAL = /https?:\/\/|www\.[a-z0-9-]+\.[a-z]{2,}/gi;

export const MESSAGE_MIN_LENGTH = 10;
export const MESSAGE_MAX_LENGTH = 2000;
export const NAME_MAX_LENGTH = 160;

export function looksLikeSpam(name: string, message: string): boolean {
  if (URL_LIKE_RE.test(name)) return true;
  return (message.match(URL_LIKE_RE_GLOBAL)?.length ?? 0) >= 3;
}

// A person's name: letters in any script, spaces, and the handful of marks
// real names use (hyphen, apostrophe, period for initials). No digits, no
// markup characters, which also means something like "<script>" can't be
// typed or pasted in as-is, it just gets stripped down to inert letters.
const NAME_DISALLOWED_RE = /[^\p{L} .'-]/gu;
const NAME_VALID_RE = /^[\p{L} .'-]+$/u;

export function sanitizeName(value: string): string {
  return value.replace(NAME_DISALLOWED_RE, "");
}

export function isValidName(value: string): boolean {
  return NAME_VALID_RE.test(value.trim());
}

// The message field allows normal punctuation and digits (unlike the name
// field), so it can't be locked down to a small character set the same way.
// Strip just `<`/`>`, enough to make it impossible to type or paste in a
// tag, without touching anything a real message would actually use. This is
// defense-in-depth: the backend applies the same stripping independently,
// since this client-side pass is trivially bypassed by calling the API
// directly.
const HTML_ANGLE_BRACKET_RE = /[<>]/g;

export function sanitizeMessage(value: string): string {
  return value.replace(HTML_ANGLE_BRACKET_RE, "");
}
