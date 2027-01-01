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

  await page.getByRole("link", { name: /^Review · \d+ waiting$/ }).click();
  const links = page.getByTestId("match-link");
  const paid = links.filter({ hasText: "Acme payroll" });
  await expect(paid).toContainText("Matches an entry");
  await expect(paid).toContainText("Exact");
  await paid.getByRole("button", { name: "Approve" }).click();
  await expect(paid).toHaveCount(0);
  const duplicate = links.filter({ hasText: "Possible duplicate" });
  await duplicate.getByRole("button", { name: "Reject" }).click();
  await expect(duplicate).toHaveCount(0);

  const lines = page.getByRole("table");
  const coffee = lines.getByRole("row").filter({ hasText: "Blue Bottle" });
  await expect(coffee).toContainText("Suggested: Food:Coffee, as on May 15");
  await coffee.getByRole("button", { name: "Accept" }).click();
  await expect(coffee).toHaveCount(0);
  const pharmacy = lines.getByRole("row").filter({ hasText: "Pharmacy" });
  await pharmacy.getByRole("button", { name: "Confirm" }).click();
  await expect(pharmacy).toHaveCount(0);

  await lines.getByText("GREENMARKET GRAND ARMY PLZ").click();
  const details = page.getByTestId("transaction-bank-details");
  await expect(details).toContainText("FOOD_AND_DRINK_GROCERIES");
  await page.keyboard.press("Escape");
  await expect(details).toHaveCount(0);

  const salary = lines.getByRole("row").filter({ hasText: "+3,250.00" });
  await expect(salary).toHaveCount(0);
  await page.getByRole("button", { name: "Approved" }).click();
  await paid
    .filter({ hasText: "May 29" })
    .getByRole("button", { name: "Split apart" })
    .click();
  await page
    .getByRole("alertdialog")
    .getByRole("button", { name: "Split apart" })
    .click();
  await expect(salary).toHaveCount(1);
  await page.goto("/transactions?filter=amount=3250 and initiated=2026-05-29");
  await expect(salary).toHaveCount(2);
});
