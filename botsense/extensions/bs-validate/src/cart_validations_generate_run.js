// @ts-check
import { shouldBlock, MESSAGE } from "./decide.js";

/**
 * Never throws; any problem yields no operations (checkout allowed).
 * @param {*} input
 * @returns {{operations: any[]}}
 */
export function cartValidationsGenerateRun(input) {
  try {
    if (!shouldBlock(input)) return { operations: [] };
    return {
      operations: [
        { validationAdd: { errors: [{ message: MESSAGE, target: "$.cart" }] } },
      ],
    };
  } catch {
    return { operations: [] };
  }
}
