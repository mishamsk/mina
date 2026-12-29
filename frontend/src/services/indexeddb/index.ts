import {
  type DBSchema,
  type IDBPDatabase,
  type IDBPTransaction,
  openDB,
} from "idb";

import type { PageRead } from "@/models/page-definition";
import type { PageRole } from "@/models/page-routes";
import type { TransactionEntryDraft, UiPreferences } from "@/models/ui-state";

export interface StoredTransactionEntryDraft {
  readonly draft: TransactionEntryDraft;
}

type TransactionEntryDraftStorageValue =
  StoredTransactionEntryDraft | TransactionEntryDraft;

type VisitParams = [string, string][];
export type Visit =
  | { kind: "system"; path: "/status" | "/settings" }
  | ((
      | { kind: "role"; role: PageRole; entity?: number | string }
      | { kind: "page" }
    ) & {
      pageRead: PageRead;
      inputs: VisitParams;
      params: VisitParams;
    });

interface MinaUiDb extends DBSchema {
  readonly transaction_entry_draft: {
    readonly key: "transaction-entry";
    readonly value: TransactionEntryDraftStorageValue;
  };
  readonly ui_preferences: {
    readonly key: "preferences" | "last-location";
    readonly value: UiPreferences | Visit;
  };
}

const databaseName = "mina-ui-state";
const databaseVersion = 3;
const legacySpendEntryKey = "spend-entry";
const legacySpendEntryStoreName = "spend_entry_draft";
const preferencesKey = "preferences";
const transactionEntryKey = "transaction-entry";
const transactionEntryStoreName = "transaction_entry_draft";

let databasePromise: Promise<IDBPDatabase<MinaUiDb>> | undefined;

const migrateTransactionEntryDraftStore = (
  database: IDBPDatabase<MinaUiDb>,
  transaction: IDBPTransaction<unknown, string[], "versionchange">,
): void => {
  const storeNames = database.objectStoreNames as DOMStringList;
  if (storeNames.contains(transactionEntryStoreName)) {
    return;
  }

  if (!storeNames.contains(legacySpendEntryStoreName)) {
    database.createObjectStore(transactionEntryStoreName);
    return;
  }

  const draftStore = transaction.objectStore(legacySpendEntryStoreName);
  draftStore.name = transactionEntryStoreName;

  void draftStore
    .get(legacySpendEntryKey)
    .then((legacyDraft: unknown) => {
      if (!legacyDraft) {
        return undefined;
      }

      return draftStore
        .put(
          legacyDraft as TransactionEntryDraftStorageValue,
          transactionEntryKey,
        )
        .then(() => draftStore.delete(legacySpendEntryKey));
    })
    .catch(() => {
      transaction.abort();
    });
};

const openMinaUiDb = (): Promise<IDBPDatabase<MinaUiDb>> => {
  databasePromise ??= openDB<MinaUiDb>(databaseName, databaseVersion, {
    upgrade(database, oldVersion, _newVersion, transaction) {
      if (oldVersion < 1) {
        database.createObjectStore("ui_preferences");
      }
      if (oldVersion < 3) {
        migrateTransactionEntryDraftStore(
          database,
          transaction as unknown as IDBPTransaction<
            unknown,
            string[],
            "versionchange"
          >,
        );
      }
    },
  });

  return databasePromise;
};

export const readUiPreferences = async (): Promise<
  UiPreferences | undefined
> => {
  const database = await openMinaUiDb();
  const value = await database.get("ui_preferences", preferencesKey);
  return value && !("kind" in value) ? value : undefined;
};

export const writeUiPreferences = async (
  preferences: UiPreferences,
): Promise<void> => {
  const database = await openMinaUiDb();
  await database.put("ui_preferences", preferences, preferencesKey);
};

export const readTransactionEntryDraft = async (): Promise<
  TransactionEntryDraftStorageValue | undefined
> => {
  const database = await openMinaUiDb();
  return database.get(transactionEntryStoreName, transactionEntryKey);
};

export const writeTransactionEntryDraft = async (
  draft: TransactionEntryDraft,
): Promise<void> => {
  const database = await openMinaUiDb();
  await database.put(transactionEntryStoreName, { draft }, transactionEntryKey);
};

export const deleteTransactionEntryDraft = async (): Promise<void> => {
  const database = await openMinaUiDb();
  await database.delete(transactionEntryStoreName, transactionEntryKey);
};

export const readVisit = async () => {
  const db = await openMinaUiDb();
  const value = await db.get("ui_preferences", "last-location");
  return value && "kind" in value ? value : undefined;
};
export const writeVisit = async (visit: Visit) => {
  try {
    const db = await openMinaUiDb();
    await db.put("ui_preferences", visit, "last-location");
  } catch {
    /* A bookmark is optional even when storage is unavailable. */
  }
};
