// Turns a running demo server into the household of the example report: five years of history up to the demo's
// anchor date, CPI months for those years, and the page in page.json. `just report-demo` runs it.
//
// Usage: node seed.mjs <server URL> <CPI port> <anchor date> [pin]
//
// The server loads CPI from http://127.0.0.1:<CPI port>, which this script answers while it runs. With `pin` the
// stored page takes the anchor date for today, so the same date always gives the same report.
import { readFile } from "node:fs/promises";
import { createServer } from "node:http";

const [server, cpiPort, anchor, pin] = process.argv.slice(2);
const pageID = "custom_household_spending";

// Dates are civil dates written YYYY-MM-DD and months are counted from year zero, so no time zone matters.
const monthOf = (date) => Number(date.slice(0, 4)) * 12 + Number(date.slice(5, 7)) - 1;
const pad = (number) => String(number).padStart(2, "0");
const dateIn = (month, day) => `${Math.floor(month / 12)}-${pad((month % 12) + 1)}-${pad(day)}`;
const daysIn = (month) => new Date(Date.UTC(Math.floor(month / 12), (month % 12) + 1, 0)).getUTCDate();
const daysLater = (date, days) => new Date(Date.parse(date) + days * 86_400_000).toISOString().slice(0, 10);

const anchorMonth = monthOf(anchor);
// The page's cutoff is the end of the last whole month. Its year is the last of the five.
const lastWholeMonth = anchorMonth - 1;
const reportYear = Math.floor(lastWholeMonth / 12);
const firstMonth = (reportYear - 4) * 12;

async function api(method, path, body) {
  const response = await fetch(`${server}/api${path}`, {
    method,
    headers: { "content-type": "application/json" },
    body: body && JSON.stringify(body),
  });
  const text = await response.text();
  if (!response.ok) throw new Error(`${method} ${path}: ${response.status} ${text}`);
  return JSON.parse(text);
}

const query = async (sql) => (await api("POST", "/pages/sql/preview", { display: "table", query: sql })).rows;

async function waitForServer() {
  for (let attempt = 0; attempt < 120; attempt++) {
    try {
      return await api("GET", "/health");
    } catch {
      await new Promise((resolve) => setTimeout(resolve, 250));
    }
  }
  throw new Error(`no answer from ${server}`);
}

// ---------------------------------------------------------------- accounts, categories and tags

const newAccounts = [
  { fqn: "bank:Ally:checking", account_type: "owned" },
  { fqn: "employers:LakesideSchool:salary", account_type: "flow" },
  { fqn: "insurer:HarborHealth", account_type: "flow" },
  { fqn: "merchant:FiberLine", account_type: "flow" },
  { fqn: "merchant:LittleOaks", account_type: "flow" },
].map((account) => ({ ...account, currency: "USD" }));

const newCategories = [
  "Family:Activities",
  "Family:Childcare",
  "Health:Insurance",
  "Housing:Improvements",
  "Housing:Internet",
  "Housing:Repairs",
  "Shopping:Clothing",
  "Shopping:Furniture",
  "Transport:Bike",
  "Transport:Insurance",
].map((fqn) => ({ fqn, economic_intent: "expense" }));

const roofTag = "Projects:Roof repair";
const tripTag = (place, back) => `Trips:Vacation:${place}${reportYear - back}`;

// Returns the ID of every entity of one kind by its path, creating the ones the demo lacks.
async function idsByPath(plural, idField, wanted) {
  const listed = await api("GET", `/${plural}?limit=200`);
  const ids = new Map(listed[plural].map((entity) => [entity.fqn, entity[idField]]));
  for (const entity of wanted) {
    if (!ids.has(entity.fqn)) ids.set(entity.fqn, (await api("POST", `/${plural}`, entity))[idField]);
  }
  return ids;
}

// ---------------------------------------------------------------- what the household did

const checking = "bank:Chase:joint_checking";
const secondChecking = "bank:Ally:checking";
const anyMerchant = "merchant:unspecified";

// An entry moves cents from one account to another. A category sits on the record of the account outside the household.
const spend = (date, category, dollars, memo, { merchant = anyMerchant, tag = "Shared:Family", from = checking } = {}) => ({
  date,
  memo,
  tag,
  legs: [
    { account: from, cents: -Math.round(dollars * 100) },
    { account: merchant, cents: Math.round(dollars * 100), category },
  ],
});
const earn = (date, category, dollars, memo, payer, into = checking) => ({
  date,
  memo,
  tag: "Income",
  legs: [
    { account: into, cents: Math.round(dollars * 100) },
    { account: payer, cents: -Math.round(dollars * 100), category },
  ],
});

