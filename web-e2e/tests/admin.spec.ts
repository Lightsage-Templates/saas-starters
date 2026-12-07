import { expect, test } from "@playwright/test";

test("admin page shows members and billing", async ({ page }) => {
  await page.goto("/admin");
  await expect(page.getByRole("heading", { name: "Members" })).toBeVisible();
  await expect(page.getByText("dana@acme.com")).toBeVisible();
  await expect(page.getByText(/Business plan/)).toBeVisible();
});
