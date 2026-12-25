import { useEffect, useId, useState } from "react";
import { useSearchParams } from "react-router";

import {
  apiErrorMessage,
  type Category,
  type CategoryListWidgetConfig,
  fetchCategoriesForManagement,
  restructureLedgerCategories,
} from "@/api";
import { Toast, toastDurationMs } from "@/components/toast";
import {
  Select,
  SelectContent,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from "@/components/ui/select";
import { WidgetToolbar } from "@/features/app-shell";
import {
  RestructureDialog,
  type RestructureSubmitInput,
  type RestructureTarget,
} from "@/features/hierarchy";
import {
  readReferenceListFilters,
  referenceKeys,
  referenceListEntry,
  ReferenceToolbar,
} from "@/features/reference";
import { WidgetFrame } from "@/features/widget-frame";
import { useWidgetUrl } from "@/features/widget-url";
import type { WidgetProps } from "@/models/page-definition";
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
  const [panelOpener, setPanelOpener] = useState<HTMLElement | undefined>();
  const [restructure, setRestructure] = useState<
    RestructureTarget | undefined
  >();
  const [restructureError, setRestructureError] = useState<
    string | undefined
  >();
  const [notice, setNotice] = useState<Notice | undefined>();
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

  const openCreatePanel = (opener: HTMLElement) => {
    if (!canLaunchEditor(`widget:${widgetId}`)) return;
    setRestructure(undefined);
    setRestructureError(undefined);
    setPanelOpener(opener);
    setSelectedCategory(undefined);
    setPanelMode("create");
  };

  const openEditPanel = (category: Category, opener: HTMLElement) => {
    if (!canLaunchEditor(`widget:${widgetId}`)) return;
    setRestructure(undefined);
    setRestructureError(undefined);
    setPanelOpener(opener);
    setSelectedCategory(category);
    setPanelMode("edit");
  };

  const closePanel = () => {
    setPanelMode(undefined);
    setSelectedCategory(undefined);
  };

  const closeDeletedCategoryEditor = (categoryId: number) => {
    if (panelMode === "edit" && selectedCategory?.category_id === categoryId) {
      closePanel();
    }
  };

  const openRestructureDialog = (fqn: string, opener: HTMLElement) => {
    setPanelMode(undefined);
    setSelectedCategory(undefined);
    setRestructureError(undefined);
    setRestructure({ fqn, opener });
  };

  const closeRestructureDialog = () => {
    setRestructure(undefined);
    setRestructureError(undefined);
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
      closeRestructureDialog();
      const refreshed = await refreshCategoriesAfterMutation({ bulk: true });
      if (refreshed) {
        showNotice(movedCategoryMessage(result.data.moved_count));
      }
      return;
    }

    setRestructureError(
      apiErrorMessage(result.error, "Category path could not be moved."),
    );
  };

  return (
    <WidgetFrame
      title="Categories"
      add={{
        label: "New category",
        onAdd: openCreatePanel,
      }}
      className="flex min-h-0 flex-1 flex-col gap-3"
    >
      <WidgetToolbar>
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
      </WidgetToolbar>
      <div className="flex min-h-0 flex-1 flex-col">
        <CategoriesPageContent
          entry={referenceListEntry(config, categoriesPage)}
          categoriesPage={categoriesPage}
          economicIntent={economicIntent}
          onCategoryDeleted={closeDeletedCategoryEditor}
          onEditCategory={openEditPanel}
          onNotice={showNotice}
          onRestructurePath={openRestructureDialog}
          search={search}
        />
      </div>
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
        opener={panelOpener}
      />
      {restructure ? (
        <RestructureDialog
          key={restructure.fqn}
          entityLabel="Category path"
          errorMessage={restructureError}
          hint="The whole category subtree moves with this path."
          onClearError={() => {
            setRestructureError(undefined);
          }}
          onClose={closeRestructureDialog}
          onSubmit={submitRestructure}
          target={restructure}
        />
      ) : null}
    </WidgetFrame>
  );
};
