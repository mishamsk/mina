/** A stand-in origin: a link that leaves it from here leaves Mina from every page. */
const placeholder = new URL("http://mina.invalid");

/**
 * Whether a link is a path within Mina, which the router opens in place: it starts with `/` and resolves to the same
 * host as the browser reads it, so `//host`, `/\host` and their tab- or newline-split forms are not.
 */
export const isInAppPath = (link: string): boolean =>
  link.startsWith("/") &&
  URL.parse(link, placeholder)?.host === placeholder.host;