// How a year's everyday prices and habits compare with the report's own year, the newest first.
const yearLevel = [0.985, 1.01, 0.915, 0.95, 0.885];
// What each calendar month adds to or takes from the usual month, January first.
const everyday = [0.96, 0.94, 0.99, 0.99, 1.0, 1.01, 1.03, 1.0, 0.98, 0.99, 1.04, 1.12];
const energy = [1.35, 1.3, 1.1, 0.85, 0.75, 0.9, 1.15, 1.15, 0.9, 0.8, 1.0, 1.25];

// The household's general spending in dollars a month, spread over the listed days.
const general = [
  { category: "Food:Groceries", merchant: "merchant:TraderJoes", memo: "Groceries", dollars: 1150, days: [3, 9, 15, 21, 27], season: everyday, recently: 380 },
  { category: "Food:Restaurants", memo: "Dinner out", dollars: 420, days: [6, 17, 25], season: everyday },
  { category: "Food:Coffee", merchant: "merchant:BlueBottle", memo: "Coffee", dollars: 60, days: [5, 19], season: everyday },
  { category: "Housing:Utilities", merchant: "merchant:ConEd", memo: "Gas and electric", dollars: 380, days: [12], season: energy, recently: 260 },
  { category: "Housing:Internet", merchant: "merchant:FiberLine", memo: "Internet and phones", dollars: 165, days: [8] },
  { category: "Family:Childcare", merchant: "merchant:LittleOaks", memo: "After-school care", dollars: 1900, days: [1] },
  { category: "Family:Activities", memo: "Swim and music lessons", dollars: 320, days: [4, 18], season: everyday },
  { category: "Health:Insurance", merchant: "insurer:HarborHealth", memo: "Health insurance", dollars: 640, days: [2] },
  { category: "Health:Pharmacy", merchant: "merchant:CVS", memo: "Pharmacy", dollars: 90, days: [14] },
  { category: "Transport:Fuel", merchant: "merchant:Shell", memo: "Fuel", dollars: 210, days: [7, 22], season: everyday },
  { category: "Transport:Transit", merchant: "merchant:MTA", memo: "Transit passes", dollars: 95, days: [2] },
  { category: "Transport:Insurance", merchant: "insurer:StateFarm", memo: "Car insurance", dollars: 185, days: [16] },
  { category: "Shopping:Household", merchant: "merchant:Target", memo: "Household goods", dollars: 380, days: [10, 24], season: everyday },
  { category: "Shopping:Clothing", memo: "Clothes", dollars: 260, days: [20], season: everyday, recently: 210 },
  { category: "Entertainment:Streaming", merchant: "merchant:Netflix", memo: "Streaming", dollars: 55, days: [11] },
  { category: "Entertainment:Books", merchant: "merchant:PowellsBooks", memo: "Books", dollars: 110, days: [23], season: everyday },
];

