import { type ReactElement, useState } from "react";
import { useTranslation } from "react-i18next";
import { toast } from "sonner";

import { ManualModeComposer } from "../features/tracking/ManualModeComposer.tsx";
import type { DurationFormat } from "../features/tracking/overview-data.ts";
import { useTimerViewStore } from "../features/tracking/store/timer-view-store.ts";
import { SHOW_CLOCK_TIMES } from "./clock-times.ts";

/**
 * Manual mode composer that starts over as soon as an entry is added: description,
 * project, task, tags and billable are cleared and the duration is back at 0:00:00,
 * without waiting for the server. If saving fails, the cleared fields come back
 * (unless a new entry was started in the meantime) and a toast says so.
 */
export function ManualEntryComposer({
  durationFormat,
  onAddTimeEntry,
  timezone,
}: {
  durationFormat?: DurationFormat;
  onAddTimeEntry: (start: Date, stop: Date) => Promise<unknown>;
  timezone: string;
}): ReactElement {
  const { t } = useTranslation("toast");
  const [entriesAdded, setEntriesAdded] = useState(0);

  return (
    <ManualModeComposer
      durationFormat={durationFormat}
      key={entriesAdded}
      onAddTimeEntry={(start, stop) => {
        // The callback reads the draft synchronously, so it is sent before it is cleared.
        const saving = onAddTimeEntry(start, stop);
        const restore = takeDraft();
        setEntriesAdded((count) => count + 1);
        saving.catch(() => {
          restore();
          toast.error(t("failedToSaveTimeEntry"));
        });
      }}
      showClockTimes={SHOW_CLOCK_TIMES}
      timezone={timezone}
    />
  );
}

/** Clears the draft and returns a function that puts it back if the bar is still empty. */
function takeDraft(): () => void {
  const { draftBillable, draftDescription, draftProjectId, draftTagIds, draftTaskId, clearDraft } =
    useTimerViewStore.getState();
  clearDraft();
  return () => {
    const now = useTimerViewStore.getState();
    const untouched =
      now.draftDescription === "" &&
      now.draftProjectId == null &&
      now.draftTaskId == null &&
      now.draftTagIds.length === 0;
    if (!untouched) return;
    useTimerViewStore.setState({
      draftBillable,
      draftDescription,
      draftProjectId,
      draftTagIds,
      draftTaskId,
    });
  };
}
