import { Check, Close, Trash } from "pixelarticons/react";
import {
  type ReactNode,
  useCallback,
  useEffect,
  useLayoutEffect,
  useRef,
  useState,
} from "react";

import {
  apiErrorMessage,
  createLedgerTag,
  type CreateTagRequest,
  deleteLedgerTagById,
  type Tag,
  updateLedgerTag,
  type UpdateTagRequest,
} from "@/api";
import { ConfirmationDialog } from "@/components/confirmation-dialog";
import { ReferenceEntityDeleteDescription } from "@/components/reference-entity-delete-description";
import { Tooltip } from "@/components/tooltip";
import { Button } from "@/components/ui/button";
import { Checkbox } from "@/components/ui/checkbox";
import {
  escapeBelongsToAnotherOverlay,
  useEditor,
  useOverlayOpener,
} from "@/features/overlay-focus";

import { refreshTagsAfterMutation } from "./use-tags-resource";

type TagFormField = "displayLabel" | "fqn" | "general";
type TagFormErrors = Partial<Record<TagFormField, string>>;

interface TagFormState {
  readonly displayLabel: string;
  readonly fqn: string;
  readonly isHidden: boolean;
}

interface TagsSidePanelProps {
  readonly mode: "create" | "edit";
  readonly onClose: () => void;
  readonly onNotice: (message: string) => void;
  readonly open: boolean;
  /** The control the panel opened from. */
  readonly opener: HTMLElement | undefined;
  readonly tag: Tag | undefined;
}

const blankForm = (): TagFormState => ({
  displayLabel: "",
  fqn: "",
  isHidden: false,
});

const formFromTag = (tag: Tag | undefined): TagFormState =>
  tag
    ? {
        displayLabel: tag.display_label_override ?? "",
        fqn: tag.fqn,
        isHidden: tag.is_hidden,
      }
    : blankForm();

const fieldErrorsFromAPI = (message: string): TagFormErrors => {
  const lower = message.toLowerCase();
  if (lower.includes("display_label")) {
    return { displayLabel: message };
  }
  if (lower.includes("fqn") || lower.includes("name")) {
    return { fqn: message };
  }
  return { general: message };
};

const hasErrors = (errors: TagFormErrors): boolean =>
  Object.values(errors).some(Boolean);

const validateForm = (
  form: TagFormState,
  mode: "create" | "edit",
): TagFormErrors => {
  const errors: TagFormErrors = {};
  if (mode === "create" && !form.fqn.trim()) {
    errors.fqn = "FQN is required.";
  }
  if (form.displayLabel !== form.displayLabel.trim()) {
    errors.displayLabel = "Remove leading or trailing whitespace.";
  }
  return errors;
};

const validateFormField = (
  form: TagFormState,
  mode: "create" | "edit",
  field: TagFormField,
): string | undefined => validateForm(form, mode)[field];

const FieldError = ({
  id,
  message,
}: {
  readonly id?: string;
  readonly message: string | undefined;
}) =>
  message ? (
    <p id={id} className="text-destructive text-xs">
      {message}
    </p>
  ) : null;

const Field = ({
  children,
  htmlFor,
  label,
}: {
  readonly children: ReactNode;
  readonly htmlFor: string;
  readonly label: string;
}) => (
  <div className="flex flex-col gap-1">
    <label
      id={`${htmlFor}-label`}
      htmlFor={htmlFor}
      className="text-sm font-semibold"
    >
      {label}
    </label>
    {children}
  </div>
);