// Trips and purchases by how many years before the report's year they happened: month, day, category, dollars, memo.
const trips = [
  [
    ["Lisbon", 2, 12, "Travel:Vacation", 2140, "Lisbon flights"],
    ["Lisbon", 3, 9, "Travel:Vacation", -180, "Lisbon fare change credit"],
    ["Lisbon", 4, 18, "Travel:Vacation", 1890, "Lisbon hotel"],
    ["Lisbon", 4, 21, "Family:Activities", 410, "Lisbon sailing day"],
    ["Lisbon", 4, 23, "Shopping:Clothing", 365, "Lisbon market finds"],
    ["Lisbon", 4, 24, "Food:Restaurants", 392.4, "Lisbon restaurants"],
    ["Lisbon", 4, 25, "Travel:Transit", 143.2, "Lisbon trains"],
    ["Tokyo", 8, 22, "Travel:Vacation", 4630.15, "Tokyo flights"],
    [null, 7, 8, "Family:Activities", 1950, "Beach house week, cottage rental"],
    [null, 7, 10, "Food:Groceries", 410, "Beach house groceries"],
    [null, 7, 11, "Family:Activities", 380, "Beach house boat day"],
    [null, 7, 13, "Food:Restaurants", 150, "Beach house clambake"],
    [null, 1, 24, "Travel:Vacation", 780, "Ski weekend"],
    [null, 5, 16, "Travel:Vacation", 2080, "Weekend in Vermont"],
    [null, 9, 12, "Travel:Transit", 2143.3, "Family visit flights"],
    [null, 11, 19, "Travel:Transit", 1690, "Holiday flights"],
    [null, 12, 21, "Travel:Vacation", 1240, "Holiday cabin"],
  ],
  [
    ["MexicoCity", 3, 5, "Travel:Vacation", 2210, "Mexico City flights"],
    ["MexicoCity", 3, 22, "Travel:Vacation", 2380.06, "Mexico City hotel"],
    ["MexicoCity", 3, 25, "Food:Restaurants", 640, "Mexico City restaurants"],
    ["MexicoCity", 3, 26, "Family:Activities", 420, "Mexico City museums"],
    ["Seattle", 8, 3, "Travel:Vacation", 1980, "Seattle flights"],
    ["Seattle", 8, 14, "Travel:Vacation", 2160, "Seattle hotel"],
    [null, 7, 9, "Travel:Vacation", 2740, "Beach house week"],
    [null, 5, 23, "Travel:Transit", 1890, "Family visit flights"],
    [null, 10, 11, "Travel:Vacation", 1968, "Weekend in Maine"],
    [null, 11, 18, "Travel:Transit", 1634.68, "Holiday flights"],
    [null, 12, 20, "Travel:Vacation", 1500, "Holiday cabin"],
  ],
  [
    ["Reykjavik", 4, 2, "Travel:Vacation", 4380, "Reykjavik flights"],
    ["Reykjavik", 6, 14, "Travel:Vacation", 3960.72, "Reykjavik hotel"],
    ["Reykjavik", 6, 17, "Travel:Dining", 1140, "Reykjavik restaurants"],
    ["Reykjavik", 6, 18, "Family:Activities", 980, "Reykjavik whale watching"],
    ["Rome", 7, 6, "Travel:Vacation", 3890, "Rome flights"],
    ["Rome", 9, 12, "Travel:Vacation", 2644, "Rome apartment"],
    ["Rome", 9, 15, "Travel:Dining", 720, "Rome restaurants"],
    [null, 8, 7, "Travel:Vacation", 1890, "Beach house week"],
    [null, 11, 20, "Travel:Transit", 2206.33, "Holiday flights"],
    [null, 12, 22, "Travel:Vacation", 2000, "Holiday cabin"],
  ],
  [
    ["Denver", 1, 30, "Travel:Vacation", 1480.15, "Denver flights"],
    ["Denver", 2, 18, "Travel:Vacation", 1910, "Denver hotel"],
    [null, 7, 10, "Travel:Vacation", 2650, "Beach house week"],
    [null, 5, 25, "Travel:Transit", 1890, "Family visit flights"],
    [null, 9, 16, "Travel:Vacation", 1860, "Weekend in Vermont"],
    [null, 11, 21, "Travel:Transit", 1840.73, "Holiday flights"],
  ],
  [
    ["Montreal", 5, 4, "Travel:Vacation", 2310.4, "Montreal flights"],
    ["Montreal", 6, 12, "Travel:Vacation", 2480, "Montreal hotel"],
    ["Montreal", 6, 15, "Travel:Dining", 640, "Montreal restaurants"],
    [null, 8, 5, "Travel:Vacation", 4200, "Lake cabin fortnight"],
    [null, 8, 9, "Travel:Vacation", 780, "Lake cabin boat"],
    [null, 3, 18, "Travel:Transit", 1890, "Family visit flights"],
    [null, 9, 23, "Travel:Vacation", 1912, "Weekend in Maine"],
    [null, 11, 17, "Travel:Transit", 1691.9, "Holiday flights"],
    [null, 12, 19, "Travel:Vacation", 1000, "Holiday cabin"],
  ],
];
const purchases = [
  [
    [2, 11, "Housing:Improvements", 6240, "Heat pump"],
    [5, 20, "Shopping:Furniture", 1149.99, "Standing desk"],
    [9, 14, "Shopping:Household", 2210.5, "Dishwasher"],
  ],
  [],
  [
    [3, 16, "Housing:Improvements", 2190.4, "Garage door"],
    [8, 22, "Housing:Improvements", 4112, "Fence"],
    [12, 6, "Shopping:Furniture", 1098, "Sofa"],
  ],
  [
    [4, 8, "Transport:Bike", 3480, "E-bike"],
    [6, 12, "Housing:Repairs", 2400, "Roof repair deposit", roofTag],
    [6, 27, "Housing:Repairs", 1985.4, "Roofing materials", roofTag],
    [7, 8, "Housing:Repairs", 2750, "Roofing crew, first half", roofTag],
    [7, 19, "Shopping:Household", 214.35, "Tarps and skylight seal", roofTag],
    [8, 14, "Housing:Repairs", 2750, "Roofing crew, second half", roofTag],
    [9, 5, "Housing:Repairs", 1021, "Gutters", roofTag],
    [9, 18, "Housing:Repairs", 300, "Roof inspection", roofTag],
  ],
  [],
];

