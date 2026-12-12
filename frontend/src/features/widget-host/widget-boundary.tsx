import { Component, type ErrorInfo, type ReactNode } from "react";

import { ErrorState } from "@/components/error-state";

interface WidgetBoundaryState {
  readonly details: string | undefined;
}

/** Contains one widget's render failure: logs it and shows the shared error in place. */
export class WidgetBoundary extends Component<
  { readonly children: ReactNode },
  WidgetBoundaryState
> {
  override state: WidgetBoundaryState = { details: undefined };

  static getDerivedStateFromError(error: unknown): WidgetBoundaryState {
    return {
      details:
        error instanceof Error ? error.message : "The widget failed to render.",
    };
  }

  override componentDidCatch(error: unknown, errorInfo: ErrorInfo): void {
    console.error("Widget render error", error, errorInfo);
  }

  override render(): ReactNode {
    if (this.state.details !== undefined) {
      return (
        <ErrorState
          message="This widget could not be shown."
          details={this.state.details}
          detailsLabel="Error"
          onRetry={() => this.setState({ details: undefined })}
        />
      );
    }
    return this.props.children;
  }
}