const TagsSidePanelContent = ({
  mode,
  onClose,
  onNotice,
  opener,
  tag,
}: Omit<TagsSidePanelProps, "open">) => {
  const panelRef = useRef<HTMLElement | null>(null);
  const panelSessionActiveRef = useRef(true);
  const tagDeleteButtonRef = useRef<HTMLButtonElement | null>(null);
  const [form, setForm] = useState<TagFormState>(() =>
    mode === "create" ? blankForm() : formFromTag(tag),
  );
  useEditor({ label: "tag", panel: panelRef, open: true, draft: form });
  const [fieldErrors, setFieldErrors] = useState<TagFormErrors>({});
  const [saving, setSaving] = useState(false);
  const [tagDeleteOpen, setTagDeleteOpen] = useState(false);
  const [deleteErrorMessage, setDeleteErrorMessage] = useState<
    string | undefined
  >();
  const [deletingTag, setDeletingTag] = useState(false);

  useEffect(() => {
    panelSessionActiveRef.current = true;
    return () => {
      panelSessionActiveRef.current = false;
    };
  }, []);

  useOverlayOpener(opener);
  useLayoutEffect(() => {
    panelRef.current?.focus({ preventScroll: true });
  }, []);

  const closeTagDelete = useCallback(() => {
    if (!deletingTag) {
      setTagDeleteOpen(false);
      setDeleteErrorMessage(undefined);
      window.requestAnimationFrame(() => {
        tagDeleteButtonRef.current?.focus({ preventScroll: true });
      });
    }
  }, [deletingTag]);

  useEffect(() => {
    const onKeyDown = (event: KeyboardEvent) => {
      if (event.key === "Escape") {
        if (
          event.defaultPrevented ||
          escapeBelongsToAnotherOverlay(event, panelRef.current)
        ) {
          return;
        }
        const openModal = document.querySelector<HTMLElement>(
          "[role='alertdialog']",
        );
        if (openModal) {
          return;
        }
        event.preventDefault();
        event.stopPropagation();
        if (saving) {
          return;
        } else {
          onClose();
        }
      }
    };

    document.addEventListener("keydown", onKeyDown, { capture: true });
    return () => {
      document.removeEventListener("keydown", onKeyDown, { capture: true });
    };
  }, [onClose, saving]);

  const updateForm = (patch: Partial<TagFormState>) => {
    setForm((current) => ({ ...current, ...patch }));
  };

  const setFieldError = (field: TagFormField, message: string | undefined) => {
    setFieldErrors((current) => {
      const next = { ...current };
      if (message) {
        next[field] = message;
      } else {
        delete next[field];
      }
      return next;
    });
  };

  const submitForm = async () => {
    if (saving) {
      return;
    }

    const nextErrors = validateForm(form, mode);
    setFieldErrors(nextErrors);
    if (hasErrors(nextErrors)) {
      return;
    }

    setSaving(true);
    const displayLabel = form.displayLabel || null;
    const displayLabelChanged =
      mode === "edit" &&
      tag !== undefined &&
      displayLabel !== tag.display_label_override;
    const result =
      mode === "create"
        ? await createLedgerTag({
            display_label: displayLabel,
            fqn: form.fqn.trim(),
            is_hidden: form.isHidden,
          } satisfies CreateTagRequest)
        : tag
          ? await updateLedgerTag(tag.tag_id, {
              ...(displayLabelChanged ? { display_label: displayLabel } : {}),
              is_hidden: form.isHidden,
            } satisfies UpdateTagRequest)
          : undefined;
    if (!result) {
      if (!panelSessionActiveRef.current) {
        return;
      }
      setSaving(false);
      return;
    }

    if (result.data) {
      await refreshTagsAfterMutation();
      if (!panelSessionActiveRef.current) {
        return;
      }
      onClose();
      onNotice(mode === "create" ? "Tag created." : "Tag updated.");
      return;
    }

    setSaving(false);
    const message = apiErrorMessage(result.error, "Tag could not be saved.");
    setFieldErrors((current) => ({
      ...current,
      ...fieldErrorsFromAPI(message),
    }));
  };

  const deleteTag = async () => {
    if (!tag || deletingTag) {
      return;
    }
    setDeletingTag(true);
    setDeleteErrorMessage(undefined);
    const result = await deleteLedgerTagById(tag.tag_id);
    if (!panelSessionActiveRef.current) {
      return;
    }
    if (result.data !== undefined || !result.error) {
      await refreshTagsAfterMutation();
      onClose();
      onNotice("Tag deleted.");
      return;
    }
    setDeletingTag(false);
    setDeleteErrorMessage(
      apiErrorMessage(result.error, "Tag could not be deleted."),
    );
  };

  const title = mode === "create" ? "Create tag" : "Edit tag";

  return (
    <aside
      ref={panelRef}
      role="dialog"
      aria-labelledby="tags-side-panel-title"
      className="bg-card fixed top-4 right-4 bottom-4 z-50 flex w-[min(520px,calc(100vw-2rem))] max-w-full flex-col border-2 border-[var(--border-ink)] shadow-[var(--shadow-pixel)]"
      data-testid="tags-side-panel"
      tabIndex={-1}
    >
      <div className="bg-card sticky top-0 z-10 flex items-start justify-between gap-3 border-b-2 border-[var(--border-ink)] p-4">
        <div className="min-w-0">
          <p className="font-heading text-muted-foreground text-xs font-semibold uppercase">
            Tags
          </p>
          <h2 id="tags-side-panel-title" className="text-pixel text-base">
            {title}
          </h2>
        </div>
        <Tooltip
          label="Close tag panel · Esc (after nested controls close)"
          asChild
          hoverOnly
        >
          <Button
            type="button"
            variant="outline"
            size="icon-sm"
            aria-label="Close tag panel"
            disabled={saving}
            onClick={onClose}
          >
            <Close aria-hidden="true" />
          </Button>
        </Tooltip>
      </div>

      <div className="min-h-0 flex-1 overflow-y-auto p-4">
        <form
          className="flex flex-col gap-4"
          onSubmit={(event) => {
            event.preventDefault();
            void submitForm();
          }}
        >
          <Field htmlFor="tag-fqn" label="FQN">
            <input
              id="tag-fqn"
              className="bg-card disabled:bg-muted h-9 border-2 border-[var(--border-ink)] px-2 font-mono text-sm shadow-[var(--shadow-pixel)]"
              readOnly={mode === "edit"}
              value={form.fqn}
              onBlur={() => {
                setFieldError("fqn", validateFormField(form, mode, "fqn"));
              }}
              onChange={(event) => {
                updateForm({ fqn: event.target.value });
                setFieldError("fqn", undefined);
              }}
            />
            <FieldError message={fieldErrors.fqn} />
          </Field>

          <Field htmlFor="tag-display-label" label="Display label (optional)">
            <input
              id="tag-display-label"
              type="text"
              disabled={saving}
              aria-describedby={
                fieldErrors.displayLabel
                  ? "tag-display-label-help tag-display-label-error"
                  : "tag-display-label-help"
              }
              aria-invalid={fieldErrors.displayLabel ? true : undefined}
              className="bg-card disabled:bg-muted h-9 border-2 border-[var(--border-ink)] px-2 font-mono text-sm shadow-[var(--shadow-pixel)] disabled:shadow-none"
              placeholder="Automatic from FQN"
              value={form.displayLabel}
              onBlur={() => {
                setFieldError(
                  "displayLabel",
                  validateFormField(form, mode, "displayLabel"),
                );
              }}
              onChange={(event) => {
                updateForm({ displayLabel: event.target.value });
                setFieldError("displayLabel", undefined);
              }}
            />
            <p
              id="tag-display-label-help"
              className="text-muted-foreground font-body text-xs"
            >
              Leave blank to use the final one or two FQN segments
              automatically.
            </p>
            <FieldError
              id="tag-display-label-error"
              message={fieldErrors.displayLabel}
            />
          </Field>

          <label className="flex h-9 items-center gap-2 border-2 border-[var(--border-ink)] px-2 font-mono text-sm shadow-[var(--shadow-pixel)]">
            <Checkbox
              checked={form.isHidden}
              aria-label="Hidden"
              onCheckedChange={(checked) => {
                updateForm({ isHidden: checked === true });
              }}
            />
            Hidden
          </label>

          {fieldErrors.general ? (
            <p
              role="alert"
              className="border-destructive text-destructive border-2 p-2 text-sm"
            >
              {fieldErrors.general}
            </p>
          ) : null}

          <div className="flex justify-end gap-2 border-t-2 border-[var(--border-ink)] pt-4">
            {mode === "edit" && tag ? (
              <Tooltip
                label={
                  tag.deletable !== true
                    ? "Tag has active dependent records."
                    : "Delete tag"
                }
                asChild
              >
                <Button
                  ref={tagDeleteButtonRef}
                  type="button"
                  variant="destructive"
                  aria-disabled={tag.deletable !== true ? "true" : undefined}
                  onClick={() => {
                    if (tag.deletable !== true) {
                      return;
                    }
                    setDeleteErrorMessage(undefined);
                    setTagDeleteOpen(true);
                  }}
                >
                  <Trash aria-hidden="true" />
                  Delete
                </Button>
              </Tooltip>
            ) : null}
            <Button type="submit" disabled={saving}>
              <Check aria-hidden="true" />
              {saving ? "Saving" : mode === "create" ? "Create" : "Save"}
            </Button>
          </div>
        </form>
      </div>

      <ConfirmationDialog
        confirmIcon={<Trash aria-hidden="true" />}
        confirmLabel="Delete tag"
        errorMessage={deleteErrorMessage}
        open={tagDeleteOpen && tag !== undefined}
        pending={deletingTag}
        pendingLabel="Deleting"
        title="Delete tag"
        onConfirm={() => {
          void deleteTag();
        }}
        onOpenChange={(open) => {
          if (!open) {
            closeTagDelete();
          }
        }}
      >
        {tag ? (
          <ReferenceEntityDeleteDescription name={tag.fqn} noun="tag" />
        ) : null}
      </ConfirmationDialog>
    </aside>
  );
};

export const TagsSidePanel = (props: TagsSidePanelProps) => {
  if (!props.open) {
    return null;
  }

  return (
    <TagsSidePanelContent
      key={`${props.mode}:${props.tag?.tag_id ?? "new"}`}
      mode={props.mode}
      onClose={props.onClose}
      onNotice={props.onNotice}
      opener={props.opener}
      tag={props.tag}
    />
  );
};
