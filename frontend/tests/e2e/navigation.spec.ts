import { expect, type Page } from "@playwright/test";
import { test } from "@tests/e2e/test";

const chooseLanding = async (page: Page, target: "last" | "accounts") => {
  const r = await page.request.put("/api/shell/default-page", {
    data: {
      expected_revision: 1,
      value:
        target === "last" ? { kind: "last" } : { kind: "role", role: target },
    },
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
    page.getByRole("heading", { level: 1, name: "Overview" }),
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
          { kind: "role", role: "transactions" },
          { kind: "separator", label: "Reports" },
          { kind: "role", role: "overview" },
        ],
        hidden: [{ kind: "role", role: "templates" }],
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

test("an account destination follows the role and only marks its own account active", async ({
  page,
}) => {
  const account = await page.request.post("/api/accounts", {
    data: {
      account_type: "owned",
      currency: "USD",
      fqn: "cash:Travel:Holiday",
      display_label: "Holiday wallet",
      is_hidden: false,
    },
  });
  expect(account.ok(), await account.text()).toBe(true);
  const { account_id } = (await account.json()) as { account_id: number };
  const shell = await page.request.get("/api/shell");
  expect(shell.ok(), await shell.text()).toBe(true);
  const { navigation } = (await shell.json()) as {
    navigation: { effective: { order: object[] } };
  };
  const layout = await page.request.put("/api/shell/navigation", {
    data: {
      expected_revision: 1,
      value: {
        ...navigation.effective,
        order: [
          ...navigation.effective.order,
          { kind: "role", role: "account", entity: account_id },
        ],
      },
    },
  });
  expect(layout.ok(), await layout.text()).toBe(true);
  await page.goto("/overview");
  const wallet = page
    .getByRole("navigation")
    .getByRole("link", { name: "Holiday wallet" });
  await wallet.hover();
  await expect(page.getByRole("tooltip")).toHaveText(
    "Holiday wallet · cash:Travel:Holiday",
  );
  await wallet.click();
  await expect(page.getByRole("heading", { level: 1 })).toContainText(
    "Holiday wallet",
  );
  await expect(wallet).toHaveAttribute("aria-current", "page");
  const accounts = page.getByRole("link", { name: "Accounts", exact: true });
  await accounts.click();
  await page
    .getByRole("link", { name: "bank:Chase:joint_checking", exact: true })
    .click();
  await expect(page.getByRole("heading", { level: 1 })).toContainText(
    "joint_checking",
  );
  await expect(accounts).toHaveAttribute("aria-current", "page");
  await expect(wallet).not.toHaveAttribute("aria-current", "page");
  const id = "custom_wallet";
  const saved = await page.request.put("/api/pages/" + id, {
    data: {
      id,
      title: "Household wallet",
      scope: { source: "url", entity_kind: "account", scope_kind: "leaf" },
      widgets: [
        {
          id: "summary",
          kind: "account_summary",
          scope: { source: "shell" },
          config: { read_only: true },
        },
      ],
    },
  });
  expect(saved.ok(), await saved.text()).toBe(true);
  const roles = await page.request.put("/api/shell/page-roles", {
    data: { expected_revision: 1, value: { account: id } },
  });
  expect(roles.ok(), await roles.text()).toBe(true);
  await page.reload();
  await wallet.click();
  await expect(page).toHaveURL("/accounts/" + account_id);
  await expect(page.getByRole("heading", { level: 1 })).toHaveText(
    "Household wallet",
  );
  await expect(wallet).toHaveAttribute("aria-current", "page");
});
