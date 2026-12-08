import { type ReactElement, useState } from "react";
import { useTranslation } from "react-i18next";
import { toast } from "sonner";

import { ManualModeComposer } from "../features/tracking/ManualModeComposer.tsx";
import { useTimerViewStore } from "../features/tracking/store/timer-view-store.ts";
import { SHOW_CLOCK_TIMES } from "./clock-times.ts";

/**
 * Manual mode composer that starts over after every added entry: description,
 * project, task, tags and billable are cleared and the duration is back at 0:00:00.
 * When saving fails, everything stays in the bar so nothing has to be retyped.
 */
export function ManualEntryComposer({
  onAddTimeEntry,
  timezone,
}: {
  onAddTimeEntry: (start: Date, stop: Date) => Promise<unknown>;
  timezone: string;
}): ReactElement {
  const { t } = useTranslation("toast");
  const clearDraft = useTimerViewStore((s) => s.clearDraft);
  const [entriesAdded, setEntriesAdded] = useState(0);

  return (
    <ManualModeComposer
      key={entriesAdded}
      onAddTimeEntry={(start, stop) => {
        onAddTimeEntry(start, stop).then(
          () => {
            clearDraft();
            setEntriesAdded((count) => count + 1);
          },
          () => {
            toast.error(t("failedToSaveTimeEntry"));
          },
        );
      }}
      showClockTimes={SHOW_CLOCK_TIMES}
      timezone={timezone}
    />
  );
}
