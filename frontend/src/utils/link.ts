/** A stand-in origin: a link that leaves it from here leaves Mina from every page. */
const placeholder = new URL("http://mina.invalid");

/**
 * Whether a link is a path within Mina, which the router opens in place: it starts with `/` and resolves to the same
 * host as the browser reads it, so `//host`, `/\host` and their tab- or newline-split forms are not.
 */
export const isInAppPath = (link: string): boolean => {
  if (!link.startsWith("/")) return false;
  try {
    return new URL(link, placeholder).host === placeholder.host;
  } catch {
    // The constructor rejects a link naming an invalid host, such as `//` or `//[`, which is no path within Mina.
    return false;
  }
};
