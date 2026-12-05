// The Gibson house themes (TASKS H2). Upstream's theme picker only lists lib/data/themes.ts, but
// useTheme() and public/set-theme.js apply any name stored in the view preferences, so this sets it
// directly. The theme in use before is remembered so "Off" can restore it.
import type { DaisyTheme } from "~~/lib/data/themes";
import type { HouseStyle } from "../lib/house";
import { applyHouseStyle, houseStyleOf } from "../lib/house";

const SAVED_KEY = "homebox/x/house/previous-theme";

export function useHouseStyle() {
  const preferences = useViewPreferences();
  const saved = useLocalStorage<string | null>(SAVED_KEY, null);

  const style = computed<HouseStyle>(() => houseStyleOf(preferences.value.theme));
  /** The theme "Off" goes back to, for its preview. */
  const offTheme = computed(() => applyHouseStyle("off", preferences.value.theme, saved.value).theme);

  function setStyle(next: HouseStyle) {
    const r = applyHouseStyle(next, preferences.value.theme, saved.value);
    saved.value = r.saved;
    preferences.value.theme = r.theme as DaisyTheme;
  }

  return { style, offTheme, setStyle };
}
