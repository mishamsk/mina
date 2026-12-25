import { useId, useState } from "react";

import {
  apiErrorMessage,
  type Category,
  type CategoryListWidgetConfig,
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
import { useWidgetControls } from "@/features/widget-url";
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
  pageId,
  widgetId,
}: WidgetProps<CategoryListWidgetConfig>) => {
  const controls = useWidgetControls(pageId, widgetId);
  const searchInputId = useId();
  const { includeHidden, search, defaultSearch, defaultIncludeHidden } =
    readReferenceListFilters(controls, config);
  const intentId = useId();
  const defaultIntent = [config.economic_intent ?? ""];
  const intent = controls.read(
    controls.params,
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
  const match = (category: Category) =>
    category.category_id === selectedCategoryId;
  const listed = categoriesSnapshot?.categories.find(match);
  const outsideTree = useCategoriesResource(
    selectedCategory && categoriesSnapshot && !listed
      ? {
          economicIntent: selectedCategory.economic_intent,
          includeHidden: true,
          q: "",
        }
      : undefined,
  );
  const refreshedSelectedCategory =
    listed ?? outsideTree.snapshot?.categories.find(match);
  const selectedCategoryForEditor =
    selectedCategory && refreshedSelectedCategory
      ? {
          ...selectedCategory,
          deletable: refreshedSelectedCategory.deletable,
        }
      : selectedCategory;

  const setEconomicIntent = (value: string) => {
    controls.setParams((current) => {
      return controls.write(
        current,
        referenceKeys.intent,
        [value === "all" ? "" : value],
        defaultIntent,
      );
    });
  };

  const showNotice = (message: string, tone: Notice["tone"] = "success") => {
    const publish = () =>
      setNotice((current) => ({ id: (current?.id ?? 0) + 1, message, tone }));
    if (tone === "error") publish();
    else categoriesPage.whenSettled(publish);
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
      await refreshCategoriesAfterMutation({ bulk: true });
      showNotice(movedCategoryMessage(result.data.moved_count));
      return;
    }

    setRestructureError(
      apiErrorMessage(result.error, "Category path could not be moved."),
    );
  };

  return (
    <WidgetFrame
      title="Categories"
      add={
        config.read_only
          ? undefined
          : {
              label: "New category",
              onAdd: openCreatePanel,
            }
      }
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
          controls={controls}
          defaultSearch={defaultSearch}
          defaultIncludeHidden={defaultIncludeHidden}
          searchPlaceholder="Full category path"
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
          editor={
            config.read_only
              ? undefined
              : {
                  onCategoryDeleted: closeDeletedCategoryEditor,
                  onEditCategory: openEditPanel,
                  onNotice: showNotice,
                  onRestructurePath: openRestructureDialog,
                }
          }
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
      {!config.read_only && (
        <CategoriesSidePanel
          category={selectedCategoryForEditor}
          initialEconomicIntent={economicIntent}
          mode={panelMode ?? "create"}
          open={Boolean(panelMode)}
          onClose={closePanel}
          onNotice={showNotice}
          opener={panelOpener}
        />
      )}
      {!config.read_only && restructure ? (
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
