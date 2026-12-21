import { test, expect } from "@playwright/test";
test("startup", async ({ page }) => {
  await page.goto("/");
  await expect(page.getByRole("heading", { name: "EdgeAtlas" })).toBeVisible();
});
