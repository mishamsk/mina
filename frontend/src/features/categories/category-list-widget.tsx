import { Plus } from "pixelarticons/react";
import { useContext, useEffect, useId, useRef, useState } from "react";
import { useSearchParams } from "react-router";

import {
  apiErrorMessage,
  type Category,
  fetchCategoriesForManagement,
  restructureLedgerCategories,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import { focusWithoutTooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import {
  RestructureDialog,
  type RestructureSubmitInput,
} from "@/features/hierarchy";
import {
  readReferenceListFilters,
  referenceKeys,
  referenceListEntry,
  ReferenceToolbar,
  ReferenceWidgetFrame,
} from "@/features/reference";
import { PrimaryWidgetContext, useWidgetUrl } from "@/features/widget-url";
import type {
  CategoryListWidgetConfig,
  WidgetProps,
} from "@/models/page-definition";
import { canLaunchEditor } from "@/store";

import { CategoriesPageContent } from "./categories-page-content";
import { CategoriesSidePanel } from "./categories-side-panel";
import {
  refreshCategoriesAfterMutation,
  useCategoriesResource,
} from "./use-categories-resource";

interface Notice {
  readonly id: number;
  readonly message: string;
  readonly tone: "error" | "success";
}

const movedCategoryMessage = (count: number): string =>
  `Moved ${count} ${count === 1 ? "category" : "categories"}.`;

export const CategoryListWidget = ({
  config,
  widgetId,
}: WidgetProps<CategoryListWidgetConfig>) => {
  const [searchParams, setSearchParams] = useSearchParams();
  const widgetUrl = useWidgetUrl(widgetId);
  const primary = useContext(PrimaryWidgetContext) === widgetId;
  const searchInputId = useId();
  const { includeHidden, search, defaultSearch, defaultIncludeHidden } =
    readReferenceListFilters(searchParams, widgetUrl, config);
  const intentId = useId();
  const defaultIntent = [config.economic_intent ?? ""];
  const intent = widgetUrl.read(
    searchParams,
    referenceKeys.intent,
    defaultIntent,
  )[0];
  const economicIntent =
    intent === "income" || intent === "expense" ? intent : undefined;
  const categoriesPage = useCategoriesResource({
    economicIntent,
    includeHidden,
    q: search,
  });
  const [panelMode, setPanelMode] = useState<"create" | "edit" | undefined>();
  const [selectedCategory, setSelectedCategory] = useState<
    Category | undefined
  >();
  const [restructurePath, setRestructurePath] = useState<string | undefined>();
  const [restructureError, setRestructureError] = useState<
    string | undefined
  >();
  const [notice, setNotice] = useState<Notice | undefined>();
  const createCategoryButtonRef = useRef<HTMLButtonElement | null>(null);
  const panelOpenerRef = useRef<HTMLElement | null>(null);
  const restructureOpenerRef = useRef<HTMLElement | null>(null);
  const categoriesSnapshot = categoriesPage.snapshot;
  const selectedCategoryId = selectedCategory?.category_id;
  const selectedCategoryEconomicIntent = selectedCategory?.economic_intent;
  const refreshedSelectedCategory = categoriesSnapshot?.categories.find(
    (category) => category.category_id === selectedCategoryId,
  );
  const selectedCategoryForEditor =
    selectedCategory && refreshedSelectedCategory
      ? {
          ...selectedCategory,
          deletable: refreshedSelectedCategory.deletable,
        }
      : selectedCategory;

  useEffect(() => {
    if (
      selectedCategoryId === undefined ||
      selectedCategoryEconomicIntent === undefined ||
      refreshedSelectedCategory ||
      !categoriesSnapshot
    ) {
      return;
    }

    let current = true;
    void fetchCategoriesForManagement({
      economicIntent: selectedCategoryEconomicIntent,
      includeHidden: true,
      q: "",
    }).then((result) => {
      const refreshedCategory = result.data?.categories.find(
        (category) => category.category_id === selectedCategoryId,
      );
      if (!current || !refreshedCategory) {
        return;
      }
      setSelectedCategory((category) =>
        category?.category_id === refreshedCategory.category_id
          ? { ...category, deletable: refreshedCategory.deletable }
          : category,
      );
    });

    return () => {
      current = false;
    };
  }, [
    categoriesSnapshot,
    refreshedSelectedCategory,
    selectedCategoryEconomicIntent,
    selectedCategoryId,
  ]);

  const setEconomicIntent = (value: string) => {
    setSearchParams((current) => {
      return widgetUrl.write(
        current,
        referenceKeys.intent,
        [value === "all" ? "" : value],
        defaultIntent,
      );
    });
  };

  const showNotice = (message: string, tone: Notice["tone"] = "success") => {
    setNotice((current) => ({
      id: (current?.id ?? 0) + 1,
      message,
      tone,
    }));
  };

  const restorePanelOpenerFocus = () => {
    const opener = panelOpenerRef.current;
    panelOpenerRef.current = null;
    const target = opener?.isConnected
      ? opener
      : createCategoryButtonRef.current;
    if (target) {
      window.requestAnimationFrame(() => {
        if (
          document.activeElement === document.body ||
          document.activeElement === document.documentElement
        ) {
          target.focus({ preventScroll: true });
        }
      });
    }
  };

  const openCreatePanel = (opener: HTMLElement) => {
    if (!canLaunchEditor(`widget:${widgetId}`)) return;
    setRestructurePath(undefined);
    setRestructureError(undefined);
    restructureOpenerRef.current = null;
    panelOpenerRef.current = opener;
    setSelectedCategory(undefined);
    setPanelMode("create");
  };

  const openEditPanel = (category: Category, opener: HTMLElement) => {
    if (!canLaunchEditor(`widget:${widgetId}`)) return;
    setRestructurePath(undefined);
    setRestructureError(undefined);
    restructureOpenerRef.current = null;
    panelOpenerRef.current = opener;
    setSelectedCategory(category);
    setPanelMode("edit");
  };

  const closePanel = () => {
    setPanelMode(undefined);
    setSelectedCategory(undefined);
    restorePanelOpenerFocus();
  };

  const closeDeletedCategoryEditor = (categoryId: number) => {
    if (panelMode === "edit" && selectedCategory?.category_id === categoryId) {
      closePanel();
    }
  };

  const openRestructureDialog = (fqn: string, opener: HTMLElement) => {
    setPanelMode(undefined);
    setSelectedCategory(undefined);
    panelOpenerRef.current = null;
    restructureOpenerRef.current = opener;
    setRestructureError(undefined);
    setRestructurePath(fqn);
  };

  const restoreRestructureOpenerFocus = () => {
    const opener = restructureOpenerRef.current;
    restructureOpenerRef.current = null;
    const target = opener?.isConnected
      ? opener
      : createCategoryButtonRef.current;
    if (target) {
      window.requestAnimationFrame(() => {
        focusWithoutTooltip(target, { preventScroll: true });
      });
    }
  };

  const closeRestructureDialog = ({
    restoreFocus = true,
  }: { readonly restoreFocus?: boolean } = {}) => {
    setRestructurePath(undefined);
    setRestructureError(undefined);
    if (restoreFocus) {
      restoreRestructureOpenerFocus();
    }
  };

  const submitRestructure = async ({
    fromFqn,
    toFqn,
  }: RestructureSubmitInput) => {
    setRestructureError(undefined);
    const result = await restructureLedgerCategories({
      from_fqn: fromFqn,
      to_fqn: toFqn,
    });

    if (result.data) {
      closeRestructureDialog({ restoreFocus: false });
      const refreshed = await refreshCategoriesAfterMutation({ bulk: true });
      if (refreshed) {
        showNotice(movedCategoryMessage(result.data.moved_count));
      }
      restoreRestructureOpenerFocus();
      return;
    }

    setRestructureError(
      apiErrorMessage(result.error, "Category path could not be moved."),
    );
  };

  return (
    <ReferenceWidgetFrame
      title="Categories"
      primary={primary}
      action={
        <Button
          ref={createCategoryButtonRef}
          type="button"
          onClick={(event) => {
            openCreatePanel(event.currentTarget);
          }}
        >
          <Plus aria-hidden="true" />
          New category
        </Button>
      }
      toolbar={
        <ReferenceToolbar
          extraControls={
            <div className="flex flex-col gap-1">
              <label
                htmlFor={intentId}
                className="font-heading text-xs font-semibold text-[var(--frame-muted)] uppercase"
              >
                Economic intent
              </label>
              <Select
                value={economicIntent ?? "all"}
                onValueChange={setEconomicIntent}
              >
                <SelectTrigger id={intentId} className="min-w-32">
                  <SelectValue />
                </SelectTrigger>
                <SelectContent>
                  <SelectItem value="all">All</SelectItem>
                  <SelectItem value="expense">Expense</SelectItem>
                  <SelectItem value="income">Income</SelectItem>
                </SelectContent>
              </Select>
            </div>
          }
          includeHidden={includeHidden}
          search={search}
          searchInputId={searchInputId}
          widgetUrl={widgetUrl}
          defaultSearch={defaultSearch}
          defaultIncludeHidden={defaultIncludeHidden}
          searchPlaceholder="Full category path"
          setSearchParams={setSearchParams}
          toggleLabel="Include hidden"
          toggleOffTooltip="Include hidden categories"
          toggleOnTooltip="Hide hidden categories"
        />
      }
    >
      <CategoriesPageContent
        entry={primary ? referenceListEntry(config, categoriesPage) : undefined}
        searchInputId={searchInputId}
        categoriesPage={categoriesPage}
        economicIntent={economicIntent}
        onCategoryDeleted={closeDeletedCategoryEditor}
        onEditCategory={openEditPanel}
        onNotice={showNotice}
        onRestructurePath={openRestructureDialog}
        search={search}
      />
      <Toast
        key={notice?.id ?? "empty"}
        className={
          notice?.tone === "error"
            ? "text-destructive"
            : "text-[var(--color-money-in)]"
        }
        durationMs={toastDurationMs}
        message={notice?.message}
        onDismiss={() => {
          setNotice(undefined);
        }}
      />
      <CategoriesSidePanel
        category={selectedCategoryForEditor}
        initialEconomicIntent={economicIntent}
        mode={panelMode ?? "create"}
        open={Boolean(panelMode)}
        onClose={closePanel}
        onNotice={showNotice}
      />
      {restructurePath ? (
        <RestructureDialog
          key={restructurePath}
          entityLabel="Category path"
          errorMessage={restructureError}
          fromFqn={restructurePath}
          hint="The whole category subtree moves with this path."
          onClearError={() => {
            setRestructureError(undefined);
          }}
          onClose={closeRestructureDialog}
          onSubmit={submitRestructure}
        />
      ) : null}
    </ReferenceWidgetFrame>
  );
};
