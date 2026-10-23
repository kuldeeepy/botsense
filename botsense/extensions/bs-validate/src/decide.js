// @ts-check
// Pure decision logic. FAIL OPEN: any doubt or error returns false (allow).

export const WINDOW_SECONDS = 6 * 60 * 60;
export const MESSAGE =
  "We couldn't verify this checkout. Please reload the page and try again, or contact the store.";

/**
 * @param {*} input  run-input (cart attribute + shop metafields)
 * @param {number} [nowSeconds] unix seconds (injectable for tests)
 * @returns {boolean} true only when checkout must be blocked
 */
export function shouldBlock(input, nowSeconds = Math.floor(Date.now() / 1000)) {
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
      const at = Number(e.at);
      if (!Number.isFinite(at)) continue;
      const age = nowSeconds - at;
      if (age <= WINDOW_SECONDS && age >= -300) return true;
    }
    return false;
  } catch {
    return false;
  }
}
