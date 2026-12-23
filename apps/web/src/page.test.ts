import { test, expect } from "vitest";
import { render } from "svelte/server";
import Page from "./routes/+page.svelte";
import Table from "./lib/components/ui/BarTable.svelte";
import { QueryClient } from "@tanstack/svelte-query";
import { clearPrivateData, refreshVariant } from "./lib/queries/variants";
import { variantQuery } from "./lib/api/client";

test("home title and primary journeys", () => {
  const { body, head } = render(Page);
  expect(head).toContain("EdgeAtlas");
  expect(body).toContain("Explore boards");
  expect(body).toContain("Find a board");
});
test("chart preserves exact values and missingness", () => {
  const { body } = render(Table, {
    props: {
      title: "Memory",
      unit: "bytes",
      rows: [
        { label: "a" },
        { label: "b", value: 0n },
        { label: "c", value: 8589934592n },
      ],
    },
  });
  expect(body).toContain("Unavailable");
  expect(body).toContain("8,589,934,592");
  expect(body).toMatch(/>\s*0\s*</);
});
test("scope cleanup and invalidation retain unrelated public data", async () => {
  const c = new QueryClient();
  const a = variantQuery(" A ").queryKey;
  const b = variantQuery("b").queryKey;
  c.setQueryData(a, 1);
  c.setQueryData(b, 2);
  c.setQueryData(["private", "me"], 3);
  await refreshVariant(c, "a");
  expect(c.getQueryState(a)?.isInvalidated).toBe(true);
  expect(c.getQueryState(b)?.isInvalidated).toBe(false);
  await clearPrivateData(c);
  expect(c.getQueryData(["private", "me"])).toBeUndefined();
  expect(c.getQueryData(b)).toBe(2);
  c.clear();
});
