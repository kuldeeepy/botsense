// @ts-check
// Pure decision logic. FAIL OPEN: any doubt or error returns false (allow).

// Shopify Functions run in a sandbox with no clock (Date.now() is not the real time), so the Function can
// not judge an entry's age. The collector expires entries after 6 hours and rewrites the list (actions.go).
export const MESSAGE =
  "We couldn't verify this checkout. Please reload the page and try again, or contact the store.";

/**
 * @param {*} input  run-input (cart attribute + shop metafields)
 * @returns {boolean} true only when checkout must be blocked
 */
export function shouldBlock(input) {
  try {
    if (input?.shop?.mode?.value !== "block") return false;

    const token = input?.cart?.attribute?.value;
    if (typeof token !== "string") return false;
    const sid = token.split(".")[0].trim();
    if (!sid) return false;

    const raw = input?.shop?.blocked?.value;
    if (typeof raw !== "string" || !raw) return false;
    const list = JSON.parse(raw);
    if (!Array.isArray(list)) return false;

    for (const e of list) {
      if (!e || typeof e !== "object" || e.sid !== sid) continue;
      if (!Number.isFinite(Number(e.at))) continue; // malformed entry: ignore it
      return true;
    }
    return false;
  } catch {
    return false;
  }
}