// A steady wobble between -1 and 1, so amounts look lived-in and every run agrees.
function wobble(key) {
  let hash = 2166136261;
  for (const character of key) hash = Math.imul(hash ^ character.codePointAt(0), 16777619);
  return ((hash >>> 0) % 2001) / 1000 - 1;
}

// What the demo household already did, which this history tops up and never repeats.
async function demoRecorded() {
  const months = await query(
    "SELECT strftime(date, '%Y-%m') || ' ' || category, CAST(sum(coalesce(net_spend, net_income)) AS DECIMAL(18,2)) AS usd FROM records WHERE net_spend IS NOT NULL OR net_income IS NOT NULL GROUP BY 1",
  );
  const [[firstPayday]] = await query("SELECT min(date) AS day FROM records WHERE memo = 'Acme payroll'");
  return { spent: new Map(months.map(([key, usd]) => [key, Number(usd)])), firstPayday };
}

function history(demo) {
  const entries = [];
  const already = (month, category) => demo.spent.get(`${dateIn(month, 1).slice(0, 7)} ${category}`) ?? 0;
  for (let month = firstMonth; month <= anchorMonth; month++) {
    const back = Math.max(0, reportYear - Math.floor(month / 12));
    for (const { category, merchant, memo, dollars, days, season, recently = 0 } of general) {
      const usual = dollars * yearLevel[back] * (season?.[month % 12] ?? 1);
      const wanted = usual * (1 + 0.03 * wobble(`${month} ${category}`)) + (month > lastWholeMonth - 3 ? recently : 0);
      const share = (wanted - already(month, category)) / days.length;
      if (share < 5) continue;
      for (const day of days) {
        entries.push(spend(dateIn(month, day), category, share * (1 + 0.1 * wobble(`${month} ${day} ${category}`)), memo, { merchant }));
      }
    }
    if (!already(month, "Housing:Mortgage:Interest")) entries.push(mortgage(dateIn(month, 5)));
    for (const day of [15, daysIn(month)]) {
      entries.push(earn(dateIn(month, day), "Income:Salary", 1180 * 0.97 ** back, "Lakeside payroll", "employers:LakesideSchool:salary", secondChecking));
    }
    const freelance = [1180, 890, 760, 700, 640][back] - already(month, "Income:Freelance");
    if (freelance > 50) entries.push(earn(dateIn(month, 20), "Income:Freelance", freelance, "Freelance design", "clients:NorthstarDesign"));
  }
  for (let date = daysLater(demo.firstPayday, -14); monthOf(date) >= firstMonth; date = daysLater(date, -14)) {
    const back = Math.max(0, reportYear - Number(date.slice(0, 4)));
    entries.push(earn(date, "Income:Salary", 3250 * 0.97 ** back, "Acme payroll", "employers:Acme:salary"));
  }
  for (let back = 0; back < 5; back++) {
    const on = (month, day) => `${reportYear - back}-${pad(month)}-${pad(day)}`;
    entries.push(earn(on(3, 14), "Income:Bonus", [20000, 18500, 17000, 15000, 12000][back], "Annual bonus", "employers:Acme:salary"));
    for (const [place, month, day, category, dollars, memo] of trips[back]) {
      entries.push(spend(on(month, day), category, dollars, memo, { from: secondChecking, tag: place ? tripTag(place, back) : undefined }));
    }
    for (const [month, day, category, dollars, memo, tag] of purchases[back]) {
      entries.push(spend(on(month, day), category, dollars, memo, { from: secondChecking, tag }));
    }
  }
  return entries.filter((entry) => entry.date <= anchor).sort((a, b) => a.date.localeCompare(b.date));
}

