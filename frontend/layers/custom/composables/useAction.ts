// Runs a mutating API call the same way everywhere in the custom layer:
//   - `busy` is true while it runs and always resets, even when the request rejects
//     (offline, proxy error) instead of returning an error response;
//   - failures toast the server's message when there is one, else `failed`;
//   - successes toast `success` when given.
// Returns the response on success, null on any failure.
import { useI18n } from "vue-i18n";
import { toast } from "@/components/ui/sonner";

type Resp = { error: boolean; status?: number; data?: unknown };

export type ActionOptions = {
  success?: string;
  failed?: string;
  /** Don't toast on failure (the caller handles it, e.g. a 409 with a partial result). */
  quiet?: boolean;
};

/** The `{"error": "..."}` message of a failed custom API response, if any. */
export function errorMessage(resp: Resp | null | undefined): string | undefined {
  const d = resp?.data as { error?: unknown } | null | undefined;
  return d && typeof d.error === "string" && d.error ? d.error : undefined;
}

export function useAction() {
  const { t } = useI18n();
  const busy = ref(false);

  async function run<T extends Resp>(fn: () => Promise<T>, opts: ActionOptions = {}): Promise<T | null> {
    busy.value = true;
    try {
      const resp = await fn();
      if (resp.error) {
        if (!opts.quiet) toast.error(errorMessage(resp) ?? opts.failed ?? t("x.common.failed"));
        return null;
      }
      if (opts.success) toast.success(opts.success);
      return resp;
    } catch {
      if (!opts.quiet) toast.error(opts.failed ?? t("x.common.failed"));
      return null;
    } finally {
      busy.value = false;
    }
  }

  return { busy, run };
}
