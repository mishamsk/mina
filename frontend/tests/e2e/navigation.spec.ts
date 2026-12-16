import { expect, type Page } from "@playwright/test";
import { test } from "@tests/e2e/test";

const chooseLanding = async (page: Page, target: string) => {
  const r = await page.request.put("/api/shell/default-page", {
    data: { expected_revision: 1, value: { target } },
  });
  expect(r.ok(), await r.text()).toBe(true);
};

test("a named landing replaces root and leaves explicit entry and Back intact", async ({
  page,
}) => {
  await chooseLanding(page, "accounts");
  await page.goto("/members");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(/Members/i);
  await page.goto("/?entry=new");
  await expect(page).toHaveURL(/\/accounts$/);
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await page.goBack();
  await expect(page).toHaveURL(/\/members$/);
  await page.goto("/overview?entry=new");
  await expect(
    page.getByRole("dialog", { name: "Transaction editor" }),
  ).toBeVisible();
  await page.keyboard.press("Escape");
  await expect(
    page.getByRole("link", { name: "Transactions", exact: true }),
  ).toBeFocused();
});

test("last opens a cleared filter without the editor or unrelated parameters", async ({
  page,
}) => {
  await chooseLanding(page, "last");
  await page.goto(
    "/transactions?q=&class=spend&class=income&entry=new&other=value#unused",
  );
  await expect(
    page.getByRole("dialog", { name: "Transaction editor" }),
  ).toBeVisible();
  await page.goto("/");
  await expect(page).toHaveURL(/\/transactions\?q=&class=spend&class=income$/);
  await expect(page.getByRole("dialog")).toHaveCount(0);
  await expect(
    page.locator('[data-transaction-row="true"]').first(),
  ).toBeVisible();
});

test("compact navigation uses configured names and the palette includes omitted pages", async ({
  page,
}) => {
  await page.setViewportSize({ width: 390, height: 844 });
  const rename = await page.request.put("/api/pages/overview", {
    data: {
      id: "overview",
      title: "Snapshot",
      widgets: [{ id: "funds", kind: "balances", config: {} }],
    },
  });
  expect(rename.ok(), await rename.text()).toBe(true);
  const layout = await page.request.put("/api/shell/navigation", {
    data: {
      expected_revision: 1,
      value: {
        order: [
          { kind: "page", page_id: "transactions" },
          { kind: "separator", label: "Reports" },
          { kind: "page", page_id: "overview" },
        ],
        hidden: ["templates"],
        show_featured_balances: false,
      },
    },
  });
  expect(layout.ok(), await layout.text()).toBe(true);
  await page.goto("/templates");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(
    /Templates/i,
  );
  await page.getByRole("button", { name: "Navigation", exact: true }).click();
  await expect(
    page
      .getByRole("dialog", { name: "Navigation" })
      .getByText("Reports", { exact: true }),
  ).toBeVisible();
  await expect(page.getByTestId("featured-balance-strip")).toHaveCount(0);
  await page.getByRole("link", { name: "Snapshot" }).click();
  await expect(page).toHaveURL(/\/overview$/);
  await page.keyboard.press("Control+k");
  await expect(page.getByRole("option", { name: /Snapshot/ })).toBeVisible();
  await expect(page.getByRole("option", { name: /Templates/ })).toHaveCount(0);
  await page.getByRole("option", { name: /Members/ }).click();
  await expect(page).toHaveURL(/\/members$/);
});

test("last follows Back to a filtered document", async ({ page }) => {
  await chooseLanding(page, "last");
  await page.goto("/accounts?type=party&nonzero=false");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(/Accounts/i);
  await page.goto("/members");
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(/Members/i);
  await page.goBack();
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(/Accounts/i);
  await page.goto("/");
  await expect(page).toHaveURL(/\/accounts\?type=party&nonzero=false$/);
});

test("last restores a canonical register and reselecting a restored group preserves Back", async ({
  page,
}) => {
  await chooseLanding(page, "last");
  const account = await page.request.post("/api/accounts", {
    data: {
      account_type: "owned",
      currency: "USD",
      fqn: "Joint household:Wallet",
      is_hidden: false,
    },
  });
  expect(account.ok(), await account.text()).toBe(true);
  const { account_id } = (await account.json()) as { account_id: number };
  await page.goto(`/accounts/00${account_id}?page=2`);
  await expect(page.getByRole("heading", { level: 1 })).toContainText("Wallet");
  await page.goto("/");
  await expect(page).toHaveURL(`/accounts/${account_id}?page=2`);
  const opener = page.getByRole("button", { name: "Command palette" });
  const selectGroup = async () => {
    await opener.press("Enter");
    await page
      .getByRole("combobox", { name: "Command search" })
      .fill("Joint household");
    await page
      .getByRole("option", { name: /Account group Joint household/ })
      .click();
  };
  await selectGroup();
  const group = "/accounts/group?prefix=Joint%20household";
  await expect(page).toHaveURL(group);
  await expect(page.getByTestId("account-group-subtotals")).toBeVisible();
  await page.goto("/");
  await expect(page).toHaveURL(group);
  await selectGroup();
  await expect(opener).toBeFocused();
  await page.goBack();
  await expect(page).toHaveURL(group);
  await page.goBack();
  await expect(page).toHaveURL(`/accounts/${account_id}?page=2`);
});
