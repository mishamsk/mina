import { expect } from "@playwright/test";
import { test } from "@tests/e2e/test";

test.use({ backendDemo: true });

test("a demo household settles its bank import", async ({ page }) => {
  await page.goto("/status");
  await page.getByRole("link", { name: /^Settings.*needs attention$/ }).click();
  await page.getByRole("tab", { name: "Plaid" }).click();

  const chase = page.getByRole("region", { name: "Chase" });
  const amex = page.getByRole("region", { name: "American Express" });
  await expect(chase).toContainText("Healthy");
  await expect(amex).toContainText("Needs repair");

  const checking = chase.getByRole("row", { name: /^Total Checking/ });
  await expect(checking).toContainText("joint_checking");
  await checking.getByRole("button", { name: "Change" }).click();
  const editor = page.getByRole("dialog", { name: /^Total Checking/ });
  const firstDay = editor.getByLabel("First day");
  await expect(firstDay).toHaveValue("2026-05-04");
  await editor
    .getByRole("combobox", { name: "Mina account" })
    .fill("bank:Ally:emergency_savings");
  await expect(editor).toContainText("the day after this account’s newest");
  await firstDay.fill("2026-05-10");
  await editor.getByRole("button", { name: "Save" }).click();
  await expect(editor).toHaveCount(0);
  await expect(checking).toContainText("emergency_savings");
  await expect(checking).toContainText("May 10");

  const sapphire = chase.getByRole("row", { name: /^Sapphire Preferred/ });
  await sapphire.getByRole("button", { name: "Unlink" }).click();
  await expect(sapphire).toContainText("Undecided");
  await expect(sapphire.getByRole("button", { name: "Map" })).toBeVisible();
});
