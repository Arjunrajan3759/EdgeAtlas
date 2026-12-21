import { test, expect } from "vitest";
import { render } from "svelte/server";
import Page from "./routes/+page.svelte";
test("startup page", () => {
  expect(render(Page).body).toContain("EdgeAtlas");
});
