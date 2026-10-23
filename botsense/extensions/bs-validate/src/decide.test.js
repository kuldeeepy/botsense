import { test } from "node:test";
import assert from "node:assert/strict";
import { shouldBlock } from "./decide.js";
import { cartValidationsGenerateRun } from "./cart_validations_generate_run.js";

const NOW = 1_800_000_000;
const mk = (o = {}) => ({
  cart: { attribute: { value: "abc.sig123" } },
  shop: {
    mode: { value: "block" },
    blocked: { value: JSON.stringify([{ sid: "abc", at: NOW - 60 }]) },
  },
  ...o,
});
const shop = (s) => ({ shop: { ...mk().shop, ...s } });

test("blocks listed sid in block mode", () => assert.equal(shouldBlock(mk()), true));
test("sid without dot works", () =>
  assert.equal(shouldBlock(mk({ cart: { attribute: { value: "abc" } } })), true));
for (const m of ["off", "shadow", "", "BLOCK", undefined])
  test(`allows mode ${m}`, () =>
    assert.equal(shouldBlock(mk(shop({ mode: m === undefined ? null : { value: m } }))), false));
test("allows missing mode", () => assert.equal(shouldBlock(mk(shop({ mode: undefined }))), false));
test("allows unlisted sid", () =>
  assert.equal(shouldBlock(mk({ cart: { attribute: { value: "zzz.s" } } })), false));
test("ignores the entry's age: the sandbox has no clock, the collector expires entries", () =>
  assert.equal(
    shouldBlock(mk(shop({ blocked: { value: JSON.stringify([{ sid: "abc", at: 1 }]) } }))),
    true));
for (const v of [null, undefined, "", "  ", ".sig", 5, {}])
  test(`allows bad _bs ${JSON.stringify(v)}`, () =>
    assert.equal(shouldBlock(mk({ cart: { attribute: v === null ? null : { value: v } } })), false));
for (const v of ["{not json", "null", "{}", '"x"', "[1,null,{}]", '[{"sid":"abc","at":"x"}]', '[{"sid":"abc"}]'])
  test(`allows bad metafield ${v}`, () =>
    assert.equal(shouldBlock(mk(shop({ blocked: { value: v } }))), false));
test("never throws on garbage input", () => {
  for (const i of [undefined, null, 1, "x", [], { cart: 1, shop: 2 }, { get shop() { throw new Error("x"); } }])
    assert.equal(shouldBlock(i), false);
});
test("run output shape", () => {
  assert.deepEqual(cartValidationsGenerateRun(null), { operations: [] });
  const out = cartValidationsGenerateRun({
    ...mk(),
    shop: { ...mk().shop, blocked: { value: JSON.stringify([{ sid: "abc", at: Math.floor(Date.now() / 1000) }]) } },
  });
  assert.equal(out.operations[0].validationAdd.errors[0].target, "$.cart");
  assert.ok(!JSON.stringify(out).includes("abc"));
});