const mortgage = (date) => ({
  date,
  memo: "Mortgage payment",
  tag: "Shared:Family",
  legs: [
    { account: checking, cents: -300000 },
    ...Object.entries({ Principal: 220000, Interest: 45000, Escrow: 25000, Insurance: 10000 }).map(([part, cents]) => ({
      account: "bank:Rocket:mortgage",
      cents,
      category: `Housing:Mortgage:${part}`,
    })),
  ],
});

async function record(entries) {
  const accounts = await idsByPath("accounts", "account_id", newAccounts);
  const categories = await idsByPath("categories", "category_id", newCategories);
  const tags = await idsByPath("tags", "tag_id", [...new Set(entries.map((entry) => entry.tag))].map((fqn) => ({ fqn })));
  for (const { date, memo, tag, legs } of entries) {
    await api("POST", "/transactions", {
      initiated_date: date,
      records: legs.map(({ account, cents, category }) => ({
        account_id: accounts.get(account),
        category_id: category && categories.get(category),
        tag_ids: [tags.get(tag)],
        currency: "USD",
        amount: (cents / 100).toFixed(2),
        amount_usd: (cents / 100).toFixed(2),
        memo,
        // Only an account the household or a person holds settles; money at a merchant does not.
        settlement: category ? null : { status: "posted" },
        reconciliation_status: "reconciled",
        source: "manual",
      })),
    });
  }
}

// ---------------------------------------------------------------- CPI months

// The demo generator's own invented index, carried back. It publishes every month before the anchor's.
function cpiValue(month) {
  const offset = month - (anchorMonth - 12);
  return ((310000 + 813 * offset + 97 * (((offset % 4) + 4) % 4)) / 1000).toFixed(3);
}

// Answers one request of the BLS Public Data API.
function cpiAnswer({ seriesid: [seriesID], startyear, endyear }) {
  const data = [];
  const message = [];
  for (let year = Number(endyear); year >= Number(startyear); year--) {
    const months = Array.from({ length: 12 }, (_, index) => year * 12 + index).filter((month) => month >= firstMonth && month < anchorMonth);
    if (!months.length) message.push(`No Data Available for Series ${seriesID} Year: ${year}`);
    for (const month of months.reverse()) {
      data.push({ year: String(year), period: `M${pad((month % 12) + 1)}`, value: cpiValue(month), footnotes: [{}] });
    }
  }
  return { status: "REQUEST_SUCCEEDED", responseTime: 1, message, Results: { series: [{ seriesID, data }] } };
}

async function loadCPI() {
  const provider = createServer(async (request, response) => {
    let body = "";
    for await (const chunk of request) body += chunk;
    response.setHeader("content-type", "application/json");
    response.end(JSON.stringify(cpiAnswer(JSON.parse(body))));
  });
  await new Promise((resolve, reject) => provider.once("error", reject).listen(Number(cpiPort), "127.0.0.1", resolve));
  try {
    const runs = "/background-operations/inflation-index-loading/runs";
    const started = await api("POST", runs);
    let run;
    do {
      await new Promise((resolve) => setTimeout(resolve, 100));
      run = await api("GET", `${runs}/${started.operation_run_id}`);
    } while (run.outcome === "running");
    if (run.outcome !== "succeeded") throw new Error(`CPI loading ${run.outcome}: ${run.error}`);
  } finally {
    provider.closeAllConnections();
    provider.close();
  }
}

// ---------------------------------------------------------------- the page

async function storePage() {
  const page = JSON.parse(await readFile(new URL("page.json", import.meta.url), "utf8"));
  if (pin) {
    const dates = page.variables.find((variable) => variable.id === "dates");
    dates.sql = dates.sql.replace("$today", `DATE '${anchor}'`);
  }
  await api("PUT", `/pages/${pageID}`, page);
}

await waitForServer();
const entries = history(await demoRecorded());
await record(entries);
await loadCPI();
await storePage();
console.log(`Household spending: ${server}/pages/${pageID} with ${entries.length} transactions added up to ${anchor}`);
