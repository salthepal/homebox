// Date display that follows the user's locale preference (Settings → overrideFormatLocale),
// through upstream's fmtDate, like the rest of the app.
import { fmtDate } from "~/composables/use-formatters";
import { toDateInput } from "../lib/projects";

/** A date-only value ("2027-03-14", or the date part of an RFC3339 string), e.g. "Mar 14, 2027". */
export function fmtDay(v: string | null | undefined): string {
  const d = toDateInput(v);
  return d ? fmtDate(d, "long") : "";
}

/** An instant (started_at, last_sync_at, ...) in the viewer's time zone; with the time when asked. */
export function fmtInstant(v: string | null | undefined, withTime = false): string {
  if (!v || v.startsWith("0001-01-01")) return "";
  return fmtDate(v, "long", withTime ? "datetime" : "date");
}
