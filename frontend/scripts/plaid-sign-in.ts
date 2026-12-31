import { readFile, rm } from "node:fs/promises";
import path from "node:path";

import {
  chromium,
  type Frame,
  type Locator,
  type Page,
} from "@playwright/test";

// Completes Plaid's Sandbox sign-in page while `just plaid-record` waits. The address in the file is a secret: it is read here, opened
// here, and never printed, and neither is an error of the browser, which could name it.
const bank = "First Platypus Bank";
const testLogin = { password: "pass_good", username: "user_good" };
const timeLimit = 3 * 60_000;
const actionLimit = 10_000;
const pause = 1_000;

interface Step {
  act: (found: Locator, frame: Frame) => Promise<void>;
  find: (frame: Frame) => Locator;
  name: string;
}

const press = (found: Locator) => found.click();

// Plaid shows its panes in an order of its own and leaves some out in a repair, so each turn takes the first step that has something
// to do.
const steps: Step[] = [
  {
    act: async (password, frame) => {
      // A repair knows the user already and asks for the password alone.
      const username = frame.getByRole("textbox", {
        name: /user ?name|user id/i,
      });
      if (await username.isVisible()) {
        await username.fill(testLogin.username);
      }
      await password.fill(testLogin.password);
      await password.press("Enter");
    },
    find: (frame) => frame.locator("input[type='password']"),
    name: "the bank's login",
  },
  {
    act: press,
    find: (frame) =>
      frame.getByRole("button", {
        name: /as guest|without saving|without phone|skip/i,
      }),
    name: "the phone number",
  },
  {
    act: async (search, frame) => {
      if ((await search.inputValue()) === "") {
        await search.fill(bank);
      } else {
        // The list comes before Sandbox's banner, which names the bank too and does nothing when pressed.
        await frame.getByText(bank, { exact: true }).first().click();
      }
    },
    find: (frame) =>
      frame
        .getByRole("searchbox")
        .or(frame.getByPlaceholder(/search/i))
        .or(frame.getByLabel(/search/i)),
    name: "the choice of a bank",
  },
  {
    act: async (_, frame) => {
      // The heading has the name first, then the one with a login of its own. The others use OAuth.
      await frame.getByText(bank, { exact: true }).nth(1).click();
    },
    find: (frame) => frame.getByText(/associated institutions/i),
    name: "the choice of the bank's login",
  },
  {
    act: (account) => account.check({ force: true }),
    find: (frame) => frame.getByRole("checkbox", { checked: false }),
    name: "the choice of accounts",
  },
  {
    act: press,
    find: (frame) =>
      frame.getByRole("button", {
        disabled: false,
        name: /^(agree|allow|confirm|connect|continue|done|finish|submit)/i,
      }),
    name: "the next page",
  },
];

let reached = "the first page";

async function takeStep(page: Page): Promise<void> {
  for (const step of steps) {
    for (const frame of page.frames()) {
      const found = step.find(frame).first();
      if (await found.isVisible()) {
        reached = step.name;
        await step.act(found, frame);
        return;
      }
    }
  }
}

async function isFinished(page: Page): Promise<boolean> {
  for (const frame of page.frames()) {
    const farewell = frame.getByText(/safe to close the browser/i).first();
    if (await farewell.isVisible()) {
      return true;
    }
  }
  return false;
}

async function signIn(page: Page, address: string) {
  page.setDefaultTimeout(actionLimit);
  await page.goto(address, { timeout: timeLimit });
  const deadline = Date.now() + timeLimit;
  while (Date.now() < deadline) {
    try {
      if (await isFinished(page)) {
        return;
      }
      await takeStep(page);
    } catch {
      // A pane or its frame can leave while it is being used. The next turn looks again.
    }
    await page.waitForTimeout(pause);
  }
  throw new Error("the time is up");
}

const addressFile = process.argv[2] ?? "";
try {
  const address = await readFile(addressFile, "utf8");
  const browser = await chromium.launch();
  const page = await browser.newPage({
    viewport: { height: 1400, width: 1000 },
  });
  try {
    await signIn(page, address);
  } catch (error) {
    await page.screenshot({
      timeout: timeLimit,
      path: path.join(path.dirname(addressFile), "sign-in-page.png"),
    });
    throw error;
  } finally {
    await browser.close();
  }
  await rm(addressFile);
  process.stdout.write("The sign-in is complete.\n");
} catch {
  process.stdout.write(
    `The sign-in stopped at ${reached}. If a page was open, its picture is beside the address file.\n`,
  );
  process.exitCode = 1;
}
